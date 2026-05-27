package cli

import (
	"fmt"
	"net/http"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/server"
	"github.com/spf13/cobra"
)

func newServeCommand(cfg *app.Config) *cobra.Command {
	var port int
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start local web dashboard",
		RunE: func(cmd *cobra.Command, args []string) error {
			addr := fmt.Sprintf("127.0.0.1:%d", port)
			fmt.Fprintf(cmd.OutOrStdout(), "Serving dashboard at http://%s\n", addr)
			return http.ListenAndServe(addr, server.NewHandler(cfg.Root))
		},
	}
	cmd.Flags().IntVar(&port, "port", 8080, "dashboard port")
	return cmd
}
