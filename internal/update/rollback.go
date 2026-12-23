package update

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/ygelfand/echolocal/internal/android/prop"
	"github.com/ygelfand/echolocal/internal/layout"
)

// RollbackCommand is the echod subcommand init runs out of the previous binary.
const RollbackCommand = "rollback"

// The binary on /system is the one that may not run, so init has the previous one put itself back, and waits for it
// before starting echod. It goes through sh because an enforcing policy lets init run nothing on /data itself.
//
// Amazon starts echod's service at post-fs-data. late-fs is the trigger before that, with /data mounted, so the order
// in which init reads the rc files does not matter.
var rollbackRC = fmt.Sprintf(
	`# Installed by EchoLocal. Puts back the echod an update replaced, if a boot finds that update still on trial.
on late-fs
    exec u:r:su:s0 root root -- /system/bin/sh -c "[ ! -f %[1]s ] || exec %[1]s %[2]s"
`,
	layout.PrevBinary,
	RollbackCommand,
)

// Rollback puts the previous binary back. Commit files that binary away once an update has run long enough to be
// believed, so one found at boot belongs to an update that did not settle.
func Rollback() error {
	if !exists(prev) {
		return nil
	}

	was := "1"
	if b, err := os.ReadFile(updating); err == nil && len(b) > 0 {
		was = strings.TrimSpace(string(b))
	}
	slog.Warn("rolling back to the previous echod: an update did not settle", "version", was)

	if err := onSystem(putBack); err != nil {
		return fmt.Errorf("update: rolling back: %w", err)
	}
	// Last, so a power cut before this rolls back again.
	if err := os.Remove(prev); err != nil {
		return err
	}
	_ = os.Remove(updating)

	if err := setProp(layout.RolledBackProp, was); err != nil {
		slog.Error("reporting the rollback failed", "err", err)
	}
	slog.Info("rolled back", "from", was)
	return nil
}

var setProp = prop.Set

// putBack leaves either the update or the previous binary in place at every step.
func putBack() error {
	// The update left this copy, and /system may not have room for a third.
	if err := os.Remove(aside); err != nil && !os.IsNotExist(err) {
		slog.Warn("clearing the set-aside binary failed", "err", err)
	}

	part := binary + ".part"
	if err := copyTo(prev, part); err != nil {
		_ = os.Remove(part)
		return err
	}
	if err := copyLabel(binary, part); err != nil {
		slog.Warn("labelling the previous binary failed", "err", err)
	}
	if err := os.Rename(part, binary); err != nil {
		_ = os.Remove(part)
		return err
	}
	if err := syncDir(filepath.Dir(binary)); err != nil {
		slog.Warn("syncing the restored binary's directory failed", "err", err)
	}
	return nil
}

func syncDir(path string) error {
	d, err := os.Open(path)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
