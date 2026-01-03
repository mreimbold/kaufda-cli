package cli

import (
	"errors"
)

// CLI errors.
var (
	errJSONPlainConflict = errors.New(
		"--json and --plain are mutually exclusive",
	)
	errQuietVerboseConflict = errors.New(
		"--quiet and --verbose are mutually exclusive",
	)
)
