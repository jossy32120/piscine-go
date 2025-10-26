package piscine

import "strconv"

// Function to manually format two-digit numbers and print them
func DescendComb() {
	// Loop over two digits (from 99 to 0)
	for i := 99; i >= 0; i-- {
		for j := 99; j >= 0; j-- {
			if i != j {
				// Manually format the two numbers with leading zero if necessary
				// Convert i and j to strings
				num1 := strconv.Itoa(i)
				num2 := strconv.Itoa(j)

				// Ensure the strings are two digits long
				if len(num1) < 2 {
					num1 = "0" + num1
				}
				if len(num2) < 2 {
					num2 = "0" + num2
				}

				// Print the combination followed by a comma and space, except after the last combination
				if i != 1 || j != 0 {
					print(num1 + " " + num2 + ", ")
				} else {
					print(num1 + " " + num2)
				}
			}
		}
	}
}
