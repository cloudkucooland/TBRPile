package main

import (
	"fmt"
	"io"
	"text/tabwriter"
)

// PrintTableReport outputs results using text/tabwriter.
func PrintTableReport(w io.Writer, results []CheckResult) {
	tw := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
	fmt.Fprintln(tw, "STATUS\tTITLE\tAUTHOR\tAVAILABILITY\tWAITLIST\tTYPE")
	fmt.Fprintln(tw, "------\t-----\t------\t------------\t--------\t----")

	availableCount := 0
	foundCount := 0

	for _, r := range results {
		if r.Found {
			foundCount++
			statusStr := "❌ Waitlist"
			if r.Available {
				statusStr = "✅ Available"
				availableCount++
			}
			availText := fmt.Sprintf("%d/%d copies", r.CopiesAvailable, r.CopiesOwned)
			waitlistText := fmt.Sprintf("%d holds", r.Waitlist)
			if r.Available {
				waitlistText = "-"
			}
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n", statusStr, truncate(r.Book.Title, 40), truncate(r.Book.Authors, 25), availText, waitlistText, r.MediaType)
		} else {
			fmt.Fprintf(tw, "❓ Not Found\t%s\t%s\t-\t-\t-\n", truncate(r.Book.Title, 40), truncate(r.Book.Authors, 25))
		}
	}
	tw.Flush()

	fmt.Fprintf(w, "\nSummary: Checked %d books. Found %d in catalog, %d available now.\n", len(results), foundCount, availableCount)
}

// WriteMarkdownReport writes results in Markdown format to the specified file or writer.
func WriteMarkdownReport(w io.Writer, libraryName string, results []CheckResult) {
	fmt.Fprintf(w, "# TBR Pile Library Report (%s)\n\n", libraryName)
	fmt.Fprintf(w, "| Status | Title | Author | Availability | Waitlist | Type | Libby Link |\n")
	fmt.Fprintf(w, "|---|---|---|---|---|---|---|\n")

	availableCount := 0
	foundCount := 0

	for _, r := range results {
		if r.Found {
			foundCount++
			statusStr := "⏳ Waitlist"
			if r.Available {
				statusStr = "🟢 Available"
				availableCount++
			}
			availText := fmt.Sprintf("%d / %d", r.CopiesAvailable, r.CopiesOwned)
			waitlistText := fmt.Sprintf("%d", r.Waitlist)
			if r.Available {
				waitlistText = "-"
			}
			linkText := "-"
			if r.URL != "" {
				linkText = fmt.Sprintf("[Link](%s)", r.URL)
			}
			fmt.Fprintf(w, "| %s | %s | %s | %s | %s | %s | %s |\n", statusStr, escapeMarkdown(r.Book.Title), escapeMarkdown(r.Book.Authors), availText, waitlistText, r.MediaType, linkText)
		} else {
			fmt.Fprintf(w, "| ❓ Not Found | %s | %s | - | - | - | - |\n", escapeMarkdown(r.Book.Title), escapeMarkdown(r.Book.Authors))
		}
	}

	fmt.Fprintf(w, "\n**Summary:** Checked %d books. Found %d in catalog, %d available now.\n", len(results), foundCount, availableCount)
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func escapeMarkdown(s string) string {
	// Simple escape for pipe characters in markdown tables
	res := ""
	for _, c := range s {
		if c == '|' {
			res += "\\|"
		} else {
			res += string(c)
		}
	}
	return res
}
