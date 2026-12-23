package update

import (
	"log/slog"
	"os"
	"os/exec"

	"github.com/ygelfand/echolocal/internal/board"
	"github.com/ygelfand/echolocal/internal/layout"
)

// Amazon's animation scripts run a ledctrl that waits forever on a binder service echod lacks.

var Stub = `#!/system/bin/sh
# Installed by EchoLocal, replacing a ledctrl call that waits forever on a binder service echod does
# not publish. echod drives the ring instead.
exit 0
`

var hooks = func() []string { return board.Detect().BootHooks }

// A File is one the boot reads or runs before echod.
type File struct {
	Path    string
	Content string
	Mode    os.FileMode
}

// BootFiles are the ones a board with these hooks needs.
func BootFiles(hooks []string) []File {
	if len(hooks) == 0 {
		return nil
	}
	files := make([]File, 0, len(hooks)+1)
	for _, path := range hooks {
		files = append(files, File{Path: path, Content: Stub, Mode: 0o755})
	}
	// init skips an rc file that its group or others can write.
	return append(files, File{Path: rollbackPath, Content: rollbackRC, Mode: 0o644})
}

var rollbackPath = layout.RollbackRC

func Ensure() {
	var stale []File
	for _, f := range BootFiles(hooks()) {
		if have, err := os.ReadFile(f.Path); err == nil && string(have) == f.Content {
			continue
		}
		stale = append(stale, f)
	}
	if len(stale) == 0 {
		return
	}

	if err := writable(true); err != nil {
		slog.Error("remounting to update the boot files failed", "err", err)
		return
	}
	defer func() {
		if err := writable(false); err != nil {
			slog.Error("remounting read-only failed", "err", err)
		}
	}()

	for _, f := range stale {
		if err := write(f); err != nil {
			slog.Error("updating a boot file failed", "path", f.Path, "err", err)
			continue
		}
		slog.Info("boot file updated", "path", f.Path)
	}
}

func write(f File) error {
	if err := os.WriteFile(f.Path, []byte(f.Content), f.Mode); err != nil {
		return err
	}
	if out, err := exec.Command("chcon", layout.OurLabel, f.Path).CombinedOutput(); err != nil {
		slog.Warn("labelling a boot file failed", "path", f.Path, "err", err, "output", string(out))
	}
	return nil
}
