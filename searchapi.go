package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
)

type GoogleSearchResponse struct {
	Items []struct {
		Title   string `json:"title"`
		Link    string `json:"link"`
		Snippet string `json:"snippet"`
	} `json:"items"`
}

func SearchAPI(query string, daysAgo int) (GoogleSearchResponse, error) {
	// Get credentials from environment variables
	apiKey := os.Getenv("API_KEY")
	searchEngineID := os.Getenv("SEARCH_ENGINE_ID")

	if apiKey == "" || searchEngineID == "" {
		return GoogleSearchResponse{}, fmt.Errorf("missing required environment variables: API_KEY and SEARCH_ENGINE_ID must be set")
	}

	// Build the request URL
	baseURL := "https://www.googleapis.com/customsearch/v1"
	u, err := url.Parse(baseURL)
	if err != nil {
		return GoogleSearchResponse{}, fmt.Errorf("error parsing URL: %w", err)
	}

	params := url.Values{}
	params.Add("q", query)
	params.Add("dateRestrict", "d"+strconv.Itoa(daysAgo))
	params.Add("key", apiKey)
	params.Add("cx", searchEngineID)

	u.RawQuery = params.Encode()

	// Make the HTTP request
	resp, err := http.Get(u.String())
	if err != nil {
		return GoogleSearchResponse{}, fmt.Errorf("error making HTTP request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return GoogleSearchResponse{}, fmt.Errorf("error response from Google: %s", string(bodyBytes))
	}

	// Parse JSON
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return GoogleSearchResponse{}, fmt.Errorf("error reading response body: %w", err)
	}

	var searchResp GoogleSearchResponse
	if err := json.Unmarshal(bodyBytes, &searchResp); err != nil {
		return GoogleSearchResponse{}, fmt.Errorf("error unmarshalling response: %w", err)
	}
	return searchResp, nil
}
