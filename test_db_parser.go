package main

import (
	"fmt"
	"log"
)

func main() {
	// Test database URL parsing
	testURL := "postgres://privycs:privycs_dev_pass@localhost:5432/privycs?sslmode=disable"
	config, err := extractDatabaseConfigFromURL(testURL)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("SUCCESS: Parsed DB config - User: %s, Host: %s, Port: %d, DB: %s\n", 
		config.Username, config.Host, config.Port, config.Name)
}
