package update

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ygelfand/echolocal/internal/layout"
)

var testHooks = []string{layout.StartAnimation, layout.StopAnimation}

func TestTheHooksExitCleanlyAndNeverCallLedctrl(t *testing.T) {
	var stubbed []string
	for _, f := range BootFiles(testHooks) {
		if f.Path == layout.RollbackRC {
			continue
		}
		stubbed = append(stubbed, f.Path)

		if !strings.HasPrefix(f.Content, "#!/system/bin/sh\n") {
			t.Errorf("%s has no shebang:\n%s", f.Path, f.Content)
		}
		if !strings.HasSuffix(f.Content, "exit 0\n") {
			t.Errorf("%s does not end by exiting cleanly:\n%s", f.Path, f.Content)
		}
		if strings.Contains(f.Content, "/system/bin/ledctrl") {
			t.Errorf("%s still calls ledctrl", f.Path)
		}
		if f.Mode != 0o755 {
			t.Errorf("%s has mode %v, and init runs it", f.Path, f.Mode)
		}
	}
	if !slices.Equal(stubbed, testHooks) {
		t.Errorf("stubbed %v, want %v", stubbed, testHooks)
	}
}

func TestInitRunsThePreviousBinaryBeforeEchodStarts(t *testing.T) {
	files := BootFiles(testHooks)
	at := slices.IndexFunc(files, func(f File) bool { return f.Path == layout.RollbackRC })
	if at < 0 {
		t.Fatalf("no %s among the boot files", layout.RollbackRC)
	}
	rc := files[at]

	if rc.Mode&0o022 != 0 {
		t.Errorf("mode %v: init skips an rc file its group or others can write", rc.Mode)
	}

	var lines []string
	for line := range strings.SplitSeq(rc.Content, "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			lines = append(lines, line)
		}
	}
	// /data is mounted by then, and Amazon's rc starts echod's service at post-fs-data. exec has init wait; start would not.
	want := []string{
		"on late-fs",
		`exec u:r:su:s0 root root -- /system/bin/sh -c "[ ! -f ` + layout.PrevBinary + ` ] || exec ` +
			layout.PrevBinary + ` ` + RollbackCommand + `"`,
	}
	if !slices.Equal(lines, want) {
		t.Errorf("the rc file says %q, want %q", lines, want)
	}
}

func TestTheBootCommandRunsOnlyAnUpdateOnTrial(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh here")
	}
	_, command, ok := strings.Cut(rollbackRC, `sh -c "`)
	command, _, closed := strings.Cut(command, `"`)
	if !ok || !closed {
		t.Fatalf("no quoted command in:\n%s", rollbackRC)
	}
	previous := filepath.Join(t.TempDir(), "echod.prev")
	command = strings.ReplaceAll(command, layout.PrevBinary, filepath.ToSlash(previous))

	if out, err := exec.Command(sh, "-c", command).CombinedOutput(); err != nil || len(out) != 0 {
		t.Errorf("with nothing on trial: %v, %q", err, out)
	}
	if err := os.WriteFile(previous, []byte("#!"+sh+"\necho ran $1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(sh, "-c", command).CombinedOutput()
	if err != nil || string(out) != "ran "+RollbackCommand+"\n" {
		t.Errorf("with an update on trial: %v, %q", err, out)
	}
}

func TestABoardWithoutHooksGetsNoBootFiles(t *testing.T) {
	if files := BootFiles(nil); len(files) != 0 {
		t.Errorf("%v for a board with no hooks", files)
	}
}

func TestEnsureLeavesCurrentHooksAlone(t *testing.T) {
	dir := t.TempDir()
	paths := []string{filepath.Join(dir, "start.sh"), filepath.Join(dir, "stop.sh")}

	restore, rc := hooks, rollbackPath
	t.Cleanup(func() { hooks, rollbackPath, writable = restore, rc, remount })
	hooks = func() []string { return paths }
	rollbackPath = filepath.Join(dir, "rollback.rc")

	var remounts int
	writable = func(bool) error { remounts++; return nil }

	files := BootFiles(paths)
	for _, f := range files {
		if err := os.WriteFile(f.Path, []byte(f.Content), f.Mode); err != nil {
			t.Fatal(err)
		}
	}
	Ensure()
	if remounts != 0 {
		t.Errorf("remounted %d times with every boot file already current", remounts)
	}

	// An echod from before the rc file left its rollback in the first hook.
	if err := os.WriteFile(paths[0], []byte("#!/system/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(rollbackPath); err != nil {
		t.Fatal(err)
	}
	Ensure()
	if remounts != 2 {
		t.Errorf("remounted %d times, want writable then read-only", remounts)
	}
	for _, f := range files {
		if got, err := os.ReadFile(f.Path); err != nil || string(got) != f.Content {
			t.Errorf("%s was not brought up to date: %v", f.Path, err)
		}
	}
}
