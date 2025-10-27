package piscine

func PodiumPosition(podium [][]string) [][]string {
	// Since we can't use make, we'll rearrange the elements in place
	result := [][]string{}

	// We know the order should be: 1st, 2nd, 3rd, 4th
	// So we'll search for each position in order and build the result
	for i := 1; i <= len(podium); i++ {
		var positionStr string
		switch i {
		case 1:
			positionStr = "1st Place"
		case 2:
			positionStr = "2nd Place"
		case 3:
			positionStr = "3rd Place"
		case 4:
			positionStr = "4th Place"
		}

		// Find this position in the input slice
		for j := 0; j < len(podium); j++ {
			if podium[j][0] == positionStr {
				result = append(result, podium[j])
				break
			}
		}
	}

	return result
}
