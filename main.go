package main

import (
	"fmt"
	"log"

	"lazy-reader-v2/ingest"
	"lazy-reader-v2/internal/config"
)

func main() {
	if _, err := config.Load(); err != nil {
		log.Fatalf("startup configuration error: %v", err)
	}

	body, err := ingest.GetPapers(ingest.QuerySettings{})
	if err != nil {
		log.Printf("failed to fetch papers: %v", err)
		return
	}

	fmt.Println(body)
}
