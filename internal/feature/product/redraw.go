//go:build !noscreen

package product

import "github.com/ygelfand/echolocal/internal/feature/shell"

func redraw() { shell.Get().Redraw() }
