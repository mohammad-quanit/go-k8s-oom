package main

import (
	"fmt"
	"log"
	"oom-test/processor"
	"os"
)

func main() {
	fmt.Println("Starting CSV processor...")

	// Generate CSV if it doesn't exist
	if _, err := os.Stat("large_data.csv"); os.IsNotExist(err) {
		fmt.Println("Generating large CSV file...")
		if err := generateCSV(); err != nil {
			log.Fatal("Failed to generate CSV:", err)
		}
		fmt.Println("CSV file generated successfully")
	}

	// Use streaming processor by default (memory efficient)
	// processor.Streaming()

	// Uncomment to test other processors:
	// processor.Batch()  // Batch processing with GC
	processor.OOM() // Original OOM version
}
