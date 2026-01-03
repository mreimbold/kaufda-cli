// Package output provides output formatting utilities.
package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
)

const (
	tableMinWidth = 0
	tableTabWidth = 0
	tablePadding  = 2
	tablePadChar  = ' '
	tableFlags    = 0
	tabSeparator  = "\t"
	newlineSuffix = "\n"
)

// WriteJSON writes data as JSON to stdout.
func WriteJSON(data any) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")

	err := encoder.Encode(data)
	if err != nil {
		return fmt.Errorf("encode json: %w", err)
	}

	return nil
}

// WriteTable writes rows as a formatted table.
func WriteTable(headers []string, rows [][]string) error {
	var buffer bytes.Buffer

	writer := tabwriter.NewWriter(
		&buffer,
		tableMinWidth,
		tableTabWidth,
		tablePadding,
		tablePadChar,
		tableFlags,
	)

	// Write header
	_, _ = fmt.Fprintln(writer, strings.Join(headers, tabSeparator))

	// Write rows
	for _, row := range rows {
		_, _ = fmt.Fprintln(writer, strings.Join(row, tabSeparator))
	}

	err := writer.Flush()
	if err != nil {
		return fmt.Errorf("flush table writer: %w", err)
	}

	output := strings.TrimRight(buffer.String(), newlineSuffix)

	_, err = os.Stdout.WriteString(output + newlineSuffix)
	if err != nil {
		return fmt.Errorf("write table: %w", err)
	}

	return nil
}

// WritePlain writes rows in tab-separated format.
func WritePlain(headers []string, rows [][]string) error {
	headerLine := strings.Join(headers, tabSeparator) + newlineSuffix

	_, err := os.Stdout.WriteString(headerLine)
	if err != nil {
		return fmt.Errorf("write header: %w", err)
	}

	for _, row := range rows {
		rowLine := strings.Join(row, tabSeparator) + newlineSuffix

		_, err = os.Stdout.WriteString(rowLine)
		if err != nil {
			return fmt.Errorf("write row: %w", err)
		}
	}

	return nil
}

// WriteLine writes a single line to stdout.
func WriteLine(line string) error {
	_, err := os.Stdout.WriteString(line + newlineSuffix)
	if err != nil {
		return fmt.Errorf("write line: %w", err)
	}

	return nil
}
