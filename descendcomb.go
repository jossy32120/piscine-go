package piscine

import (
	"os"
	"strconv"
)

func DescendComb() {
	// Loop over two digits (from 99 to 0)
	for i := 99; i >= 0; i-- {
		for j := 99; j >= 0; j-- {
			if i != j {
				// Manually format the two numbers with leading zero if necessary
				num1 := strconv.Itoa(i)
				num2 := strconv.Itoa(j)

				// Ensure the strings are two digits long
				if len(num1) < 2 {
					num1 = "0" + num1
				}
				if len(num2) < 2 {
					num2 = "0" + num2
				}

				// Write the combination followed by a comma and space, except after the last combination
				if i != 1 || j != 0 {
					// Use os.Stdout.Write to print the combination and the comma/space
					os.Stdout.Write([]byte(num1 + " " + num2 + ", "))
				} else {
					// Last combination without the comma and space
					os.Stdout.Write([]byte(num1 + " " + num2))
				}
			}
		}
	}
}
