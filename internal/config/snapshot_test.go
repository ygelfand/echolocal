package config

import (
	"testing"

	"github.com/ygelfand/libcountertop/pkg/settings/settingtest"
)

func TestACloneSharesNothingWithItsOriginal(t *testing.T) {
	settingtest.Detached(t, cloneConfig)
}
