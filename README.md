# tbrpile

`tbrpile` is a Go CLI tool designed to check a StoryGraph "to-read" CSV export against a local public library's OverDrive/Libby catalog for availability, copy counts, waitlists, and direct Libby links.

## Features

- **StoryGraph CSV Parser:** Automatically reads and filters books by read status (default: `to-read`).
- **OverDrive Catalog Integration:** Resolves library subdomains and queries availability using [go-overdrive](https://github.com/cloudkucooland/go-overdrive).
- **Polite Bounded Concurrency:** Uses a worker pool with `sync.WaitGroup` (default: 5 concurrent workers) to avoid hammering the OverDrive API.
- **Smart Local Caching:** Persists lookup results in `$XDG_CACHE_HOME/TBRPile/cache.json` (falling back to `~/.cache/TBRPile/cache.json`) for instant subsequent runs.
- **Clean Output:** Formatted console output via `text/tabwriter` or exportable Markdown reports with direct Libby links.

## Installation

Ensure you have Go installed, then build the binary:

```bash
go build -o tbrpile .
```

## Usage

```bash
# Check to-read books against Frisco Public Library (default)
./tbrpile --csv path/to/storygraph-export.csv

# Export results to a Markdown file
./tbrpile --csv path/to/storygraph-export.csv --format markdown --out tbr-report.md

# Search for audiobooks instead of ebooks
./tbrpile --csv path/to/storygraph-export.csv --media-type audiobook

# View all available CLI options
./tbrpile --help
```

## Available Flags

| Flag | Shorthand | Default | Description |
|---|---|---|---|
| `--csv` | `-c` | *(required)* | Path to StoryGraph export CSV |
| `--library` | `-l` | `frisco` | OverDrive library key/subdomain |
| `--status` | | `to-read` | StoryGraph read status filter |
| `--media-type` | `-m` | `ebook` | Media type filter (`ebook`, `audiobook`, `magazine`, `all`) |
| `--format` | `-f` | `table` | Output format (`table` or `markdown`) |
| `--out` | `-o` | `""` | Output file path (optional, defaults to stdout) |
| `--cache` | | `""` | Path to local cache file |
| `--concurrency` | `-n` | `5` | Max concurrent worker goroutines |
| `--force` | | `false` | Force refresh cache |

## License

This project is open-source software licensed under the [BSD-2-Clause License](LICENSE).

## Acknowledgment

Coding assistance for this project was provided by Gemini.
