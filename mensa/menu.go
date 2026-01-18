package mensa

import (
	"time"
)

// GetDayMenu returns the menu for a specific date from the OpenMensa data
// If the date falls on a weekend, it returns the menu for the next Monday
func GetDayMenu(menu *OpenMensa, date time.Time) *Day {
	weekday := date.Weekday()

	// If Saturday or Sunday, jump to next Monday
	if weekday == time.Saturday {
		date = date.AddDate(0, 0, 2)
	} else if weekday == time.Sunday {
		date = date.AddDate(0, 0, 1)
	}

	targetDate := date.Format("2006-01-02")

	for _, day := range menu.Canteen.Days {
		if day.Date == targetDate {
			return &day
		}
	}
	return nil
}

// GetStudentPrice returns the student price for a meal, or empty string if not found
func GetStudentPrice(meal *Meal) string {
	for _, p := range meal.Prices {
		if p.Role == "student" {
			return p.Value
		}
	}
	return ""
}

// GetPriceByRole returns the price for a specific role, or empty string if not found
func GetPriceByRole(meal *Meal, role string) string {
	for _, p := range meal.Prices {
		if p.Role == role {
			return p.Value
		}
	}
	return ""
}