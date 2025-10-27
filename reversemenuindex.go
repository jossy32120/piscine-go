package piscine

func ReverseMenuIndex(menu []string) []string {
	// Get the length of the menu
	length := len(menu)

	// Create a new slice with the same length
	reversed := make([]string, length)

	// Fill the new slice in reverse order
	for i := 0; i < length; i++ {
		reversed[i] = menu[length-1-i]
	}

	return reversed
}
