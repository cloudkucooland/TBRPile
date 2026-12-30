package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type CacheEntry struct {
	Title           string    `json:"title"`
	Author          string    `json:"author"`
	ISBN            string    `json:"isbn"`
	Available       bool      `json:"available"`
	CopiesOwned     int       `json:"copies_owned"`
	CopiesAvailable int       `json:"copies_available"`
	Waitlist        int       `json:"waitlist"`
	MediaID         string    `json:"media_id"`
	MediaType       string    `json:"media_type"`
	URL             string    `json:"url"`
	CheckedAt       time.Time `json:"checked_at"`
}

type Cache struct {
	FilePath string                `json:"-"`
	Entries  map[string]CacheEntry `json:"entries"`
}

// GetCachePath determines $XDG_CACHE_HOME/TBRPile/cache.json or fallback.
func GetCachePath(customPath string) string {
	if customPath != "" {
		return customPath
	}

	cacheDir := os.Getenv("XDG_CACHE_HOME")
	if cacheDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			cacheDir = "."
		} else {
			cacheDir = filepath.Join(home, ".cache")
		}
	}

	return filepath.Join(cacheDir, "TBRPile", "cache.json")
}

// LoadCache loads the JSON cache from disk.
func LoadCache(customPath string) (*Cache, error) {
	path := GetCachePath(customPath)
	c := &Cache{
		FilePath: path,
		Entries:  make(map[string]CacheEntry),
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return c, nil
		}
		return c, err
	}

	if err := json.Unmarshal(data, &c.Entries); err != nil {
		// If unmarshal fails, return empty cache rather than failing
		return c, nil
	}

	return c, nil
}

// Save persists the cache to disk.
func (c *Cache) Save() error {
	if c.FilePath == "" {
		return nil
	}

	dir := filepath.Dir(c.FilePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(c.Entries, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(c.FilePath, data, 0644)
}

// CacheKey generates a unique key for a book.
func CacheKey(title, author string) string {
	return title + "|" + author
}
