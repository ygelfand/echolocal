package echod

import (
	"log/slog"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/ygelfand/echolocal/internal/logging"
	"github.com/ygelfand/echolocal/internal/update"
)

// init waits for this command before it goes on booting.
const rollbackLimit = 2 * time.Minute

func newRollbackCmd() *cobra.Command {
	return &cobra.Command{
		Use:    update.RollbackCommand,
		Short:  "Put back the echod an unsettled update replaced",
		Long:   "init runs this at boot, from the previous binary. It does nothing without an update on trial.",
		Hidden: true,
		Args:   cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			h := logging.Log.Open(cmd.ErrOrStderr())
			defer h.Close()
			slog.SetDefault(slog.New(h))

			time.AfterFunc(rollbackLimit, func() {
				slog.Error("rolling back took too long, booting without it")
				os.Exit(1)
			})

			err := update.Rollback()
			if err != nil {
				slog.Error("rolling back an update failed", "err", err)
			}
			return err
		},
	}
}
