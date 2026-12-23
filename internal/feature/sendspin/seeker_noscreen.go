//go:build noscreen

package sendspin

import sharedplayer "github.com/ygelfand/libcountertop/pkg/media/sendspin"

func seeker() sharedplayer.Seeker { return nil }
