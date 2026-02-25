package main

import (
	"fmt"
	"log"
	"os"

	"github.com/ahmedthabet/vast-go/pkg/vastai"
)

func main() {
	apiKey := os.Getenv("VAST_API_KEY")
	client := vastai.NewClient(apiKey)

	// 1. Search for Non-Interruptible (On-Demand)
	fmt.Println("--- Searching for On-Demand (Non-Interruptible) ---")
	queryOnDemand := map[string]interface{}{
		"verified": map[string]interface{}{"eq": true},
		"rentable": map[string]interface{}{"eq": true},
		"type":     vastai.TypeOnDemand,
		"limit":    3,
	}

	offersOnDemand, err := client.SearchOffers(queryOnDemand)
	if err != nil {
		log.Fatalf("Error searching on-demand: %v", err)
	}
	printOffers(offersOnDemand, "On-Demand")

	// 2. Search for Interruptible (Bid)
	fmt.Println("\n--- Searching for Interruptible (Bid) ---")
	queryInterruptible := map[string]interface{}{
		"verified": map[string]interface{}{"eq": true},
		"rentable": map[string]interface{}{"eq": true},
		"type":     vastai.TypeInterruptible, // Use "bid" for interruptible
		"limit":    3,
	}

	offersInterruptible, err := client.SearchOffers(queryInterruptible)
	if err != nil {
		log.Fatalf("Error searching interruptible: %v", err)
	}
	printOffers(offersInterruptible, "Interruptible")
}

func printOffers(offers []vastai.Offer, searchType string) {
	if len(offers) == 0 {
		fmt.Printf("No %s offers found.\n", searchType)
		return
	}
	for _, offer := range offers {
		price := offer.DPHTotal
		priceLabel := "Price"
		if searchType == "Interruptible" {
			price = offer.MinBid
			priceLabel = "Min Bid"
		}
		
		fmt.Printf("ID: %d | GPU: %s | %s: $%.3f/hr | Score: %.1f\n",
			offer.ID, offer.GPUName, priceLabel, price, offer.Score)
	}
}
