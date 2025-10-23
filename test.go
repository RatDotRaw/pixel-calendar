package main

import (
	"fmt"
	"strings"
	"time"
)

func main() {
	year := 2024 // Example year, you would get this from user input
	
	// Calculate the first day of the year
	firstDay := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
	
	// Get the weekday (0 = Sunday, 1 = Monday, ..., 6 = Saturday)
	dayOfWeek := firstDay.Weekday()
	
	// Calculate padding for GitHub-style calendar (Monday as first column)
	// Convert Sunday (0) to position 6, making Monday (1) the first position (0)
	padding := (int(dayOfWeek) + 6) % 7
	
	// Alternative: If you want Sunday as first column
	// padding := int(dayOfWeek)
	
	// Create the padding string
	initialPadding := strings.Repeat("   ", padding) // 3 spaces per empty cell
	
	// Print the first week with padding
	fmt.Print(initialPadding)
	
	// Now print the days for the first week
	// Assuming you're using "#" for each day
	currentDay := firstDay
	endOfFirstWeek := firstDay.AddDate(0, 0, 7-padding)
	
	for currentDay.Before(endOfFirstWeek) {
		fmt.Print(" # ")
		currentDay = currentDay.AddDate(0, 0, 1)
	}
	fmt.Println() // End the first week
	
	// Continue with the rest of your calendar...
}