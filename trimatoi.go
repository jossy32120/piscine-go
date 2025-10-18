package piscine

func TrimAtoi(s string) int {
	result := 0
	sign := 1
	foundDigit := false
	foundSign := false

	for _, char := range s {
		if char >= '0' && char <= '9' {
			foundDigit = true
			result = result*10 + int(char-'0')
		} else if char == '-' && !foundDigit && !foundSign {
			sign = -1
			foundSign = true
		} else if char == '+' && !foundDigit && !foundSign {
			foundSign = true
		}
	}

	return result * sign
}
