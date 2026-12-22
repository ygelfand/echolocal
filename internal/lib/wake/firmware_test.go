package wake

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ygelfand/libcountertop/pkg/inference/pryon"
)

func put(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestTheFirmwaresAlexaNeedsNoDownload(t *testing.T) {
	root, dir := t.TempDir(), t.TempDir()
	put(t, filepath.Join(root, "system/lib/libpryon.so"), "library")
	put(t, filepath.Join(root, "system/local/models/keyword/en-US/ALEXA/pryon.manifest"), "model")

	c := pryon.NewCatalog(dir, func() bool { return true })
	alexa := pryon.ID("en-US", "ALEXA")
	if err := c.Ensure(context.Background(), alexa, func(float32) {}); err == nil {
		t.Fatal("a build with no file host got Alexa from somewhere")
	}

	link(root, dir)
	link(root, dir)
	if err := c.Ensure(context.Background(), alexa, func(float32) {}); err != nil {
		t.Errorf("Alexa: %v", err)
	}
	var offered []string
	for _, m := range (present{c}).Models() {
		offered = append(offered, m.ID)
	}
	if !slices.Equal(offered, []string{alexa}) {
		t.Errorf("offers %v, want only %s", offered, alexa)
	}
	if _, err := c.Stop(context.Background()); err != nil {
		t.Errorf("stop: %v", err)
	}
}

func TestFilesAlreadyThereAreKept(t *testing.T) {
	root, dir := t.TempDir(), t.TempDir()
	put(t, filepath.Join(root, "system/lib/libpryon.so"), "firmware")
	put(t, filepath.Join(dir, "lib/libpryon.so"), "downloaded")

	link(root, dir)
	got, err := os.ReadFile(filepath.Join(dir, "lib/libpryon.so"))
	if err != nil || string(got) != "downloaded" {
		t.Errorf("the library is %q, %v, want the downloaded one", got, err)
	}
}
