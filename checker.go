package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/cloudkucooland/go-overdrive"
)

type CheckResult struct {
	Book            Book
	Cached          bool
	Found           bool
	Available       bool
	CopiesOwned     int
	CopiesAvailable int
	Waitlist        int
	MediaID         string
	MediaType       string
	URL             string
	Error           string
}

// CheckLibraries processes books concurrently using a worker pool and sync.WaitGroup.
func CheckLibraries(ctx context.Context, client *overdrive.Client, libID string, books []Book, cache *Cache, mediaType string, concurrency int, forceRefresh bool) ([]CheckResult, error) {
	if concurrency <= 0 {
		concurrency = 5
	}

	booksChan := make(chan Book, len(books))
	for _, b := range books {
		booksChan <- b
	}
	close(booksChan)

	var mu sync.Mutex
	results := make([]CheckResult, 0, len(books))

	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for book := range booksChan {
				res := checkSingleBook(ctx, client, libID, book, cache, mediaType, forceRefresh)
				mu.Lock()
				results = append(results, res)
				mu.Unlock()
			}
		}()
	}

	wg.Wait()
	return results, nil
}

func checkSingleBook(ctx context.Context, client *overdrive.Client, libID string, book Book, cache *Cache, mediaType string, forceRefresh bool) CheckResult {
	key := CacheKey(book.Title, book.Authors)

	mu := &sync.Mutex{}
	mu.Lock()
	if !forceRefresh {
		if entry, ok := cache.Entries[key]; ok {
			mu.Unlock()
			return CheckResult{
				Book:            book,
				Cached:          true,
				Found:           true,
				Available:       entry.Available,
				CopiesOwned:     entry.CopiesOwned,
				CopiesAvailable: entry.CopiesAvailable,
				Waitlist:        entry.Waitlist,
				MediaID:         entry.MediaID,
				MediaType:       entry.MediaType,
				URL:             entry.URL,
			}
		}
	}
	mu.Unlock()

	// Try searching by ISBN first if available
	var searchRes *overdrive.SearchResponse
	var err error

	var searchOpts []overdrive.SearchOption
	if mediaType != "" && mediaType != "all" {
		searchOpts = append(searchOpts, overdrive.WithMediaType(mediaType))
	}

	if book.ISBN != "" {
		searchRes, err = client.SearchMedia(ctx, libID, book.ISBN, searchOpts...)
	}

	// Fallback to title + author if ISBN search failed or returned nothing
	if (err != nil || searchRes == nil || searchRes.TotalItems == 0) && book.Title != "" {
		query := fmt.Sprintf("%s %s", book.Title, book.Authors)
		searchRes, err = client.SearchMedia(ctx, libID, query, searchOpts...)
	}

	if err != nil || searchRes == nil || searchRes.TotalItems == 0 {
		return CheckResult{
			Book:  book,
			Found: false,
		}
	}

	// Pick first matching item
	item := searchRes.Items[0]

	// Build Libby web URL if possible (OverDrive / Libby book URL format: https://libbyapp.com/search/{libID}/search/query-{isbn/title}/page-1/{mediaID})
	url := fmt.Sprintf("https://libbyapp.com/library/%s/search/query-%s/page-1/%s", libID, urlQueryEscape(book.Title), item.ID)

	res := CheckResult{
		Book:            book,
		Cached:          false,
		Found:           true,
		Available:       item.IsAvailable,
		CopiesOwned:     item.OwnedCopies,
		CopiesAvailable: item.AvailableCopies,
		Waitlist:        item.HoldsCount,
		MediaID:         item.ID,
		MediaType:       item.Type.Name,
		URL:             url,
	}

	// Save to cache
	mu.Lock()
	cache.Entries[key] = CacheEntry{
		Title:           book.Title,
		Author:          book.Authors,
		ISBN:            book.ISBN,
		Available:       item.IsAvailable,
		CopiesOwned:     item.OwnedCopies,
		CopiesAvailable: item.AvailableCopies,
		Waitlist:        item.HoldsCount,
		MediaID:         item.ID,
		MediaType:       item.Type.Name,
		URL:             url,
		CheckedAt:       time.Now(),
	}
	mu.Unlock()

	return res
}

func urlQueryEscape(s string) string {
	return strings.ReplaceAll(strings.ToLower(s), " ", "-")
}
