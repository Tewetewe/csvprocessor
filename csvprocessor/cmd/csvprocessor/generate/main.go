package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"time"
)

// Sample data for generating realistic CSV files
var (
	firstNames = []string{"John", "Jane", "Bob", "Alice", "Charlie", "Diana", "Eve", "Frank", "Grace", "Henry", "Ivy", "Jack", "Kate", "Leo", "Mia", "Noah", "Olivia", "Peter", "Quinn", "Ruby"}
	lastNames  = []string{"Smith", "Johnson", "Williams", "Brown", "Jones", "Garcia", "Miller", "Davis", "Rodriguez", "Martinez", "Hernandez", "Lopez", "Gonzalez", "Wilson", "Anderson", "Thomas", "Taylor", "Moore", "Jackson", "Martin"}
	cities     = []string{"New York", "Los Angeles", "Chicago", "Houston", "Phoenix", "Philadelphia", "San Antonio", "San Diego", "Dallas", "San Jose", "Austin", "Jacksonville", "Fort Worth", "Columbus", "Charlotte", "Seattle", "Denver", "Boston", "Detroit", "Portland"}
	products   = []string{"Laptop", "Phone", "Tablet", "Monitor", "Keyboard", "Mouse", "Headphones", "Camera", "Printer", "Scanner", "Router", "Speaker", "Webcam", "Microphone", "Charger", "Cable", "Adapter", "Case", "Stand", "Dock"}
	statuses   = []string{"Pending", "Processing", "Completed", "Shipped", "Delivered", "Cancelled", "Returned", "Refunded"}
)

func main() {
	// Parse flags
	outputDir := flag.String("output", "./data/csv", "Output directory for generated CSV files")
	numFiles := flag.Int("files", 5, "Number of CSV files to generate")
	recordsPerFile := flag.Int("records", 10000, "Number of records per file")
	flag.Parse()

	fmt.Println("╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║           CSV Sample Data Generator                        ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")
	fmt.Printf("\n📁 Output Directory: %s\n", *outputDir)
	fmt.Printf("📄 Files to Create:  %d\n", *numFiles)
	fmt.Printf("📝 Records per File: %d\n\n", *recordsPerFile)

	// Create output directory
	if err := os.MkdirAll(*outputDir, 0755); err != nil {
		fmt.Printf("❌ Failed to create output directory: %v\n", err)
		os.Exit(1)
	}

	// Seed random number generator
	rand.Seed(time.Now().UnixNano())

	totalRecords := 0
	startTime := time.Now()

	for i := 1; i <= *numFiles; i++ {
		fileName := fmt.Sprintf("orders_%03d.csv", i)
		filePath := filepath.Join(*outputDir, fileName)

		fmt.Printf("📝 Generating %s... ", fileName)

		if err := generateCSV(filePath, *recordsPerFile); err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			continue
		}

		totalRecords += *recordsPerFile
		fmt.Printf("✅ Done\n")
	}

	duration := time.Since(startTime)

	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                   Generation Complete                      ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")
	fmt.Printf("\n📊 Summary:\n")
	fmt.Printf("   ├─ Files Created:   %d\n", *numFiles)
	fmt.Printf("   ├─ Total Records:   %d\n", totalRecords)
	fmt.Printf("   └─ Duration:        %s\n", duration.Round(time.Millisecond))
	fmt.Printf("\n💡 Run the processor with: go run ./cmd/csvprocessor\n")
}

func generateCSV(filePath string, numRecords int) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	headers := []string{"order_id", "customer_name", "email", "city", "product", "quantity", "unit_price", "total", "status", "order_date"}
	if err := writer.Write(headers); err != nil {
		return err
	}

	// Generate records
	baseDate := time.Now().AddDate(0, -6, 0) // Start 6 months ago

	for i := 1; i <= numRecords; i++ {
		firstName := firstNames[rand.Intn(len(firstNames))]
		lastName := lastNames[rand.Intn(len(lastNames))]
		customerName := firstName + " " + lastName
		email := fmt.Sprintf("%s.%s@example.com", firstName, lastName)
		city := cities[rand.Intn(len(cities))]
		product := products[rand.Intn(len(products))]
		quantity := rand.Intn(10) + 1
		unitPrice := float64(rand.Intn(90000)+1000) / 100 // $10.00 - $1000.00
		total := float64(quantity) * unitPrice
		status := statuses[rand.Intn(len(statuses))]
		orderDate := baseDate.Add(time.Duration(rand.Intn(180*24)) * time.Hour).Format("2006-01-02")

		record := []string{
			fmt.Sprintf("ORD-%08d", i),
			customerName,
			email,
			city,
			product,
			fmt.Sprintf("%d", quantity),
			fmt.Sprintf("%.2f", unitPrice),
			fmt.Sprintf("%.2f", total),
			status,
			orderDate,
		}

		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}
