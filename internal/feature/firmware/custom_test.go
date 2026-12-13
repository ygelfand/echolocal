package firmware

import (
	"testing"

	"github.com/ygelfand/echolocal/internal/config"
)

func TestTheCustomSourceIsChecked(t *testing.T) {
	s, ok := custom(nil).Table.Find("custom_source")
	if !ok {
		t.Fatal("no custom_source setting")
	}
	var c config.UpdateSource
	for _, v := range []string{"drcursor/echolocal", "https://example.com/manifest.json", "http://192.168.1.20/m.json", "/data/local/tmp/manifest.json"} {
		if err := s.Write(&c, " "+v+" "); err != nil || c.Source != v {
			t.Errorf("source %q: %v, saved %q", v, err, c.Source)
		}
	}
	if err := s.Write(&c, "ftp://example.com/manifest.json"); err == nil {
		t.Error("an ftp address was taken")
	}
	if err := s.Write(&c, ""); err != nil || c.Source != "" {
		t.Errorf("clearing the source: %v, left %q", err, c.Source)
	}
}
