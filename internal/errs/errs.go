// Package errs defines shared error types.
package errs

import "errors"

var (
	// ErrNoResults indicates no offers were found.
	ErrNoResults = errors.New("no offers found")
	// ErrInvalidQuery indicates an empty or invalid search query.
	ErrInvalidQuery = errors.New("invalid search query")
	// ErrNetworkFailure indicates a network request failed.
	ErrNetworkFailure = errors.New("network request failed")
	// ErrParseFailure indicates response parsing failed.
	ErrParseFailure = errors.New("failed to parse response")
)
