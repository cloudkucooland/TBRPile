package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/cloudkucooland/go-overdrive"
	"github.com/urfave/cli/v3"
)

func main() {
	cmd := &cli.Command{
		Name:  "tbrpile",
		Usage: "Check a StoryGraph to-read CSV against a local library's OverDrive/Libby catalog",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "csv",
				Aliases:  []string{"c"},
				Usage:    "path to StoryGraph export CSV",
				Required: true,
			},
			&cli.StringFlag{
				Name:    "library",
				Aliases: []string{"l"},
				Value:   "frisco",
				Usage:   "OverDrive library key/subdomain (e.g., frisco)",
			},
			&cli.StringFlag{
				Name:    "status",
				Value:   "to-read",
				Usage:   "StoryGraph read status filter (e.g., to-read)",
			},
			&cli.StringFlag{
				Name:    "media-type",
				Aliases: []string{"m"},
				Value:   "ebook",
				Usage:   "OverDrive media type filter (ebook, audiobook, magazine, all)",
			},
			&cli.StringFlag{
				Name:    "format",
				Aliases: []string{"f"},
				Value:   "table",
				Usage:   "output format: table (tabwriter) or markdown",
			},
			&cli.StringFlag{
				Name:    "out",
				Aliases: []string{"o"},
				Value:   "",
				Usage:   "output file path (optional, defaults to stdout)",
			},
			&cli.StringFlag{
				Name:    "cache",
				Value:   "",
				Usage:   "path to local lookup cache file (defaults to $XDG_CACHE_HOME/TBRPile/cache.json)",
			},
			&cli.IntFlag{
				Name:    "concurrency",
				Aliases: []string{"n"},
				Value:   5,
				Usage:   "max concurrent OverDrive API worker goroutines",
			},
			&cli.BoolFlag{
				Name:    "force",
				Usage:   "force refresh cache",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			csvPath := cmd.String("csv")
			libraryKey := cmd.String("library")
			statusFilter := cmd.String("status")
			mediaType := cmd.String("media-type")
			format := cmd.String("format")
			outPath := cmd.String("out")
			cachePathFlag := cmd.String("cache")
			concurrency := int(cmd.Int("concurrency"))
			forceRefresh := cmd.Bool("force")

			if mediaType == "all" {
				mediaType = ""
			}

			fmt.Fprintf(os.Stderr, "Loading books from %s (status: %s)...\n", csvPath, statusFilter)
			books, err := LoadBooks(csvPath, statusFilter)
			if err != nil {
				return fmt.Errorf("failed to load books: %w", err)
			}
			fmt.Fprintf(os.Stderr, "Found %d books matching status '%s'.\n", len(books), statusFilter)

			if len(books) == 0 {
				fmt.Println("No books found to check.")
				return nil
			}

			// Load cache
			cache, err := LoadCache(cachePathFlag)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: failed to load cache: %v\n", err)
			}

			// Initialize OverDrive client and resolve library
			odClient := overdrive.New()
			fmt.Fprintf(os.Stderr, "Resolving library '%s'...\n", libraryKey)
			lib, err := odClient.ResolveLibrary(ctx, libraryKey)
			if err != nil {
				return fmt.Errorf("failed to resolve library '%s': %w", libraryKey, err)
			}
			fmt.Fprintf(os.Stderr, "Library resolved: %s (ID: %s)\n", lib.Name, lib.ID)

			fmt.Fprintf(os.Stderr, "Checking availability for %d books with concurrency = %d...\n", len(books), concurrency)
			results, err := CheckLibraries(ctx, odClient, lib.ID, books, cache, mediaType, concurrency, forceRefresh)
			if err != nil {
				return fmt.Errorf("error checking libraries: %w", err)
			}

			// Save cache
			if err := cache.Save(); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: failed to save cache: %v\n", err)
			}

			// Output report
			var outWriter io.Writer = os.Stdout
			if outPath != "" {
				f, err := os.Create(outPath)
				if err != nil {
					return fmt.Errorf("failed to create output file: %w", err)
				}
				defer f.Close()
				outWriter = f
			}

			if format == "markdown" {
				WriteMarkdownReport(outWriter, lib.Name, results)
			} else {
				if outPath != "" {
					// Also print to file
					PrintTableReport(outWriter, results)
				} else {
					PrintTableReport(os.Stdout, results)
				}
			}

			if outPath != "" {
				fmt.Fprintf(os.Stderr, "Report written to %s\n", outPath)
			}

			return nil
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatalf("Error: %v", err)
	}
}
