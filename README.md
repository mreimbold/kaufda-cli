# Kaufda CLI

Search for product offers on kaufda.de from the command line.

## Quick Start

```bash
# Build
make build

# Search for offers
./kaufda-cli search Tomaten

# With options
./kaufda-cli search "Bio Milch" --limit 10 --json
```

## What You Get

```
$ ./kaufda-cli search Tomaten --limit 5
Retailer               Product                          Price   Valid Until  Description
REWE                   Bio Mini Rispentomaten           1,69 €  2026-01-03   Spanien Kl. II je 350-g-Schale
REWE                   Snacktomaten Mix                 1,49 €  2026-01-03   Marokko Kl. I 300-g-Schale
Netto Marken-Discount  Rispentomaten                    2,22 €  2026-01-10   Türkei Kl. I, Plastik unverpackt 1 kg
Lidl                   Tomaten Mix                      2,22 €  2026-01-03   Marokko/Spanien Klasse I 500 g
Penny                  Snack Tomaten                    1,29 €  2026-01-04   Niederlande/Spanien Kl. I 250 g
```

Output formats: tables (default), `--json`, or `--plain`.

## Requirements

- Go 1.21+

## Installation

```bash
make build
```

Build output: `./kaufda-cli`

## Commands

### search
```bash
kaufda search <query> [flags]

Flags:
  -n, --limit int   maximum number of results (default 20)
```

### Global Flags
```
      --json       machine-readable JSON output
      --plain      stable line-based output (no tables)
  -q, --quiet      suppress non-error output
  -v, --verbose    increase diagnostic verbosity (repeatable)
      --no-color   disable ANSI color
```
