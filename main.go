package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/rahul-gound/fera-metasearch-2/internal/search"
)

const (
	serverAddress            = ":8080"
	defaultProcessServiceURL = "http://localhost:5001/process"
	processRequestTTL        = 5 * time.Second
	defaultPage              = 1
	defaultLanguage          = "en"
	defaultEngineLabel       = "local"
)

var processServiceURL = getProcessServiceURL()

// SearchRequest defines the JSON payload received from the frontend.
type SearchRequest struct {
	Query    string   `json:"query"`
	Engines  []string `json:"engines"`
	Page     int      `json:"page"`
	Language string   `json:"language"`
}

// ProcessRequest defines the payload sent from Go to the Python service.
type ProcessRequest struct {
	Query   string             `json:"query"`
	Results []search.RawResult `json:"results"`
}

// ProcessedResult represents the scored response returned by Python.
type ProcessedResult struct {
	Title       string  `json:"title"`
	URL         string  `json:"url"`
	Description string  `json:"description"`
	Engine      string  `json:"engine"`
	Score       float64 `json:"score"`
}

// ProcessResponse mirrors the Python /process output.
type ProcessResponse struct {
	Results     []ProcessedResult `json:"results"`
	Suggestions []string          `json:"suggestions"`
}

// SearchResponse is the final JSON returned to the frontend.
type SearchResponse struct {
	Results      []ProcessedResult `json:"results"`
	Suggestions  []string          `json:"suggestions"`
	SearchTime   float64           `json:"search_time"`
	TotalResults int               `json:"total_results"`
}

func main() {
	mux := http.NewServeMux()

	// Static UI served from ./ui.
	fileServer := http.FileServer(http.Dir("./ui"))
	mux.Handle("/", fileServer)

	mux.HandleFunc("/api/search", searchHandler)

	server := &http.Server{
		Addr:              serverAddress,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Go backend listening on http://localhost%s", serverAddress)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server error: %v", err)
	}
}

func searchHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request SearchRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(request.Query) == "" {
		http.Error(w, "query is required", http.StatusBadRequest)
		return
	}

	if request.Page <= 0 {
		request.Page = defaultPage
	}
	if strings.TrimSpace(request.Language) == "" {
		request.Language = defaultLanguage
	}
	if len(request.Engines) == 0 {
		request.Engines = []string{"google", "duckduckgo", "bing"}
	}

	start := time.Now()

	var (
		results []search.RawResult
		mu      sync.Mutex
		wg      sync.WaitGroup
	)

	for _, engine := range request.Engines {
		engine := strings.ToLower(strings.TrimSpace(engine))
		if engine == "" {
			continue
		}
		wg.Add(1)
		go func(engine string) {
			defer wg.Done()
			engineResults := search.FetchEngineResults(request.Query, engine, request.Page, request.Language)
			if len(engineResults) == 0 {
				engineResults = []search.RawResult{
					{
						Title:       "No results available",
						URL:         "https://local.example/search",
						Description: "Local-only placeholder while connectors are offline.",
						Engine:      defaultEngineLabel,
					},
				}
			}
			mu.Lock()
			results = append(results, engineResults...)
			mu.Unlock()
		}(engine)
	}

	wg.Wait()

	processedResults, suggestions := processWithPython(r.Context(), request.Query, results)

	response := SearchResponse{
		Results:      processedResults,
		Suggestions:  suggestions,
		SearchTime:   time.Since(start).Seconds(),
		TotalResults: len(processedResults),
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
		return
	}
}

func processWithPython(ctx context.Context, query string, results []search.RawResult) ([]ProcessedResult, []string) {
	if len(results) == 0 {
		return []ProcessedResult{}, []string{}
	}

	payload := ProcessRequest{
		Query:   query,
		Results: results,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fallbackResults(results), []string{}
	}

	reqCtx, cancel := context.WithTimeout(ctx, processRequestTTL)
	defer cancel()

	request, err := http.NewRequestWithContext(reqCtx, http.MethodPost, processServiceURL, bytes.NewReader(body))
	if err != nil {
		return fallbackResults(results), []string{}
	}
	request.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	response, err := client.Do(request)
	if err != nil {
		return fallbackResults(results), []string{}
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fallbackResults(results), []string{}
	}

	var processed ProcessResponse
	if err := json.NewDecoder(response.Body).Decode(&processed); err != nil {
		return fallbackResults(results), []string{}
	}

	return processed.Results, processed.Suggestions
}

func fallbackResults(results []search.RawResult) []ProcessedResult {
	processed := make([]ProcessedResult, 0, len(results))
	for _, result := range results {
		processed = append(processed, ProcessedResult{
			Title:       result.Title,
			URL:         result.URL,
			Description: result.Description,
			Engine:      result.Engine,
			Score:       0,
		})
	}
	return processed
}

func getProcessServiceURL() string {
	overrides := strings.TrimSpace(os.Getenv("PROCESS_SERVICE_URL"))
	if overrides == "" {
		return defaultProcessServiceURL
	}
	return overrides
}
