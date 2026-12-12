//go:build board_biscuit

package control

import (
	harness "github.com/ygelfand/libcountertop/pkg/runtime/control"
	"github.com/ygelfand/libcountertop/pkg/runtime/control/castcmd"
)

func showing(*harness.Tree) {}

func castPage() func() castcmd.Page { return nil }
