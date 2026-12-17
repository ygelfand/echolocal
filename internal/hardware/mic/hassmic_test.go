package mic

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestHassmicDeliversPCMToBothMicrophoneListeners(t *testing.T) {
	var wire bytes.Buffer
	wire.WriteString("{\"type\":\"run-pipeline\"}\n")
	format := `{"rate":16000,"width":2,"channels":1}`
	samples := make([]int16, FrameSamples)
	for i := range samples {
		samples[i] = int16(math.MinInt16 + i)
	}
	for _, chunk := range [][]int16{samples[:100], samples[100:]} {
		fmt.Fprintf(&wire, "{\"type\":\"audio-chunk\",\"data_length\":%d,\"payload_length\":%d}\n%s",
			len(format), len(chunk)*2, format)
		if err := binary.Write(&wire, binary.LittleEndian, chunk); err != nil {
			t.Fatal(err)
		}
	}

	local, peer := net.Pipe()
	t.Cleanup(func() { _ = local.Close(); _ = peer.Close() })
	source := New()
	source.hassmic = &hassmicCapture{conn: local, reader: bufio.NewReader(local)}
	leveled, dropLeveled := source.Listen("assistant")
	defer dropLeveled()
	unleveled, dropUnleveled := source.ListenUnleveled("wake")
	defer dropUnleveled()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	go func() { _, _ = peer.Write(wire.Bytes()) }()
	done := make(chan error, 1)
	go func() { done <- source.Run(ctx) }()

	for _, listener := range []<-chan []int16{leveled, unleveled} {
		select {
		case frame := <-listener:
			if !slices.Equal(frame, samples) {
				t.Fatal("listener did not receive the original complete PCM frame")
			}
		case <-ctx.Done():
			t.Fatal("listener did not receive a frame")
		}
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("capture did not stop cleanly: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("capture did not stop with an idle peer")
	}
}

func TestHassmicRejectsIncompatiblePCM(t *testing.T) {
	for _, tc := range []struct{ header, want string }{
		{`{"type":"audio-chunk","data":{"rate":48000,"width":2,"channels":1},"payload_length":640}`, "16 kHz"},
		{`{"type":"audio-chunk","data_length":5000}`, "lengths"},
	} {
		capture := hassmicCapture{reader: bufio.NewReader(strings.NewReader(tc.header + "\n"))}
		if _, err := capture.readFrame(); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("readFrame = %v, want an error mentioning %q", err, tc.want)
		}
	}
}

func TestHassmicRearmsWhenHardwareMuteIsReleased(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state")
	if err := os.WriteFile(path, []byte("0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	local, peer := net.Pipe()
	t.Cleanup(func() { _ = local.Close(); _ = peer.Close() })
	capture := hassmicCapture{conn: local, mutePath: path, startsMuted: true}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stopped := make(chan struct{})
	go func() {
		capture.resumeOnUnmute(ctx)
		close(stopped)
	}()

	if err := peer.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	want := pauseSatellite + runSatellite
	got := make([]byte, len(want))
	if _, err := io.ReadFull(peer, got); err != nil || string(got) != want {
		t.Fatalf("hassmic rearm = %q, %v", got, err)
	}
	cancel()
	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("mute watcher did not stop")
	}
}
