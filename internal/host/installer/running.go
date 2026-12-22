package installer

import (
	"errors"
	"fmt"
	"strings"

	"github.com/ygelfand/echolocal/internal/layout"
)

// echo-dot-assist starts its own daemon and holds the same devices.
var otherFirmware = []string{
	"/system/hassmic",
	"/system/etc/init/hassmic.rc",
	"/sepolicy.pre-hassmic",
}

// checkRunning proves everything the patch relies on before the first file is written.
func checkRunning(r *run) (string, bool, error) {
	if !r.system().Running {
		return "this board is patched from recovery", true, nil
	}
	if detail, skip := r.done(); skip {
		return detail, true, nil
	}
	if r.state.recovery {
		return "", false, errors.New("the device is in recovery: start Fire OS and run this again")
	}
	if !r.state.rooted {
		return "", false, errors.New("adb is not root: finish the board's unlock first")
	}

	for _, path := range otherFirmware {
		there, err := r.d.Exists(path)
		if err != nil {
			return "", false, err
		}
		if there {
			return "", false, fmt.Errorf("%s is there: uninstall echo-dot-assist first", path)
		}
	}

	// With verity on, one changed block stops the partition from mounting.
	verity, err := r.d.Getprop("ro.boot.veritymode")
	if err != nil {
		return "", false, err
	}
	if verity != "disabled" {
		return "", false, fmt.Errorf(
			"ro.boot.veritymode is %q, want disabled: refusing to write",
			verity,
		)
	}

	if err := r.d.Remount(); err != nil {
		return "", false, err
	}
	if err := r.tryWriting(); err != nil {
		return "", false, fmt.Errorf("the system partition is still read-only: %w", err)
	}

	if r.system().Enforcing {
		err = r.tryEnforcing()
	} else {
		err = r.tryPermissive()
	}
	if err != nil {
		return "", false, err
	}
	return fmt.Sprintf(
		"verity off, writable, %s, policy accepted",
		wantMode(r.system()),
	), false, nil
}

// tryPermissive lasts until the reboot; the patch does the same from init.
func (r *run) tryPermissive() error {
	if err := r.setMode("0", "permissive"); err != nil {
		return err
	}
	return r.tryPolicy()
}

// tryEnforcing has the running system enforce the patched policy, and undoes the enforcing if that costs adb its root.
func (r *run) tryEnforcing() error {
	if err := r.tryPolicy(); err != nil {
		return err
	}
	if err := r.setMode("1", "enforcing"); err != nil {
		return err
	}
	if err := r.tryWriting(); err != nil {
		back := r.setMode("0", "permissive")
		return errors.Join(fmt.Errorf("root cannot write with selinux on: %w", err), back)
	}
	return nil
}

func (r *run) tryWriting() error {
	const probe = "/system/.echolocal"
	_, err := r.d.Shell("touch " + probe + " && rm " + probe)
	return err
}

func (r *run) setMode(value, want string) error {
	if _, err := r.d.Shell("setenforce " + value); err != nil {
		return fmt.Errorf("the kernel refuses setenforce %s: %w", value, err)
	}
	mode, err := r.d.Shell("getenforce")
	if err != nil {
		return err
	}
	if mode = strings.TrimSpace(mode); !strings.EqualFold(mode, want) {
		return fmt.Errorf("selinux is %s after setenforce %s", mode, value)
	}
	return nil
}

// tryPolicy has the running kernel load the patched policy, until the next boot. Written to the partition, one it
// refuses would stop init from starting.
func (r *run) tryPolicy() error {
	policy, err := r.d.ReadFile("/" + r.system().Policy)
	if err != nil {
		return err
	}
	patched, err := patchPolicy(policy, r.system().Enforcing)
	if err != nil {
		return err
	}

	const staged = "/data/local/tmp/echolocal-sepolicy"
	if err := r.d.WriteFile(staged, patched, 0o600); err != nil {
		return err
	}
	defer func() { _, _ = r.d.Shell("rm -f " + staged) }()

	if _, err := r.d.Shell("load_policy " + staged); err != nil {
		return fmt.Errorf("the kernel refuses the patched policy: %w", err)
	}
	return nil
}

const (
	originals = "/data/local/echolocal-originals"
	restorer  = originals + "/restore.sh"
)

// keepOriginals copies what the install changes, for restore.sh to put back. An existing copy is the older one, and
// stays.
func keepOriginals(r *run) (string, bool, error) {
	if !r.system().Running {
		return "this board is restored by a reflash", true, nil
	}
	if detail, skip := r.done(); skip {
		return detail, true, nil
	}
	kept, err := r.d.Exists(restorer)
	if err != nil {
		return "", false, err
	}
	if kept {
		return "already in " + originals, true, nil
	}

	script := restoreScript(r.board().Service, r.firewallHook())
	if _, err := r.d.Shell(
		copyScript(r.system().Policy, r.board().Service, r.board().BootHooks),
	); err != nil {
		return "", false, fmt.Errorf("copying the original files: %w", err)
	}
	// Written last, so it marks a complete copy.
	if err := r.d.WriteFile(restorer, []byte(script), 0o700); err != nil {
		return "", false, err
	}
	if _, err := r.d.Shell("sync"); err != nil {
		return "", false, err
	}
	return originals, false, nil
}

func copyScript(policy, service string, hooks []string) string {
	files := append([]string{"/" + policy, "/system/build.prop", service}, hooks...)
	// A subshell, so a failure still reports its status over adb.
	return fmt.Sprintf(`(set -e
rm -rf %[1]s
mkdir -p %[1]s/files
for f in %[2]s /*.rc /system/etc/init/*.rc /vendor/etc/init/*.rc; do
  [ -f "$f" ] || continue
  mkdir -p "%[1]s/files${f%%/*}"
  cp -p "$f" "%[1]s/files$f"
  cmp "$f" "%[1]s/files$f"
  ls -Zd "$f" >> %[1]s/labels
done
[ -s %[1]s/files/%[3]s ]
[ -s %[1]s/files/init.rc ]
sync)`, originals, strings.Join(files, " "), policy)
}

// restoreScript takes the root of the system partition: nothing in Fire OS, /system_root in recovery.
func restoreScript(service, firewallHook string) string {
	return fmt.Sprintf(`#!/system/bin/sh
# Puts back what installing EchoLocal changed. Reboot afterwards.
#   sh /data/local/echolocal-originals/restore.sh [/system_root]
at=${1%%/}
from=${0%%/*}/files
[ -n "$at" ] || %[1]s tools remount rw || mount -o remount,rw / || exit 1
[ -s "$from/sepolicy" ] || { echo "no originals in $from"; exit 1; }
rm -f "$at%[2]s" || exit 1
bad=0
cd "$from" || exit 1
for f in $(find . -type f); do
  f=${f#./}
  cmp -s "$f" "$at/$f" && continue
  if [ -f "$at/$f" ]; then cat "$f" > "$at/$f"; else cp -p "$f" "$at/$f"; fi
  cmp "$f" "$at/$f" || bad=1
done
while read -r a b; do
  case "$a" in u:*) label=$a f=$b;; *) label=$b f=$a;; esac
  case "$(ls -Zd "$at$f")" in *"$label"*) ;; *) chcon "$label" "$at$f" || bad=1;; esac
done < ../labels
sync
[ $bad = 0 ] || { echo "not everything was restored; do not reboot"; exit 1; }
rm -f "$at%[3]s"
rm -rf "$at%[4]s"
sync
echo restored
`, layout.Binary, service, firewallHook, layout.Dir)
}
