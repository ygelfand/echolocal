package diag

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ygelfand/libcountertop/pkg/system/metrics"
)

func TestTheBoardsLightSensorIsTheOneThatReads(t *testing.T) {
	if (metrics.Reader{}).LuxPath() != "" {
		t.Skip("this machine has a light sensor of its own")
	}

	root := t.TempDir()
	put := func(device, body string) string {
		at := filepath.Join(root, device, "in_illuminance0_input")
		if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(at, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return at
	}
	input := filepath.Join(root, "iio:device*", "in_illuminance0_input")

	if got := luxPath(input); got != "" {
		t.Errorf("with no sensor, luxPath() = %q", got)
	}
	put("iio:device0", "\n")
	want := put("iio:device1", "22\n")
	if got := luxPath(input); got != want {
		t.Errorf("luxPath() = %q, want %q", got, want)
	}
	if got := luxPath(""); got != "" {
		t.Errorf("on a board that names no sensor, luxPath() = %q", got)
	}
}
