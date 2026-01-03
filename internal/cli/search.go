package cli

import (
	"github.com/mreimbold/kaufda-cli/internal/app"
	"github.com/mreimbold/kaufda-cli/internal/services/search"
	"github.com/spf13/cobra"
)

func newSearchCommand(appOpts *app.Options) *cobra.Command {
	var opts search.Options

	//nolint:exhaustruct // Cobra command defaults are intentional.
	searchCmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search for product offers",
		Long: `Search for product offers on kaufda.de.

Examples:
  kaufda search Tomaten
  kaufda search "Bio Milch" --limit 10
  kaufda search Butter --json`,
		Args: cobra.MinimumNArgs(minimumArgs),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts.Query = args[firstArgIndex]
			opts.City = appOpts.City

			return search.Run(cmd.Context(), opts, *appOpts)
		},
	}

	searchCmd.Flags().IntVarP(
		&opts.Limit,
		"limit",
		"n",
		defaultLimit,
		"maximum number of results",
	)

	return searchCmd
}
