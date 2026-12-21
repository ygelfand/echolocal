package logging

import (
	"log/slog"

	"github.com/ygelfand/libcountertop/pkg/android/logd"

	"github.com/ygelfand/echolocal/internal/android/prop"
	"github.com/ygelfand/echolocal/internal/layout"
)

var Log = logd.NewLog(layout.LogTag)

var Levels levels

type levels struct{}

func (levels) LevelName() string { return Log.LevelName() }

func (levels) SetLevelName(name string) error {
	if err := Log.SetLevelName(name); err != nil {
		return err
	}
	priority := "I"
	if Log.Level.Level() < slog.LevelInfo {
		priority = "D"
	}
	return prop.Set("log.tag."+layout.LogTag, priority)
}
