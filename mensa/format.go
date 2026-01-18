package mensa

import (
	"fmt"
	"strings"
)

func FormatMenu(day *Day) string {
	var result strings.Builder

	for _, category := range day.Categories {
		switch category.Name {
		case "Vegan":
			result.WriteString("🥗 *Vegan*\n")
		case "Fleischlos":
			result.WriteString("🧀 *Vegetarisch*\n")
		case "Gefluegel":
			result.WriteString("🍗 *Geflügel*\n")
		case "Schwein":
			result.WriteString("🐷 *Schwein*\n")
		case "Fisch":
			result.WriteString("🐟 *Fisch*\n")
		default:
			result.WriteString("🍽 *" + category.Name + "*\n")
		}

		for _, meal := range category.Meals {
			price := ""
			for _, p := range meal.Prices {
				if p.Role == "student" {
					price = p.Value + "€"
					break
				}
			}
			result.WriteString("• " + meal.Name + " (" + price + ")\n")
		}
		result.WriteString("\n")
	}

	return result.String()
}

func (r *DaysResult) Format() (string, error) {
	if r.err != nil {
		return "", r.err
	}

	if len(r.days) == 0 {
		return "No menus available", nil
	}

	var result strings.Builder
	for i, day := range r.days {
		if i > 0 {
			result.WriteString("\n" + strings.Repeat("=", 40) + "\n\n")
		}
		result.WriteString(fmt.Sprintf("📅 %s\n\n", day.Date))
		result.WriteString(FormatMenu(&day))
	}

	return result.String(), nil
}

func (r *DaysResult) Raw() ([]Day, error) {
	return r.days, r.err
}