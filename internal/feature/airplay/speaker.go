//go:build noscreen

package airplay

import sharedairplay "github.com/ygelfand/libcountertop/pkg/media/airplay"

func screen(*sharedairplay.Options) {}
