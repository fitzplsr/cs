package cli

import (
	"fmt"
	"net/http"

	"cs-progress-tracker/app/internal/app"
	"cs-progress-tracker/app/internal/server"
	"github.com/spf13/cobra"
)

func newServeCommand(cfg *app.Config) *cobra.Command {
	var host string
	var port int
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start local web dashboard",
		RunE: func(cmd *cobra.Command, args []string) error {
			addr := fmt.Sprintf("%s:%d", host, port)
			fmt.Fprintf(cmd.OutOrStdout(), "Serving dashboard at http://%s\n", addr)
			return http.ListenAndServe(addr, server.NewHandler(cfg.Root))
		},
	}
	cmd.Flags().StringVar(&host, "host", "127.0.0.1", "dashboard bind host")
	cmd.Flags().IntVar(&port, "port", 8080, "dashboard port")
	return cmd
}
