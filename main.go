package main

import (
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
	query := "c++ programming news"
	daysAgo := 1

	searchResp, err := SearchAPI(query, daysAgo)
	if err != nil {
		log.Fatal(err)
		return
	}

	err = storeResults(query, searchResp)
	if err != nil {
		log.Fatal(err)
		return
	}
}
