package installer

import (
	"strings"

	"github.com/ygelfand/echolocal/internal/layout"
	"github.com/ygelfand/echolocal/internal/update"
)

// ledctrl blocks in getService for the LedController binder service echod does not publish.

func disableBootAnimation(r *run) (string, bool, error) {
	files := update.BootFiles(r.board().BootHooks)
	if len(files) == 0 {
		return "no boot hooks on this board", true, nil
	}

	var done []string
	for _, f := range files {
		replaced, err := writeBootFile(r, f)
		if err != nil {
			return "", false, err
		}
		if replaced {
			done = append(done, f.Path)
		}
	}
	if len(done) == 0 {
		return "already stubbed", true, nil
	}

	r.reboot = true
	return strings.Join(done, ", "), false, nil
}

func writeBootFile(r *run, f update.File) (bool, error) {
	current, err := r.d.ReadFile(f.Path)
	if err == nil && string(current) == f.Content {
		return false, nil
	}

	if err := r.d.WriteFile(f.Path, []byte(f.Content), f.Mode); err != nil {
		return false, err
	}
	return true, r.d.Chcon(layout.OurLabel, f.Path)
}
