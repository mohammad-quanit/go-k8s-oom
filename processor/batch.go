package processor

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"runtime"
)

func Batch() {
	fmt.Println("Starting batch CSV processor...")

	file, err := os.Open("large_data.csv")
	if err != nil {
		log.Fatal("Failed to open CSV:", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	
	const batchSize = 1000
	batch := make([][]string, 0, batchSize)
	totalRows := 0
	
	for {
		record, err := reader.Read()
		if err != nil {
			if len(batch) > 0 {
				processBatch(batch)
			}
			break
		}
		
		batch = append(batch, record)
		
		if len(batch) >= batchSize {
			processBatch(batch)
			batch = batch[:0]
			runtime.GC()
			totalRows += batchSize
			fmt.Printf("Processed %d rows\n", totalRows)
		}
	}

	fmt.Printf("Total rows processed: %d\n", totalRows)
}

func processBatch(batch [][]string) {
	for _, record := range batch {
		_ = len(record)
	}
}
