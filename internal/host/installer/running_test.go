package installer

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ygelfand/echolocal/internal/board"
	"github.com/ygelfand/echolocal/internal/host/sysimg"
)

func TestARunningBoardIsNotDoneUntilItsNextBootIsPermissive(t *testing.T) {
	s := state{rooted: true, permissive: true, unpatched: true}
	if s.ready() {
		t.Error("ready after setenforce alone, which a reboot undoes")
	}
}

func TestARunningBoardStaysOutOfRecovery(t *testing.T) {
	r := &run{state: state{rooted: true, unpatched: true}}
	r.cfg.Profile.System = sysimg.Donut
	for name, step := range map[string]func(*run) (string, bool, error){
		"bootRecovery": bootRecovery, "bootAndroid": bootAndroid,
	} {
		if _, skip, err := step(r); err != nil || !skip {
			t.Errorf("%s: skip=%t err=%v, want skipped", name, skip, err)
		}
	}
}

func TestARunningBoardStartsEchodWithTheReboot(t *testing.T) {
	r := &run{}
	r.cfg.Profile.System = sysimg.Donut
	if _, skip, err := startService(r); err != nil || !skip || !r.reboot {
		t.Errorf("skip=%t err=%v reboot=%t, want skipped with a reboot due", skip, err, r.reboot)
	}
}

func TestRunningChecksRefuseRecoveryAndMissingRoot(t *testing.T) {
	for name, s := range map[string]state{
		"recovery": {rooted: true, recovery: true},
		"no root":  {},
	} {
		r := &run{state: s}
		r.cfg.Profile.System = sysimg.Donut
		if _, _, err := checkRunning(r); err == nil {
			t.Errorf("%s: went on to patch the running system", name)
		}
	}
}

func TestRestorePutsTheOriginalsBack(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	dir := t.TempDir()
	kept, root := filepath.Join(dir, "kept"), filepath.Join(dir, "root")
	service := board.Donut.Service

	write := func(path, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		"/sepolicy": "stock policy",
		"/init.rc":  "stock rc",
		service:     "stock service",
	}
	for path, body := range files {
		write(filepath.Join(kept, "files", path), body)
		if path != service {
			write(filepath.Join(root, path), "patched")
		}
	}
	echod := filepath.Join(root, "/system/app/echod/echod")
	write(echod, "echod")
	write(filepath.Join(root, board.Donut.FirewallHook), "ours")
	if err := os.MkdirAll(filepath.Dir(filepath.Join(root, service)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(echod, filepath.Join(root, service)); err != nil {
		t.Fatal(err)
	}

	// Stand-ins for toybox's, which know SELinux labels where the host's may not.
	bin, relabelled := filepath.Join(dir, "bin"), filepath.Join(dir, "relabelled")
	write(filepath.Join(bin, "ls"), "#!/bin/sh\necho u:object_r:system_file:s0 $2\n")
	write(filepath.Join(bin, "chcon"), "#!/bin/sh\necho $1 $2 >> "+relabelled+"\n")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	write(filepath.Join(kept, "labels"),
		"u:object_r:system_file:s0 /sepolicy\n"+board.Donut.StockLabel+" "+service+"\n")

	script := filepath.Join(kept, "restore.sh")
	write(script, restoreScript(service, board.Donut.FirewallHook))
	out, err := exec.Command(sh, script, root).CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if !strings.Contains(string(out), "restored") {
		t.Errorf("restore said %q", out)
	}
	for path, want := range files {
		got, err := os.ReadFile(filepath.Join(root, path))
		if err != nil || string(got) != want {
			t.Errorf("%s holds %q, %v; want %q", path, got, err, want)
		}
	}
	got, err := os.ReadFile(relabelled)
	if want := board.Donut.StockLabel + " " + filepath.Join(
		root,
		service,
	) + "\n"; err != nil ||
		string(got) != want {
		t.Errorf("relabelled %q, %v; want only %q", got, err, want)
	}
	for _, path := range []string{"/system/app/echod", board.Donut.FirewallHook} {
		if _, err := os.Stat(filepath.Join(root, path)); err == nil {
			t.Errorf("%s was left behind", path)
		}
	}
}
