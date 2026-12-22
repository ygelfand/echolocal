package dhcp

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"strings"
	"time"

	sharedcomponent "github.com/ygelfand/libcountertop/pkg/runtime/component"
	"github.com/ygelfand/libcountertop/pkg/runtime/service"

	"github.com/ygelfand/echolocal/internal/board"
	"github.com/ygelfand/echolocal/internal/component"
	"github.com/ygelfand/echolocal/internal/layout"
)

type Platform struct{}

func init() {
	component.Register(
		sharedcomponent.Network,
		func() Platform { return Platform{} },
		sharedcomponent.Supervise(service.Restart(2*time.Second, time.Minute)),
	)
}

func (Platform) Name() string { return "dhcpcd hostname" }

// A board with the Wifi cap leases its address through Client.
func tellsDHCP(b board.Board) bool { return !b.Has(board.Wifi) && !b.DHCPAborts }

func (Platform) Run(ctx context.Context) error {
	if !tellsDHCP(component.Board()) {
		return nil
	}

	var d net.Dialer
	conn, err := d.DialContext(ctx, "unix", layout.DHCPSocket)
	if err != nil {
		return err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	name := hostname()
	if _, err := conn.Write(command("dhcpcd", "-h", name, "-n", layout.WifiIface)); err != nil {
		return err
	}
	slog.Info("dhcpcd told the hostname", "hostname", name)

	_, err = io.Copy(io.Discard, conn)
	if ctx.Err() != nil {
		return nil
	}
	if err == nil {
		err = errors.New("dhcpcd closed its control socket")
	}
	return err
}

// dhcpcd's control socket takes one command per write: argv, each argument NUL-terminated.
func command(args ...string) []byte {
	return []byte(strings.Join(args, "\x00") + "\x00")
}
