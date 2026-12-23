package update

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/ygelfand/echolocal/internal/layout"
)

// onTrial leaves the files as an update does before it has settled.
func onTrial(t *testing.T) (reported map[string]string) {
	t.Helper()
	dir := somewhere(t)

	was, set := updating, setProp
	t.Cleanup(func() { updating, setProp = was, set })
	updating = filepath.Join(dir, "updating")

	reported = map[string]string{}
	setProp = func(name, value string) error { reported[name] = value; return nil }

	staged := filepath.Join(dir, "incoming")
	for path, body := range map[string]string{binary: "good", staged: "broken"} {
		if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := swap(staged, "1.2.3"); err != nil {
		t.Fatal(err)
	}
	return reported
}

func holds(t *testing.T, path, want string) {
	t.Helper()
	if got, err := os.ReadFile(path); err != nil || string(got) != want {
		t.Errorf("%s holds %q, %v; want %q", filepath.Base(path), got, err, want)
	}
}

func TestRollbackPutsThePreviousBinaryBack(t *testing.T) {
	reported := onTrial(t)

	var mounts []bool
	writable = func(rw bool) error { mounts = append(mounts, rw); return nil }

	if err := Rollback(); err != nil {
		t.Fatal(err)
	}

	holds(t, binary, "good")
	if info, err := os.Stat(binary); err != nil || info.Mode().Perm()&0o100 == 0 {
		t.Errorf("the binary cannot be run: %v, %v", info, err)
	}
	if OnTrial() {
		t.Error("still on trial, so the next boot would roll back again")
	}
	if exists(updating) {
		t.Error("the version that was being installed is still recorded")
	}
	if got := reported[layout.RolledBackProp]; got != "1.2.3" {
		t.Errorf("reported %q rolled back, want 1.2.3", got)
	}
	if len(mounts) != 2 || !mounts[0] || mounts[1] {
		t.Errorf("remounts %v, want writable then read-only", mounts)
	}

	entries, err := os.ReadDir(filepath.Dir(binary))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("/system holds %d files after rolling back, want only the binary", len(entries))
	}
}

func TestRollbackWithNothingOnTrialTouchesNothing(t *testing.T) {
	somewhere(t)
	writable = func(bool) error { t.Error("remounted with nothing to put back"); return nil }

	if err := Rollback(); err != nil {
		t.Error(err)
	}
}

func TestARollbackThatCannotWriteKeepsThePreviousBinary(t *testing.T) {
	reported := onTrial(t)
	writable = func(bool) error { return errors.New("read-only") }

	if err := Rollback(); err == nil {
		t.Error("no error with /system read-only")
	}
	holds(t, binary, "broken")
	holds(t, prev, "good")
	if len(reported) != 0 {
		t.Errorf("reported %v without rolling back", reported)
	}
}

// A power cut in the middle of an update leaves only the set-aside copy and the previous one.
func TestRollbackWithoutABinaryInPlace(t *testing.T) {
	onTrial(t)
	if err := os.Remove(binary); err != nil {
		t.Fatal(err)
	}

	if err := Rollback(); err != nil {
		t.Fatal(err)
	}
	holds(t, binary, "good")
}
