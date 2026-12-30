package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"
)

type Book struct {
	Title       string
	Authors     string
	ISBN        string
	Format      string
	ReadStatus  string
	DateAdded   string
}

// LoadBooks reads a StoryGraph CSV export file and filters books by read status.
func LoadBooks(path string, statusFilter string) ([]Book, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open csv file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	
	// Read header
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read csv header: %w", err)
	}

	colMap := make(map[string]int)
	for i, col := range header {
		colMap[strings.TrimSpace(col)] = i
	}

	titleIdx, ok1 := colMap["Title"]
	authorIdx, ok2 := colMap["Authors"]
	statusIdx, ok3 := colMap["Read Status"]
	isbnIdx := colMap["ISBN/UID"]
	formatIdx := colMap["Format"]
	dateAddedIdx := colMap["Date Added"]

	if !ok1 || !ok2 || !ok3 {
		return nil, fmt.Errorf("missing required columns in CSV (Title, Authors, Read Status)")
	}

	var books []Book
	statusFilterLower := strings.ToLower(strings.TrimSpace(statusFilter))

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			// Skip malformed lines or return error? Let's skip with warning or continue
			continue
		}

		if len(record) <= titleIdx || len(record) <= authorIdx || len(record) <= statusIdx {
			continue
		}

		status := strings.TrimSpace(record[statusIdx])
		if statusFilter != "" && strings.ToLower(status) != statusFilterLower {
			continue
		}

		isbn := ""
		if isbnIdx >= 0 && len(record) > isbnIdx {
			isbn = strings.TrimSpace(record[isbnIdx])
			// Clean up ISBN quotes or trailing .0 if any
			isbn = strings.Trim(isbn, `"'\t `)
		}

		format := ""
		if formatIdx >= 0 && len(record) > formatIdx {
			format = strings.TrimSpace(record[formatIdx])
		}

		dateAdded := ""
		if dateAddedIdx >= 0 && len(record) > dateAddedIdx {
			dateAdded = strings.TrimSpace(record[dateAddedIdx])
		}

		book := Book{
			Title:      strings.TrimSpace(record[titleIdx]),
			Authors:    strings.TrimSpace(record[authorIdx]),
			ISBN:       isbn,
			Format:     format,
			ReadStatus: status,
			DateAdded:  dateAdded,
		}

		if book.Title != "" {
			books = append(books, book)
		}
	}

	return books, nil
}
