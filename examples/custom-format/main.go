package main

import (
	"fmt"
	"log"

	"github.com/jacolate/mensa-bamberg-go/mensa"
)

func main() {
	// Example: Using raw data for completely custom formatting
	client := mensa.NewClient("")

	days, err := client.GetDays(2).Raw()
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	for _, day := range days {
		fmt.Printf("\n📅 Menu for %s\n", day.Date)
		fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

		for _, category := range day.Categories {
			fmt.Printf("\n%s:\n", category.Name)
			for _, meal := range category.Meals {
				studentPrice := mensa.GetStudentPrice(&meal)
				fmt.Printf("  • %s - %s€\n", meal.Name, studentPrice)
			}
		}
		fmt.Println()
	}
}