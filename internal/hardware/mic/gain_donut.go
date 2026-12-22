//go:build board_donut

package mic

import "log/slog"

// The TLV320AIC3101s' control names have not been read from a donut yet: the driver's own routing and gain stand.
func routeInputs() {}

func applyGain(db int) {
	slog.Warn("microphone gain is not supported on this board yet", "db", db)
}
