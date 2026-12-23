package echod

import (
	"github.com/spf13/cobra"

	"github.com/ygelfand/echolocal/internal/board"
	"github.com/ygelfand/echolocal/internal/defaults"
)

func newToolsCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "tools",
		Short: "Hardware diagnostics run on the device",
		Long: "Direct access to the device's audio and LED hardware, for characterising it\n" +
			"and for checking a unit after install.",
		// So a measurement is taken at the gain the service would use.
		PersistentPreRun: func(*cobra.Command, []string) { defaults.Use(board.Detect()) },
	}
	c.AddCommand(newMicCmd(), newLEDCmd(), newInfoCmd(), newButtonsCmd(), newI2CCmd(), newMuteCmd(),
		newMixerCmd(), newPlayCmd(), newWakeCmd(), newVoiceCmd(), newMediaCmd(), newEchoCmd(),
		newRemountCmd())
	return c
}
