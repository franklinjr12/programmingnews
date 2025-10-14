package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func storeResults(query string, searchResp GoogleSearchResponse) error {
	// also save the results to results/results.json
	if _, err := os.Stat("results"); os.IsNotExist(err) {
		if err := os.Mkdir("results", 0755); err != nil {
			return fmt.Errorf("error creating results directory: %w", err)
		}
	}

	queryFolderName := strings.ToLower(strings.ReplaceAll(query, " ", "_"))
	if _, err := os.Stat("results/" + queryFolderName); os.IsNotExist(err) {
		if err := os.Mkdir("results/"+queryFolderName, 0755); err != nil {
			return fmt.Errorf("error creating query folder: %w", err)
		}
	}
	if _, err := os.Stat("results/" + queryFolderName + "/cleaned"); os.IsNotExist(err) {
		if err := os.Mkdir("results/"+queryFolderName+"/cleaned", 0755); err != nil {
			return fmt.Errorf("error creating cleaned folder: %w", err)
		}
	}
	if _, err := os.Stat("results/" + queryFolderName + "/raw"); os.IsNotExist(err) {
		if err := os.Mkdir("results/"+queryFolderName+"/raw", 0755); err != nil {
			return fmt.Errorf("error creating raw folder: %w", err)
		}
	}

	file, err := os.Create("results/" + queryFolderName + "/results_raw.json")
	if err != nil {
		return fmt.Errorf("error creating results file: %w", err)
	}
	defer file.Close()
	json.NewEncoder(file).Encode(searchResp)

	cleanedResults := make(map[string]string)

	for _, item := range searchResp.Items {
		resp, err := http.Get(item.Link)
		if err != nil {
			return fmt.Errorf("error making HTTP request: %w", err)
		}
		defer resp.Body.Close()
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("error reading response body: %w", err)
		}
		fileName := strings.ToLower(strings.ReplaceAll(item.Title, " ", "_")) + ".html"
		rawPath := "results/" + queryFolderName + "/raw/" + fileName
		cleanedPath := "results/" + queryFolderName + "/cleaned/" + fileName

		os.WriteFile(rawPath, bodyBytes, 0644)
		cleaned, err := CleanHTMLForLLM(string(bodyBytes))
		if err != nil {
			return fmt.Errorf("error cleaning HTML: %w", err)
		}
		os.WriteFile(cleanedPath, []byte(cleaned), 0644)
		cleanedResults[fileName] = cleaned
	}

	cleanedResultsPath := "results/" + queryFolderName + "/results_cleaned.json"
	cleanedFile, err := os.Create(cleanedResultsPath)
	if err != nil {
		return fmt.Errorf("error creating cleaned results file: %w", err)
	}
	defer cleanedFile.Close()

	encoder := json.NewEncoder(cleanedFile)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(cleanedResults); err != nil {
		return fmt.Errorf("error encoding cleaned results: %w", err)
	}
	return nil
}
