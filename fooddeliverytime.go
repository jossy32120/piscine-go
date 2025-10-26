package piscine

import "fmt"

// Define the food struct
type food struct {
	preptime int
}

// FoodDeliveryTime function
func FoodDeliveryTime(order string) int {
	// Menu items with corresponding preparation times
	menu := map[string]food{
		"burger":  {preptime: 15},
		"chips":   {preptime: 10},
		"nuggets": {preptime: 12},
	}

	// Check if the item exists in the menu
	if item, exists := menu[order]; exists {
		// Return the preparation time if item exists
		return item.preptime
	}

	// Return error message (404) if item doesn't exist
	fmt.Println("404") // For error output
	return -1          // Use -1 to signify an error in the return value
}
