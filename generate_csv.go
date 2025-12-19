package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
)

func generateCSV() error {
	file, err := os.Create("large_data.csv")
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Create header with 100 columns
	header := make([]string, 100)
	for i := 0; i < 100; i++ {
		header[i] = "col_" + strconv.Itoa(i)
	}
	writer.Write(header)

	// Write 300000 rows of data
	for row := 0; row < 300000; row++ {
		record := make([]string, 100)
		for col := 0; col < 100; col++ {
			// Generate larger data per cell (~200 chars each)
			record[col] = fmt.Sprintf("large_data_content_row_%d_col_%d_with_extra_padding_to_increase_file_size_significantly_making_it_consume_more_memory_when_loaded_into_application_memory_causing_oom_issues_in_kubernetes_pods", row, col)
		}
		writer.Write(record)

		if row%10000 == 0 {
			fmt.Printf("Generated %d rows...\n", row)
		}
	}

	return nil
}
