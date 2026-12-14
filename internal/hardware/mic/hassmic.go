package mic

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ygelfand/echolocal/internal/board"
)

const (
	hassmicAddress = "127.0.0.1:12801"
	maxWyomingData = 4096
	maxWyomingPCM  = 32768
	runSatellite   = "{\"type\":\"run-satellite\"}\n"
	pauseSatellite = "{\"type\":\"pause-satellite\"}\n"
)

func hassmicEnabled() bool {
	return os.Getenv("ECHOLOCAL_MIC_BACKEND") == "hassmic"
}

type hassmicCapture struct {
	conn        net.Conn
	reader      *bufio.Reader
	pcm         []byte
	mutePath    string
	startsMuted bool
}

func (s *Source) openHassmic(ctx context.Context) error {
	device := board.Detect()
	if device.Codename != "athena" {
		return fmt.Errorf("mic: the hassmic backend is available on Athena")
	}

	dialer := net.Dialer{Timeout: 2 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp4", hassmicAddress)
	if err != nil {
		return fmt.Errorf("mic: connecting to hassmic: %w", err)
	}
	mutePath := filepath.Join(device.MuteDir, "state")
	startsMuted, _ := hardwareMuted(mutePath)
	if _, err := io.WriteString(conn, runSatellite); err != nil {
		_ = conn.Close()
		return fmt.Errorf("mic: starting hassmic audio: %w", err)
	}

	s.devMu.Lock()
	s.hassmic = &hassmicCapture{
		conn: conn, reader: bufio.NewReaderSize(conn, maxWyomingData),
		mutePath: mutePath, startsMuted: startsMuted,
	}
	s.devMu.Unlock()
	slog.Info("microphone backend", "source", "hassmic", "address", hassmicAddress)
	return nil
}

func hardwareMuted(path string) (muted, known bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return false, false
	}
	switch strings.TrimSpace(string(raw)) {
	case "0":
		return false, true
	case "1":
		return true, true
	default:
		return false, false
	}
}

func (c *hassmicCapture) resumeOnUnmute(ctx context.Context) {
	muted := c.startsMuted
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			now, known := hardwareMuted(c.mutePath)
			if !known {
				continue
			}
			if muted && !now {
				// An initial run-satellite while muted can leave hassmic connected
				// without starting its remote-wake stream.
				if _, err := io.WriteString(c.conn, pauseSatellite+runSatellite); err != nil {
					_ = c.conn.Close()
					return
				}
				slog.Info("resumed hassmic audio after microphone unmute")
			}
			muted = now
		}
	}
}

type wyomingAudioFormat struct {
	Rate     int `json:"rate"`
	Width    int `json:"width"`
	Channels int `json:"channels"`
}

func (c *hassmicCapture) readFrame() ([]int16, error) {
	const bytesPerFrame = FrameSamples * 2
	for len(c.pcm) < bytesPerFrame {
		chunk, err := c.readChunk()
		if err != nil {
			return nil, err
		}
		c.pcm = append(c.pcm, chunk...)
	}

	frame := make([]int16, FrameSamples)
	for i := range frame {
		frame[i] = int16(binary.LittleEndian.Uint16(c.pcm[i*2:]))
	}
	c.pcm = c.pcm[bytesPerFrame:]
	return frame, nil
}

func (c *hassmicCapture) readChunk() ([]byte, error) {
	line, err := c.reader.ReadSlice('\n')
	if err != nil {
		return nil, err
	}
	var event struct {
		Type          string             `json:"type"`
		Data          wyomingAudioFormat `json:"data"`
		DataLength    int                `json:"data_length"`
		PayloadLength int                `json:"payload_length"`
	}
	if err := json.Unmarshal(line, &event); err != nil {
		return nil, err
	}
	if event.DataLength < 0 || event.DataLength > maxWyomingData ||
		event.PayloadLength < 0 || event.PayloadLength > maxWyomingPCM {
		return nil, fmt.Errorf("invalid Wyoming event lengths")
	}
	if event.DataLength > 0 {
		data := make([]byte, event.DataLength)
		if _, err := io.ReadFull(c.reader, data); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(data, &event.Data); err != nil {
			return nil, err
		}
	}
	if event.Type == "error" {
		return nil, fmt.Errorf("hassmic reported a Wyoming error")
	}
	if event.Type != "audio-chunk" {
		_, err := io.CopyN(io.Discard, c.reader, int64(event.PayloadLength))
		return nil, err
	}
	if event.Data != (wyomingAudioFormat{Rate: Rate, Width: 2, Channels: 1}) ||
		event.PayloadLength == 0 || event.PayloadLength%2 != 0 {
		return nil, fmt.Errorf("expected 16 kHz, 16-bit mono audio from hassmic")
	}
	pcm := make([]byte, event.PayloadLength)
	_, err = io.ReadFull(c.reader, pcm)
	return pcm, err
}

func (s *Source) runHassmic(ctx context.Context, capture *hassmicCapture) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(ctx, func() { _ = capture.conn.Close() })
	defer stop()
	if capture.mutePath != "" {
		go capture.resumeOnUnmute(ctx)
	}
	report := time.NewTicker(dropReport)
	defer report.Stop()
	var meter [FrameSamples]int16

	for {
		frame, err := capture.readFrame()
		if ctx.Err() != nil {
			return nil
		}
		if err != nil {
			return fmt.Errorf("mic: reading hassmic audio: %w", err)
		}

		s.mu.Lock()
		copy(meter[:], frame)
		// Update the display's meter without applying EchoLocal's leveling to the
		// already processed audio sent to wake detection and Assist.
		s.Process(frame, meter[:])
		s.Add(frame)
		for _, listener := range s.listeners {
			if listener.unleveled {
				s.offer(listener, append([]int16(nil), frame...))
			} else {
				s.offer(listener, frame)
			}
		}
		s.mu.Unlock()

		select {
		case <-report.C:
			s.reportDrops()
		default:
		}
	}
}
