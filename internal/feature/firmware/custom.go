package firmware

import (
	"strings"

	"github.com/ygelfand/libcountertop/pkg/say"
	setting "github.com/ygelfand/libcountertop/pkg/settings"
	"github.com/ygelfand/libcountertop/pkg/system/firmware"

	"github.com/ygelfand/echolocal/internal/config"
	"github.com/ygelfand/echolocal/internal/update"
)

type Setting = setting.Setting[config.UpdateSource]

// The shared catalog has no words for the custom channel.
const words = `
update:
  channel:
    custom: Custom
  setting:
    custom_source:
      _: Custom update source
      help: 'For the Custom channel: a GitHub repository such as owner/echolocal, whose newest release is installed, or the address or device path of a manifest.json'
`

func init() {
	if err := say.Load("en", words); err != nil {
		panic(err)
	}
}

// custom shares the update domain and group, so the source sits under the channel.
func custom(f *firmware.Firmware[update.Manifest]) *setting.Controls[config.UpdateSource] {
	t := setting.NewTable("update", []setting.Group{firmware.Group}, []Setting{{
		Name:     "custom_source",
		Kind:     setting.Text,
		Group:    firmware.Group,
		ID:       "update_custom_source",
		Icon:     "mdi:link-variant",
		NoEntity: true,
		Read:     func(s *config.UpdateSource) string { return s.Source },
		Write: func(s *config.UpdateSource, v string) error {
			v = strings.TrimSpace(v)
			if v != "" {
				if _, err := update.ParseSource(v); err != nil {
					return err
				}
			}
			s.Source = v
			return nil
		},
	}}, setting.Messages{Text: say.T, Missing: say.Missing})
	return &setting.Controls[config.UpdateSource]{
		Table: t,
		Read:  config.UpdateSourceSection.Read,
		Save: func(s Setting, v string) error {
			if err := setting.Store(config.UpdateSourceSection, s, v); err != nil {
				return err
			}
			if f.Channel() == update.Custom.Label() {
				f.CheckLater()
			}
			return nil
		},
	}
}
