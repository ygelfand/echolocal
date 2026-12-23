package update

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/ygelfand/echolocal/internal/layout"
)

func props(t *testing.T) map[string]string {
	t.Helper()
	at := map[string]string{}
	get, set := getProp, setProp
	t.Cleanup(func() { getProp, setProp = get, set })
	getProp = func(name string) (string, error) { return at[name], nil }
	setProp = func(name, value string) error { at[name] = value; return nil }
	return at
}

func updated(t *testing.T) (at map[string]string, reboots *int) {
	t.Helper()
	dir := somewhere(t)
	at = props(t)
	reboots = new(int)
	reboot = func() { *reboots++ }

	staged := filepath.Join(dir, "incoming")
	put(t, binary, "good")
	put(t, staged, "bad")
	if err := swap(staged, "1.2.3"); err != nil {
		t.Fatal(err)
	}
	return at, reboots
}

func put(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func holds(t *testing.T, path, want string) {
	t.Helper()
	if got, err := os.ReadFile(path); err != nil || string(got) != want {
		t.Errorf("%s holds %q, %v; want %q", filepath.Base(path), got, err, want)
	}
}

func TestASecondStartPutsThePreviousBinaryBack(t *testing.T) {
	mask := syscall.Umask(0o077)
	defer syscall.Umask(mask)
	at, reboots := updated(t)

	if Start() {
		t.Fatal("the first start of an update was told to leave")
	}
	holds(t, binary, "bad")

	if !Start() {
		t.Fatal("the second start was not told to leave")
	}
	holds(t, binary, "good")
	if info, err := os.Stat(binary); err != nil || info.Mode().Perm() != 0o755 {
		t.Errorf("the restored binary is not 0755: %v, %v", info, err)
	}
	if OnTrial() {
		t.Error("the restored binary is on trial")
	}
	if at[layout.RolledBackProp] != layout.Version || at[layout.TrialProp] != "" {
		t.Errorf("properties are %v", at)
	}
	if *reboots != 0 {
		t.Errorf("rebooted %d times", *reboots)
	}
	if exists(binary + ".part") {
		t.Error("the partial copy is still on /system")
	}
	if Start() {
		t.Error("the restored binary was told to leave")
	}
}

func TestAPreviousBinaryOnSystemIsPutBackToo(t *testing.T) {
	somewhere(t)
	props(t)
	put(t, binary, "bad")
	put(t, systemPrev, "good")

	Start()
	if !Start() {
		t.Fatal("the second start was not told to leave")
	}
	holds(t, binary, "good")
	if OnTrial() {
		t.Error("the restored binary is on trial")
	}
}

func TestAFailedRollbackRebootsAndKeepsBoth(t *testing.T) {
	at, reboots := updated(t)
	Start()
	writable = func(bool) error { return errors.New("read-only") }

	if !Start() {
		t.Fatal("the second start was not told to leave")
	}
	holds(t, binary, "bad")
	holds(t, prev, "good")
	if *reboots != 1 {
		t.Errorf("rebooted %d times, want once", *reboots)
	}
	if at[layout.RolledBackProp] != "" {
		t.Error("reported a rollback that did not happen")
	}
}

func TestAnAskedForRestartIsNotACrash(t *testing.T) {
	updated(t)
	Start()
	EndTrial()

	if Start() {
		t.Error("told to leave after a restart that was asked for")
	}
	holds(t, binary, "bad")
}

func TestAnotherVersionsTrialMarkDoesNotCount(t *testing.T) {
	at, _ := updated(t)
	at[layout.TrialProp] = "1"

	if Start() {
		t.Error("told to leave for a trial another version started")
	}
}

func TestOnlyABinaryThatRunsIsInstalled(t *testing.T) {
	dir := t.TempDir()
	for name, tc := range map[string]struct {
		body string
		ok   bool
	}{
		"runs":          {"#!/bin/sh\n[ \"$1\" = --version ]\n", true},
		"crashes":       {"#!/bin/sh\nexit 2\n", false},
		"not a program": {"\x7fELF nonsense", false},
	} {
		path := filepath.Join(dir, name)
		put(t, path, tc.body)
		if err := runs(context.Background(), path); (err == nil) != tc.ok {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestABinaryThatHangsIsNotInstalled(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hangs")
	put(t, path, "#!/bin/sh\nexec sleep 30\n")

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if err := runs(ctx, path); err == nil {
		t.Error("a binary that never answers was accepted")
	}
}
