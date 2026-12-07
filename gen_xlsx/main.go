package main

import (
	"fmt"
	"os"
	"time"

	"github.com/xuri/excelize/v2"
)

func main() {
	start := time.Now()
	f := excelize.NewFile()
	defer f.Close()

	sw, err := f.NewStreamWriter("Sheet1")
	if err != nil {
		panic(err)
	}

	if err := sw.SetRow("A1", []any{"name", "email", "department", "salary", "status", "phone", "city", "country", "notes"}); err != nil {
		panic(err)
	}

	depts := []string{"Engineering", "Product", "Design", "Marketing", "Sales", "Operations", "Finance", "Support"}
	statuses := []string{"active", "pending", "inactive"}
	cities := []string{"Jakarta", "Singapore", "Tokyo", "Berlin", "San Francisco", "London", "Sydney", "Toronto"}
	countries := []string{"Indonesia", "Singapore", "Japan", "Germany", "United States", "United Kingdom", "Australia", "Canada"}

	for i := 1; i <= 1_000_000; i++ {
		cell, _ := excelize.CoordinatesToCellName(1, i+1)
		row := []any{
			fmt.Sprintf("Employee %d", i),
			fmt.Sprintf("user%d@example.com", i),
			depts[i%len(depts)],
			50000 + (i%100)*1000,
			statuses[i%len(statuses)],
			fmt.Sprintf("+62-812-%04d-%04d", (i/10000)%10000, i%10000),
			cities[i%len(cities)],
			countries[i%len(countries)],
			fmt.Sprintf("Benchmark record payload number %d with extra descriptive text for realistic 61MB Excel MySQL import", i),
		}
		if err := sw.SetRow(cell, row); err != nil {
			panic(err)
		}
	}

	if err := sw.Flush(); err != nil {
		panic(err)
	}

	out := "../data_1m.xlsx"
	if err := f.SaveAs(out); err != nil {
		panic(err)
	}

	info, _ := os.Stat(out)
	fmt.Printf("Generated %s (%.2f MB) in %v\n", out, float64(info.Size())/(1024*1024), time.Since(start))
}
