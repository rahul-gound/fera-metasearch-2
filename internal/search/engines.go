package search

import (
	"fmt"
	"net/url"
	"strings"
)

// RawResult represents an unprocessed result from a search engine.
type RawResult struct {
	Title       string `json:"title"`
	URL         string `json:"url"`
	Description string `json:"description"`
	Engine      string `json:"engine"`
}

// FetchEngineResults returns local-only placeholder results for a given engine.
// Replace this with real engine connectors as needed while keeping the local-only architecture.
func FetchEngineResults(query, engine string, page int, language string) []RawResult {
	safeQuery := url.QueryEscape(query)
	results := make([]RawResult, 0, 3)

	engineLabel := titleCase(engine)
	for i := 1; i <= 3; i++ {
		title := fmt.Sprintf("%s result %d for %s", engineLabel, i, query)
		resultURL := fmt.Sprintf("https://%s.example.local/search?q=%s&page=%d&lang=%s&item=%d", engine, safeQuery, page, language, i)
		description := fmt.Sprintf("Local-only placeholder result %d from %s for '%s'.", i, engine, query)

		results = append(results, RawResult{
			Title:       title,
			URL:         resultURL,
			Description: description,
			Engine:      engine,
		})
	}

	return results
}

func titleCase(value string) string {
	if value == "" {
		return value
	}
	return strings.ToUpper(value[:1]) + value[1:]
}
