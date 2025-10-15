package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/joho/godotenv"
)

// loadEnv loads environment variables from .env file
func loadEnv() error {
	return godotenv.Load()
}

func main() {
	// Load environment variables from .env file
	if err := loadEnv(); err != nil {
		log.Printf("Warning: Error loading .env file: %v", err)
	}

	// Set your search query here
	query := "go programming news"
	daysAgo := 7

	searchResp, err := SearchAPI(query, daysAgo)
	if err != nil {
		log.Fatal(err)
		return
	}

	cleanedResults, err := StoreResults(query, searchResp)
	if err != nil {
		log.Fatal(err)
		return
	}

	jsonBytes, err := json.Marshal(cleanedResults)
	if err != nil {
		log.Fatal(err)
		return
	}

	aiSummary, err := LlmInteract(query, string(jsonBytes))
	if err != nil {
		log.Fatal(err)
		return
	}
	fmt.Printf("Your AI summary for %s:\n%s\n", query, aiSummary)

	StoreLlmSummary(query, aiSummary)
}
