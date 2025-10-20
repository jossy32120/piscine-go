package piscine

func ConvertBase(nbr, baseFrom, baseTo string) string {
	decimalValue := 0
	baseFromLen := len(baseFrom)

	for i := 0; i < len(nbr); i++ {
		digit := nbr[i]
		digitValue := 0

		for j := 0; j < baseFromLen; j++ {
			if baseFrom[j] == digit {
				digitValue = j
				break
			}
		}

		decimalValue = decimalValue*baseFromLen + digitValue
	}

	if decimalValue == 0 {
		return string(baseTo[0])
	}

	baseToLen := len(baseTo)
	result := ""

	for decimalValue > 0 {
		remainder := decimalValue % baseToLen
		result = string(baseTo[remainder]) + result
		decimalValue = decimalValue / baseToLen
	}

	return result
}
