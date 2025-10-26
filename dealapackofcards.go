package piscine

import (
	"fmt"
)

func DealAPackOfCards(deck []int) {
	// Each player gets 3 cards (12 total cards / 4 players = 3 cards each)
	cardsPerPlayer := 3
	
	for player := 0; player < 4; player++ {
		start := player * cardsPerPlayer
		end := start + cardsPerPlayer
		
		fmt.Printf("Player %d: ", player+1)
		
		// Print the cards for this player
		for i := start; i < end; i++ {
			fmt.Printf("%d", deck[i])
			if i < end-1 {
				fmt.Printf(", ")
			}
		}
		fmt.Printf("$\n")
	}
}