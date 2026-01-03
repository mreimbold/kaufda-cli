# kaufda-cli

[![CI](https://github.com/mreimbold/kaufda-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/mreimbold/kaufda-cli/actions/workflows/ci.yml)
[![Release](https://github.com/mreimbold/kaufda-cli/actions/workflows/release.yml/badge.svg)](https://github.com/mreimbold/kaufda-cli/actions/workflows/release.yml)

kaufda-cli is a command-line tool for searching product offers on kaufda.de
directly from your terminal.

## Features

- Search for product offers across German retailers
- Output formats: table (default), JSON, plain text
- Configurable result limits
- Colorized output with option to disable
- Query multiple retailers at once

## Install

### Homebrew

```bash
brew install mreimbold/tap/kaufda-cli
```

### Releases

Download a prebuilt binary from the [GitHub Releases page](https://github.com/mreimbold/kaufda-cli/releases).

### Go install

```bash
go install github.com/mreimbold/kaufda-cli/cmd/kaufda@latest
```

### Build from source

```bash
git clone https://github.com/mreimbold/kaufda-cli.git
cd kaufda-cli
make build
```

Build output: `./kaufda-cli`

## Usage

```bash
kaufda search <query> [flags]
```

Search for product offers on kaufda.de.

### Global Flags

- `-c, --city`   city filter (e.g., Berlin)
- `--json`       machine-readable JSON output
- `--plain`      stable line-based output (no tables)
- `-q, --quiet`  suppress non-error output
- `-v, --verbose` increase diagnostic verbosity (repeatable)
- `--no-color`   disable ANSI color

### Search Flags

- `-n, --limit int` maximum number of results (default 20)

## Examples

```bash
# Basic search
kaufda search Tomaten

# Search in a specific city
kaufda search Milch --city Berlin

# With limit and JSON output
kaufda search "Bio Milch" --limit 10 --json

# Plain text output
kaufda search "Apfel" --plain --limit 5
```

## Prerequisites

- Go 1.25+ (if building from source)

## License

MIT
