package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

func dateToString() string {
	return time.Now().Format(time.DateOnly)
}

func FolderForQuery(query string) string {
	queryFolderName := strings.ToLower(strings.ReplaceAll(query, " ", "-"))
	return fmt.Sprintf("results/%s-%s", dateToString(), queryFolderName)
}

func StoreLlmSummary(query, llmSummary string) error {
	summaryFilePath := FolderForQuery(query) + "/summary.txt"
	summaryFile, err := os.Create(summaryFilePath)
	if err != nil {
		return fmt.Errorf("error creating cleaned results file: %w", err)
	}
	defer summaryFile.Close()
	summaryFile.Write([]byte(llmSummary))
	return nil
}

func StoreResults(query string, searchResp GoogleSearchResponse) (map[string]string, error) {
	// also save the results to results/results.json
	if _, err := os.Stat("results"); os.IsNotExist(err) {
		if err := os.Mkdir("results", 0755); err != nil {
			return nil, fmt.Errorf("error creating results directory: %w", err)
		}
	}

	if _, err := os.Stat(FolderForQuery(query)); os.IsNotExist(err) {
		if err := os.Mkdir(FolderForQuery(query), 0755); err != nil {
			return nil, fmt.Errorf("error creating query folder: %w", err)
		}
	}
	if _, err := os.Stat(FolderForQuery(query) + "/cleaned"); os.IsNotExist(err) {
		if err := os.Mkdir(FolderForQuery(query)+"/cleaned", 0755); err != nil {
			return nil, fmt.Errorf("error creating cleaned folder: %w", err)
		}
	}
	if _, err := os.Stat(FolderForQuery(query) + "/raw"); os.IsNotExist(err) {
		if err := os.Mkdir(FolderForQuery(query)+"/raw", 0755); err != nil {
			return nil, fmt.Errorf("error creating raw folder: %w", err)
		}
	}

	file, err := os.Create(FolderForQuery(query) + "/results_raw.json")
	if err != nil {
		return nil, fmt.Errorf("error creating results file: %w", err)
	}
	defer file.Close()
	json.NewEncoder(file).Encode(searchResp)

	cleanedResults := make(map[string]string)

	for _, item := range searchResp.Items {
		resp, err := http.Get(item.Link)
		if err != nil {
			return nil, fmt.Errorf("error making HTTP request: %w", err)
		}
		defer resp.Body.Close()
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("error reading response body: %w", err)
		}
		fileName := strings.ToLower(strings.ReplaceAll(item.Title, " ", "_")) + ".html"
		rawPath := FolderForQuery(query) + "/raw/" + fileName
		cleanedPath := FolderForQuery(query) + "/cleaned/" + fileName

		os.WriteFile(rawPath, bodyBytes, 0644)
		cleaned, err := CleanHTMLForLLM(string(bodyBytes))
		if err != nil {
			return nil, fmt.Errorf("error cleaning HTML: %w", err)
		}
		os.WriteFile(cleanedPath, []byte(cleaned), 0644)
		cleanedResults[fileName] = cleaned
	}

	cleanedResultsPath := FolderForQuery(query) + "/results_cleaned.json"
	cleanedFile, err := os.Create(cleanedResultsPath)
	if err != nil {
		return nil, fmt.Errorf("error creating cleaned results file: %w", err)
	}
	defer cleanedFile.Close()

	encoder := json.NewEncoder(cleanedFile)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(cleanedResults); err != nil {
		return nil, fmt.Errorf("error encoding cleaned results: %w", err)
	}
	return cleanedResults, nil
}
