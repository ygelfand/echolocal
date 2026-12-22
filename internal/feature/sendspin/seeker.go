//go:build !board_biscuit

package sendspin

import (
	"github.com/ygelfand/libcountertop/pkg/homeassistant/musicassistant"
	sharedplayer "github.com/ygelfand/libcountertop/pkg/media/sendspin"

	"github.com/ygelfand/echolocal/internal/feature/product"
)

func seeker() sharedplayer.Seeker {
	return musicassistant.BuildSeeker(product.Get(), ClientID)
}
