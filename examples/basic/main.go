package main

import (
	"fmt"
	"log"

	"github.com/jacolate/mensa-bamberg-go/mensa"
)

func main() {
	// Create a new mensa client with default URL
	client := mensa.NewClient("")

	// Example 1: Get formatted menu (perfect for WhatsApp/messaging)
	fmt.Println("=== FORMATTED MENU (5 DAYS) ===\n")
	formatted, err := client.GetDays(5).Format()
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	fmt.Println(formatted)

	// Example 2: Get raw data for custom processing
	fmt.Println("\n\n=== RAW DATA (3 DAYS) ===\n")
	days, err := client.GetDays(3).Raw()
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	for _, day := range days {
		fmt.Printf("Date: %s - %d categories\n", day.Date, len(day.Categories))
		for _, cat := range day.Categories {
			fmt.Printf("  - %s: %d meals\n", cat.Name, len(cat.Meals))
		}
	}

	// Example 3: Get just today
	fmt.Println("\n\n=== TODAY ONLY ===\n")
	todayFormatted, err := client.GetDays(1).Format()
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	fmt.Println(todayFormatted)
}
