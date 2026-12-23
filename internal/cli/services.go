package cli

import (
	"net/http"

	api "github.com/orpheus-agents/orpheus-space/client"
	"github.com/spf13/cobra"
)

func serviceCommand(o *options) *cobra.Command {
	var codes []string
	var search, cursor string
	var limit int
	cmd := &cobra.Command{Use: "services", Short: "Read one service page and use next_cursor or prev_cursor to continue", Args: cobra.NoArgs}
	cmd.Flags().StringArrayVar(&codes, "code", nil, "Exact service code (repeat for up to 50 codes)")
	cmd.Flags().StringVar(&search, "search", "", "Case-insensitive text in a code, name or description")
	cmd.Flags().IntVar(&limit, "limit", 50, "Page size (1–200)")
	cmd.Flags().StringVar(&cursor, "cursor", "", "Page cursor for the same filters")
	cmd.MarkFlagsMutuallyExclusive("code", "search")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		p := api.GetServicesParams{Limit: &limit}
		if cmd.Flags().Changed("code") {
			p.Code = &codes
		}
		if cmd.Flags().Changed("search") {
			p.Search = &search
		}
		if cmd.Flags().Changed("cursor") {
			p.Cursor = &cursor
		}
		return o.call(func(c *api.Client) (*http.Response, error) { return c.GetServices(cmd.Context(), &p) })
	}
	return cmd
}
