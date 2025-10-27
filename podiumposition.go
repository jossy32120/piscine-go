package piscine

func PodiumPosition(podium [][]string) [][]string {
	// Create a new slice to hold the sorted result
	result := make([][]string, len(podium))

	// Iterate through each position and place it in the correct index
	for i := 0; i < len(podium); i++ {
		// Extract the position string from the inner slice
		positionStr := podium[i][0]

		// Determine the correct index based on the position
		var correctIndex int
		switch positionStr {
		case "1st Place":
			correctIndex = 0
		case "2nd Place":
			correctIndex = 1
		case "3rd Place":
			correctIndex = 2
		case "4th Place":
			correctIndex = 3
		}

		// Place the position in the correct index
		result[correctIndex] = podium[i]
	}

	return result
}
