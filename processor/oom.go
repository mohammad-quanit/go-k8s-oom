package processor

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"time"
)

func OOM() {
	fmt.Println("Starting OOM test processor...")

	file, err := os.Open("large_data.csv")
	if err != nil {
		log.Fatal("Failed to open CSV:", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	
	var allData [][]string
	
	for {
		record, err := reader.Read()
		if err != nil {
			break
		}
		
		allData = append(allData, record)
		
		if len(allData)%100 == 0 {
			fmt.Printf("Loaded %d rows, memory usage growing...\n", len(allData))
		}
	}

	fmt.Printf("Total records loaded: %d\n", len(allData))
	fmt.Println("Keeping data in memory for 5 minutes to trigger OOM...")
	
	time.Sleep(5 * time.Minute)
	
	fmt.Printf("Process completed with %d records\n", len(allData))
}
