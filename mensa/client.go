package mensa

import (
	"encoding/xml"
	"net/http"
	"time"
)

const (
	FeldkirchenStrasseFeedURL = "https://cvzi.github.io/mensa/feed/wuerzburg_mensa-feldkirchenstrasse-bamberg.xml"
	
	AuStrasseFeedURL = "https://cvzi.github.io/mensa/feed/wuerzburg_mensa-austrasse-bamberg.xml"
	
	DefaultFeedURL = AuStrasseFeedURL
)

type Client struct {
	baseURL string
}

func NewClient(feedURL string) *Client {
	if feedURL == "" {
		feedURL = DefaultFeedURL
	}
	return &Client{
		baseURL: feedURL,
	}
}

// FetchMenu retrieves the menu from the configured feed URL
func (c *Client) FetchMenu() (*OpenMensa, error) {
	resp, err := http.Get(c.baseURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var data OpenMensa
	err = xml.NewDecoder(resp.Body).Decode(&data)
	if err != nil {
		return nil, err
	}
	return &data, nil
}

// GetTodayMenu returns the menu for today (or next Monday if weekend)
func (c *Client) GetTodayMenu() (*Day, error) {
	menu, err := c.FetchMenu()
	if err != nil {
		return nil, err
	}
	return GetDayMenu(menu, time.Now()), nil
}

// GetDays returns a DaysResult for the next N days (excluding weekends)
// Use .Format() to get formatted string or .Raw() to get the raw Day structs
// days parameter specifies how many days to return (1 = today only, 2 = today + tomorrow, etc.)
func (c *Client) GetDays(days int) *DaysResult {
	if days < 1 {
		days = 1
	}

	menu, err := c.FetchMenu()
	if err != nil {
		return &DaysResult{err: err}
	}

	var result []Day
	date := time.Now()

	for len(result) < days {
		dayMenu := GetDayMenu(menu, date)
		if dayMenu != nil {
			result = append(result, *dayMenu)
		}

		// Move to next day
		date = date.AddDate(0, 0, 1)

		// Skip weekends
		if date.Weekday() == time.Saturday {
			date = date.AddDate(0, 0, 2)
		} else if date.Weekday() == time.Sunday {
			date = date.AddDate(0, 0, 1)
		}

		// Safety check: stop if we've checked too many days (e.g., feed doesn't have enough data)
		if time.Until(date).Hours() > 24*30 {
			break
		}
	}

	return &DaysResult{days: result}
}
