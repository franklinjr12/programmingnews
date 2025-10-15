package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type SearchItem struct {
	Title   string `json:"title"`
	Link    string `json:"link"`
	Snippet string `json:"snippet"`
}

type GoogleSearchResponse struct {
	Items []SearchItem `json:"items"`
}

func searchGoogleApi(query string, daysAgo int, sites string) (GoogleSearchResponse, error) {
	// Get credentials from environment variables
	apiKey := os.Getenv("API_KEY")
	searchEngineID := os.Getenv("SEARCH_ENGINE_ID")
	numSearchResults := 10

	if apiKey == "" || searchEngineID == "" {
		return GoogleSearchResponse{}, fmt.Errorf("missing required environment variables: API_KEY and SEARCH_ENGINE_ID must be set")
	}

	// Build the request URL
	baseURL := "https://www.googleapis.com/customsearch/v1"
	u, err := url.Parse(baseURL)
	if err != nil {
		return GoogleSearchResponse{}, fmt.Errorf("error parsing URL: %w", err)
	}

	daysAgoDur, _ := time.ParseDuration(fmt.Sprintf("-%dh", 24*daysAgo))
	t := time.Now().Add(daysAgoDur)
	dateStr := t.Format(time.DateOnly)
	enhancedQuery := fmt.Sprintf("%s after:%s", query, dateStr)
	if sites != "" {
		enhancedQuery += " " + sites
	}
	criticalTerm := strings.Split(query, " ")[0]

	params := url.Values{}
	params.Add("q", enhancedQuery)
	params.Add("dateRestrict", "d"+strconv.Itoa(daysAgo))
	params.Add("key", apiKey)
	params.Add("cx", searchEngineID)
	params.Add("num", strconv.Itoa(numSearchResults))
	params.Add("sort", "date")
	params.Add("exactTerms", criticalTerm)
	params.Add("excludeTerms", "weather")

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

func searchWithSites(query string, daysAgo int) (GoogleSearchResponse, error) {
	customSites := "(site:infoq.com OR site:dev.to OR site:github.blog OR site:googleblog.com OR site:stackoverflow.com OR site:reddit.com)"
	return searchGoogleApi(query, daysAgo, customSites)
}

func SearchAPI(query string, daysAgo int) (GoogleSearchResponse, error) {
	broadSearch, err := searchGoogleApi(query, daysAgo, "")
	if err != nil {
		return GoogleSearchResponse{}, err
	}
	sitesSearch, err := searchWithSites(query, daysAgo)
	if err != nil {
		return GoogleSearchResponse{}, err
	}
	var fullSearch GoogleSearchResponse
	fullSearch.Items = append(broadSearch.Items, sitesSearch.Items...)
	return fullSearch, nil
}
