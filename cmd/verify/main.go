package main

import (
	"fmt"
	"poly/m/market"
)

func main() {
	state := market.NewState()
	m := state.CreateMarket("Will it rain?", "user1")
	fmt.Printf("Created Market ID: %d, Initial pool: %d\n", m.ID, m.YesPool)

	// Simulate buying with 1.0 "BTC" (which is passed as 1.0 float to bot logic, but here direct engine call uses int64)
	// Let's mimic what the bot handler does:
	// INPUT: 1.0
	inputAmount := 1.0
	satsAmount := int64(inputAmount * float64(market.Polys))

	fmt.Printf("Buying YES with %.8f (%d Sats)\n", inputAmount, satsAmount)

	msg, err := state.Buy("user1", m.ID, market.ShareYes, satsAmount)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Println(msg)

	user := state.GetUser("user1")
	fmt.Printf("User Balance: %d Sats (%.8f)\n", user.Balance, float64(user.Balance)/float64(market.Polys))
}
