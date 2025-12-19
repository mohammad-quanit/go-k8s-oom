package processor

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
)

func Streaming() {
	fmt.Println("Starting streaming CSV processor...")

	file, err := os.Open("large_data.csv")
	if err != nil {
		log.Fatal("Failed to open CSV:", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	
	rowCount := 0
	for {
		record, err := reader.Read()
		if err != nil {
			break
		}
		
		processRow(record, rowCount)
		rowCount++
		
		if rowCount%50000 == 0 {
			fmt.Printf("Processed %d rows\n", rowCount)
		}
	}

	fmt.Printf("Total rows processed: %d\n", rowCount)
}

func processRow(record []string, rowNum int) {
	_ = len(record)
}
