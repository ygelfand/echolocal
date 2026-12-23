//go:build noscreen

package sendspin

import sharedplayer "github.com/ygelfand/libcountertop/pkg/media/sendspin"

func waveform() sharedplayer.Waveform { return nil }
