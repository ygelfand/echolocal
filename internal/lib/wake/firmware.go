package wake

import (
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"

	"github.com/ygelfand/libcountertop/pkg/inference/pryon"
	sharedwake "github.com/ygelfand/libcountertop/pkg/inference/wake"
	"github.com/ygelfand/libcountertop/pkg/network/releases"
)

// What a Dot's firmware carries of Amazon's engine, against where pryon.Catalog looks for its downloads.
var firmware = map[string]string{
	"/system/lib/libpryon.so":                  "lib/libpryon.so",
	"/system/local/models/keyword/en-US/ALEXA": "models/en-US/ALEXA",
}

// The published archive's ALEXA model also hears Hey Disney; the firmware's does not.
const firmwareKeyword = "ALEXA"

func downloads() bool {
	_, err := releases.File("", "")
	return !errors.Is(err, releases.ErrNoFiles)
}

// present offers only what the firmware has, for a build that has nowhere to download the others from.
type present struct{ *pryon.Catalog }

func (p present) Models() []sharedwake.Model {
	return slices.DeleteFunc(p.Catalog.Models(), func(m sharedwake.Model) bool {
		_, err := os.Stat(m.Path)
		return err != nil || m.Keyword != firmwareKeyword
	})
}

// link leaves what is already in dir alone.
func link(root, dir string) {
	for from, to := range firmware {
		from, to = filepath.Join(root, from), filepath.Join(dir, to)
		if _, err := os.Stat(from); err != nil {
			continue
		}
		if _, err := os.Lstat(to); err == nil {
			continue
		}
		err := os.MkdirAll(filepath.Dir(to), 0o755)
		if err == nil {
			err = os.Symlink(from, to)
		}
		if err != nil {
			slog.Error("linking the firmware's wake word files failed", "file", from, "err", err)
		}
	}
}
