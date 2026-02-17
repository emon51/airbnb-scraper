package main

import (
	"fmt"
	"github.com/emon51/airbnb-scraper/models"

)


func main() {
	fmt.Println("Airbnb Scraper Starting...")
	
	// Test data
	listing := models.Listing{
		Platform: "Airbnb",
		Title:    "Test Title",
		Price:    1500.0,
		Location: "Banani, Dhaka",
		Rating:   4.5,
		URL:      "http://test.com",
	}

	fmt.Printf("Platform: %s\n", listing.Platform)
	fmt.Printf("Title: %s\n", listing.Title)
	fmt.Printf("Price: %.2f Tk\n", listing.Price)
	fmt.Printf("Location: %s\n", listing.Location)
	fmt.Printf("Rating: %.1f\n", listing.Rating)
	fmt.Printf("URL: %s\n", listing.URL)
}