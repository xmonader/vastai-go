package main

import (
	"fmt"
	"log"
	"os"

	"github.com/ahmedthabet/vast-go/pkg/vastai"
)

func main() {
	apiKey := os.Getenv("VAST_API_KEY")
	// If API key is not set, some endpoints might fail, but search usually works.
	if apiKey == "" {
		fmt.Println("Warning: VAST_API_KEY environment variable not set. Some operations may fail.")
	}

	client := vastai.NewClient(apiKey)

	// Search for RTX 3090 instances
	fmt.Println("Searching for RTX 3090 instances...")
	query := map[string]interface{}{
		"verified": map[string]interface{}{"eq": true},
		"rentable": map[string]interface{}{"eq": true},
		"rented":   map[string]interface{}{"eq": false},
		"gpu_name": map[string]interface{}{"eq": "RTX 3090"},
		"order":    [][]string{{"score", "desc"}},
		"type":     "on-demand",
		"limit":    5,
	}

	offers, err := client.SearchOffers(query)
	if err != nil {
		log.Fatalf("Error searching offers: %v", err)
	}

	fmt.Printf("Found %d offers:\n", len(offers))
	for _, offer := range offers {
		fmt.Printf("- ID: %d | GPU: %s | Price: $%.2f/hr | Score: %.1f\n", 
			offer.ID, offer.GPUName, offer.DPHTotal, offer.Score)
	}

	// Example: Launching an instance (commented out)
	/*
	if len(offers) > 0 {
		offerID := offers[0].ID
		fmt.Printf("\nLaunching instance for offer %d...\n", offerID)
		opts := vastai.LaunchInstanceOptions{
			Image: "pytorch/pytorch",
			Disk:  20.0,
			Env: map[string]string{
				"-p 8080:8080": "1",
				"TZ":           "UTC",
			},
		}
		resp, err := client.LaunchInstance(offerID, opts)
		if err != nil {
			log.Fatalf("Error launching instance: %v", err)
		}
		fmt.Printf("Instance launched successfully! Contract ID: %d\n", resp.NewContract)
	}
	*/
}
