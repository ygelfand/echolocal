package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const tagged = `{"version": "0.0.14-dev.1", "binaries": {"arm64": {
	"url": "https://example.com/echod",
	"sha256": "0000000000000000000000000000000000000000000000000000000000000000",
	"size": 1}}}`

func TestTheCustomChannelIsOffered(t *testing.T) {
	var labels []string
	for _, c := range Channels() {
		labels = append(labels, c.Label())
	}
	if got := strings.Join(labels, " "); got != "stable dev custom" {
		t.Errorf("channels = %s", got)
	}
	if _, err := Custom.Manifest(context.Background()); err == nil {
		t.Error("the custom channel named a manifest of its own")
	}
}

func TestParseSource(t *testing.T) {
	for raw, want := range map[string]Source{
		"/data/local/tmp/manifest.json":               {Manifest: "/data/local/tmp/manifest.json"},
		"file:///data/local/tmp/manifest.json":        {Manifest: "file:///data/local/tmp/manifest.json"},
		"drcursor/echolocal":                          {Repo: "https://github.com/drcursor/echolocal"},
		" drcursor/echolocal.git ":                    {Repo: "https://github.com/drcursor/echolocal"},
		"https://github.com/drcursor/echolocal":       {Repo: "https://github.com/drcursor/echolocal"},
		"https://www.github.com/drcursor/echolocal/":  {Repo: "https://github.com/drcursor/echolocal"},
		"https://example.com/echolocal/manifest.json": {Manifest: "https://example.com/echolocal/manifest.json"},
		"http://192.168.1.20:8000/manifest.json":      {Manifest: "http://192.168.1.20:8000/manifest.json"},
		"https://github.com/o/r/releases/download/v1/manifest.json": {
			Manifest: "https://github.com/o/r/releases/download/v1/manifest.json",
		},
	} {
		got, err := ParseSource(raw)
		if err != nil || got != want {
			t.Errorf("ParseSource(%q) = %+v, %v; want %+v", raw, got, err, want)
		}
	}
	for _, raw := range []string{"", "echolocal", "data/local/manifest.json", "ftp://example.com/manifest.json", "http:///m.json"} {
		if _, err := ParseSource(raw); err == nil {
			t.Errorf("ParseSource(%q) was taken", raw)
		}
	}
}

func fakeGitHub(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/o/r/releases.atom":
			_, _ = w.Write([]byte(`<feed xmlns="http://www.w3.org/2005/Atom"><entry>
				<link href="https://github.com/o/r/releases/tag/0.0.14-dev.1"/></entry></feed>`))
		case "/o/r/releases/download/0.0.14-dev.1/manifest.json", "/manifest.json":
			_, _ = w.Write([]byte(tagged))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestASourceFetches(t *testing.T) {
	srv := fakeGitHub(t)
	for _, s := range []Source{{Repo: srv.URL + "/o/r"}, {Manifest: srv.URL + "/manifest.json"}} {
		m, err := s.Fetch(context.Background())
		if err != nil || m.Version != "0.0.14-dev.1" {
			t.Errorf("%+v fetched %+v, %v", s, m, err)
		}
	}
	path := filepath.Join(t.TempDir(), "manifest.json")
	if err := os.WriteFile(path, []byte(tagged), 0o600); err != nil {
		t.Fatal(err)
	}
	if m, err := (Source{Manifest: path}).Fetch(context.Background()); err != nil ||
		m.Version != "0.0.14-dev.1" {
		t.Errorf("a manifest on the device fetched %+v, %v", m, err)
	}
	if _, err := (Source{Manifest: srv.URL + "/missing.json"}).Fetch(
		context.Background(),
	); err == nil {
		t.Error("a missing manifest was read")
	}
}
