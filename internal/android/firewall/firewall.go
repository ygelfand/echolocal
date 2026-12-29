package firewall

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/ygelfand/echolocal/internal/android/prop"
	"github.com/ygelfand/echolocal/internal/component"
)

const iptables = "/system/bin/iptables"

// Amazon's firewall.sh calls iptables 1.4.20 without -w, which fails while another process holds the lock.
const vendorFirewall = "init.svc.def_firewall"

const (
	API         = "ECHOLOCAL_API"
	ADB         = "ECHOLOCAL_ADB"
	Sendspin    = "ECHOLOCAL_SENDSPIN"
	Web         = "ECHOLOCAL_WEB"
	Cast        = "ECHOLOCAL_CAST"
	AirPlay     = "ECHOLOCAL_AIRPLAY"
	Arbitration = "ECHOLOCAL_ARBITRATION"
	Dial        = "ECHOLOCAL_DIAL"
	Kiosks      = "ECHOLOCAL_KIOSKS"
)

var All = []string{API, ADB, Sendspin, Web, Cast, AirPlay, Arbitration, Dial, Kiosks}

const iface = "wlan0"

var (
	ready   sync.Mutex
	settled sync.Once
)

func settle() {
	settled.Do(func() {
		if !component.Board().SignalsBoot {
			return
		}
		if _, err := prop.Get(vendorFirewall); err != nil {
			return
		}
		if !prop.Wait(context.Background(), "the boot to finish", prop.BootCompleted) {
			return
		}
		began := time.Now()
		var missing bool
		prop.Wait(context.Background(), vendorFirewall+" to stop", func() bool {
			state, err := prop.Get(vendorFirewall)
			switch {
			case err != nil:
				return false
			case state == "stopped":
				return true
			case state == "" && time.Since(began) >= prop.Poll:
				missing = true
				return true
			}
			return false
		})
		if missing {
			slog.Warn("the vendor firewall never started", "property", vendorFirewall)
		}
	})
}

func acceptRule(chain, proto string, port int) []string {
	return []string{chain, "-i", iface, "-p", proto, "--dport", fmt.Sprint(port), "-j", "ACCEPT"}
}

func jumpRule(chain string) []string {
	return []string{"INPUT", "-i", iface, "-j", chain}
}

func Open(chain string, ports ...int) error {
	return Allow(chain, ports, nil)
}

func Allow(chain string, tcp, udp []int) error {
	ready.Lock()
	defer ready.Unlock()
	settle()
	return open(chain, tcp, udp)
}

func open(chain string, tcp, udp []int) error {
	if err := ensure(chain); err != nil {
		return err
	}
	if err := iptablesRun("-F", chain); err != nil {
		return err
	}
	for proto, ports := range map[string][]int{"tcp": tcp, "udp": udp} {
		for _, port := range ports {
			if err := iptablesRun(
				append([]string{"-A"}, acceptRule(chain, proto, port)...)...); err != nil {
				return err
			}
		}
	}
	return nil
}

func Close(chain string) error {
	ready.Lock()
	defer ready.Unlock()
	settle()

	if err := iptablesRun("-F", chain); err != nil && !errors.Is(err, errNoChain) {
		return err
	}
	return nil
}

func Opened(chain string, port int) (bool, error) {
	ready.Lock()
	defer ready.Unlock()
	settle()
	return has(acceptRule(chain, "tcp", port))
}

// firewall.sh flushes INPUT once the boot completes; the chains and their contents survive.
func Ensure() error {
	ready.Lock()
	defer ready.Unlock()
	settle()

	for _, chain := range All {
		if err := ensure(chain); err != nil {
			return err
		}
	}
	return nil
}

// INPUT ends in the vendor's own DROP.
func ensure(chain string) error {
	// -N fails when the chain already exists.
	if err := iptablesRun("-N", chain); err != nil && !errors.Is(err, errExists) {
		return err
	}

	there, err := has(jumpRule(chain))
	if err != nil || there {
		return err
	}
	return iptablesRun(append([]string{"-I"}, jumpRule(chain)...)...)
}

// iptables 1.4.20 takes -w without a timeout and then waits forever.
const lockWait = 5 * time.Second

func has(rule []string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), lockWait)
	defer cancel()

	err := exec.CommandContext(ctx, iptables, append([]string{"-w", "-C"}, rule...)...).Run()
	if err == nil {
		return true, nil
	}
	if ctx.Err() != nil {
		return false, fmt.Errorf("firewall: -C %s: %w", strings.Join(rule, " "), ctx.Err())
	}

	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return false, nil
	}
	return false, fmt.Errorf("firewall: %w", err)
}

// iptables reports these only in its message.
var (
	errExists  = errors.New("chain exists")
	errNoChain = errors.New("no such chain")
)

func iptablesRun(args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), lockWait)
	defer cancel()

	out, err := exec.CommandContext(ctx, iptables, append([]string{"-w"}, args...)...).
		CombinedOutput()
	if err == nil {
		return nil
	}

	switch said := string(out); {
	case strings.Contains(said, "Chain already exists"):
		return errExists
	case strings.Contains(said, "No chain/target/match by that name"):
		return errNoChain
	}
	return fmt.Errorf("firewall: iptables %s: %w: %s", strings.Join(args, " "), err, out)
}
