// Package search handles offer search operations.
package search

import (
	"context"
	"errors"
	"fmt"

	"github.com/mreimbold/kaufda-cli/internal/app"
	"github.com/mreimbold/kaufda-cli/internal/kaufda"
	"github.com/mreimbold/kaufda-cli/internal/output"
)

const (
	defaultLimit      = 20
	descriptionMaxLen = 40
	ellipsisSuffixLen = 3
	zeroValue         = 0
)

// Static errors.
var (
	// ErrQueryRequired is returned when no search query is provided.
	ErrQueryRequired = errors.New("query is required")
	// ErrNoOffers is returned when no offers match the query.
	ErrNoOffers = errors.New("no offers found")
)

// Options captures search query parameters.
type Options struct {
	Query string
	City  string
	Limit int
}

// Run executes the search and writes output.
func Run(
	ctx context.Context,
	opts Options,
	appOpts app.Options,
) error {
	if opts.Query == "" {
		return app.NewExitError(
			app.ExitCodeUsage,
			ErrQueryRequired,
		)
	}

	effectiveLimit := opts.Limit
	if effectiveLimit <= zeroValue {
		effectiveLimit = defaultLimit
	}

	client := kaufda.NewClient()

	result, err := client.Search(ctx, opts.Query, opts.City, effectiveLimit)
	if err != nil {
		return app.NewExitError(app.ExitCodeNetwork, err)
	}

	if len(result.Offers) == zeroValue {
		return app.NewExitError(
			app.ExitCodeSuccess,
			fmt.Errorf("%w for %q", ErrNoOffers, opts.Query),
		)
	}

	return writeOutput(appOpts, result)
}

func writeOutput(opts app.Options, result *kaufda.SearchResult) error {
	if opts.Quiet {
		return nil
	}

	if opts.JSON {
		return writeJSON(result)
	}

	headers := []string{
		"Retailer", "Product", "Price", "Valid Until", "Description",
	}
	rows := buildRows(result.Offers)

	if opts.Plain {
		return writePlain(headers, rows)
	}

	return writeTable(headers, rows)
}

func writeJSON(result *kaufda.SearchResult) error {
	err := output.WriteJSON(result)
	if err != nil {
		return fmt.Errorf("write json: %w", err)
	}

	return nil
}

func writePlain(headers []string, rows [][]string) error {
	err := output.WritePlain(headers, rows)
	if err != nil {
		return fmt.Errorf("write plain: %w", err)
	}

	return nil
}

func writeTable(headers []string, rows [][]string) error {
	err := output.WriteTable(headers, rows)
	if err != nil {
		return fmt.Errorf("write table: %w", err)
	}

	return nil
}

func buildRows(offers []kaufda.Offer) [][]string {
	rows := make([][]string, zeroValue, len(offers))

	for _, offer := range offers {
		validUntil := ""
		if !offer.ValidUntil.IsZero() {
			validUntil = offer.ValidUntil.Format("2006-01-02")
		}

		rows = append(rows, []string{
			offer.PublisherName,
			offer.Title,
			offer.PriceFormatted,
			validUntil,
			truncate(offer.Description, descriptionMaxLen),
		})
	}

	return rows
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}

	return s[:maxLen-ellipsisSuffixLen] + "..."
}
