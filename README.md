# Vast.ai Go Client

A Go library for the [Vast.ai](https://vast.ai/) API.

## Installation

```bash
go get github.com/ahmedthabet/vast-go
```

## Usage

### Client Initialization

```go
package main

import (
	"fmt"
	"os"

	"github.com/ahmedthabet/vast-go/pkg/vastai"
)

func main() {
	apiKey := os.Getenv("VAST_API_KEY")
	client := vastai.NewClient(apiKey)
    
    // ...
}
```

### Search Offers

To search for instances, use `client.SearchOffers`. You can specify `"type": "on-demand"` (default) or `"type": "bid"` (for interruptible instances).

```go
// Search for On-Demand (Non-Interruptible)
query := map[string]interface{}{
    "verified": map[string]interface{}{"eq": true},
    "rentable": map[string]interface{}{"eq": true},
    "type":     vastai.TypeOnDemand, // "on-demand"
    "gpu_name": map[string]interface{}{"eq": "RTX 3090"},
}

offers, err := client.SearchOffers(query)
if err != nil {
    panic(err)
}

for _, offer := range offers {
    fmt.Printf("ID: %d, GPU: %s, Price: $%.2f/hr\n", offer.ID, offer.GPUName, offer.DPHTotal)
}

// Search for Interruptible (Bid)
queryBid := map[string]interface{}{
    "verified": map[string]interface{}{"eq": true},
    "rentable": map[string]interface{}{"eq": true},
    "type":     vastai.TypeInterruptible, // "bid"
    "gpu_name": map[string]interface{}{"eq": "RTX 3090"},
}

offersBid, err := client.SearchOffers(queryBid)
if err != nil {
    panic(err)
}

for _, offer := range offersBid {
    fmt.Printf("ID: %d, GPU: %s, Min Bid: $%.2f/hr\n", offer.ID, offer.GPUName, offer.MinBid)
}
```

### Manage Instances

```go
// List instances
instances, err := client.ListInstances()
if err != nil {
    panic(err)
}

// Launch an instance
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
    panic(err)
}
fmt.Printf("Launched instance %d\n", resp.NewContract)

// Stop an instance
err = client.StopInstance(instanceID)

// Start an instance
err = client.StartInstance(instanceID)

// Destroy an instance
err = client.DestroyInstance(instanceID)
```

## License

MIT
