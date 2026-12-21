//go:build board_biscuit

package frontend

import (
	"image"
	"net/http"

	"github.com/ygelfand/libcountertop/pkg/input/textentry"
	"github.com/ygelfand/libcountertop/pkg/runtime/webapi"
)

var shot func() (image.Image, error)

func addDesktop(map[string]http.Handler, *textentry.Controller) {}

// appGroups is none: an Echo Dot has no Apps screen.
func appGroups() webapi.AppGroups { return nil }

func iptvPage() http.Handler { return nil }
