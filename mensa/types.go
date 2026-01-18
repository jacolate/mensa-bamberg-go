package mensa

type OpenMensa struct {
	Canteen Canteen `xml:"canteen"`
}

type Canteen struct {
	Days []Day `xml:"day"`
}

type Day struct {
	Date       string     `xml:"date,attr"`
	Categories []Category `xml:"category"`
}

type Category struct {
	Name  string `xml:"name,attr"`
	Meals []Meal `xml:"meal"`
}

type Meal struct {
	Name   string  `xml:"name"`
	Prices []Price `xml:"price"`
}

type Price struct {
	Role  string `xml:"role,attr"`
	Value string `xml:",chardata"`
}

type DaysResult struct {
	days []Day
	err  error
}
