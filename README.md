# Mensa Library

A reusable Go library for fetching and formatting Bamberg Mensa menus from OpenMensa feeds.

## Installation

```bash
go get github.com/jacolate/mensa-bamberg-go/mensa
```

## Usage

### Basic Example

```go
package main

import (
    "fmt"
    "log"

    "github.com/jacolate/mensa-bamberg-go/mensa"
)

func main() {
    // Create a new client with your mensa's feed URL
    client := mensa.NewClient("https://cvzi.github.io/mensa/feed/wuerzburg_mensa-feldkirchenstrasse-bamberg.xml")

    // Get today's menu
    today, err := client.GetTodayMenu()
    if err != nil {
        log.Fatal(err)
    }

    // Format the menu
    formatted := mensa.FormatMenu(today)
    fmt.Println(formatted)
}
```

### Advanced Usage

#### Fetch Full Menu Data

```go
client := mensa.NewClient(feedURL)
menu, err := client.FetchMenu()
if err != nil {
    log.Fatal(err)
}

// Access all days
for _, day := range menu.Canteen.Days {
    fmt.Printf("Date: %s\n", day.Date)
    // ... process meals
}
```

#### Get Menu for Specific Date

```go
client := mensa.NewClient(feedURL)
menu, err := client.FetchMenu()
if err != nil {
    log.Fatal(err)
}

// Get menu for a specific date
date := time.Date(2026, 1, 20, 0, 0, 0, 0, time.Local)
dayMenu := mensa.GetDayMenu(menu, date)
```

#### Access Meal Prices

```go
for _, category := range day.Categories {
    for _, meal := range category.Meals {
        studentPrice := mensa.GetStudentPrice(&meal)
        employeePrice := mensa.GetPriceByRole(&meal, "employee")
        fmt.Printf("%s - Student: %s€, Employee: %s€\n",
            meal.Name, studentPrice, employeePrice)
    }
}
```

#### Custom Formatting

```go
// You can access the raw data and format it yourself
for _, category := range day.Categories {
    fmt.Printf("Category: %s\n", category.Name)
    for _, meal := range category.Meals {
        fmt.Printf("  - %s\n", meal.Name)
    }
}
```
