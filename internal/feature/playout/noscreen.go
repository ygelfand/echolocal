//go:build noscreen

package playout

import "github.com/ygelfand/libcountertop/pkg/media/playout"

func screen() playout.Screen { return nil }
