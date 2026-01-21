package market

import (
	"fmt"
)

// Buy executes a trade
// amount is in Satoshis
func (s *State) Buy(userID string, marketID int, outcome ShareType, amount int64) (string, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	// 1. Validate User
	user, exists := s.Users[userID]
	if !exists {
		// Auto-register (or error, but safer to auto-register for now)
		user = &User{ID: userID, Balance: 1000 * Polys, Shares: make(map[int]map[ShareType]int64)}
		s.Users[userID] = user
	}

	if user.Balance < amount {
		return "", fmt.Errorf("insufficient balance. You have %.8f", float64(user.Balance)/float64(Polys))
	}

	// 2. Validate Market
	market, exists := s.Markets[marketID]
	if !exists {
		return "", fmt.Errorf("market %d not found", marketID)
	}
	if market.Resolved {
		return "", fmt.Errorf("market is resolved")
	}

	// 3. Execute AMM Trade
	sharesOut := market.ExecuteBuy(outcome, amount)

	// 4. Update Balance
	user.Balance -= amount

	// 5. Update Portfolio
	if user.Shares[marketID] == nil {
		user.Shares[marketID] = make(map[ShareType]int64)
	}
	user.Shares[marketID][outcome] += sharesOut

	// Get new probability for display
	prob := market.GetProb() * 100

	// Display shares bought as units (assuming 1 share = 1 Sat unit? No, shares are scaled too)
	// We'll just print raw shares for now or maybe scaled?
	// If the user said "same size money", maybe shares should also be displayed as BTC?
	// Let's display shares as float with 8 decimals too.
	sharesDisplay := float64(sharesOut) / float64(Polys)

	return fmt.Sprintf("Bought %.8f shares of %s in Market %d. New Price: %.1f%%", sharesDisplay, outcome, marketID, prob), nil
}

// Resolve markets
func (s *State) Resolve(marketID int, outcome ShareType) (string, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	market, exists := s.Markets[marketID]
	if !exists {
		return "", fmt.Errorf("market %d not found", marketID)
	}
	if market.Resolved {
		return "", fmt.Errorf("market already resolved")
	}

	market.Resolved = true
	market.WinningOut = outcome

	// Payout Loop (Inefficient for large scale, fine for bot)
	count := 0
	totalPayout := int64(0)

	for _, user := range s.Users {
		if sharesMap, ok := user.Shares[marketID]; ok {
			winningShares := sharesMap[outcome]
			if winningShares > 0 {
				// Payout 1.0 currency per share?
				// Yes, if shares are in Sats, and we payout 1:1, then it works.
				payout := winningShares
				user.Balance += payout
				totalPayout += payout
				count++
			}
		}
	}

	totalPayoutDisplay := float64(totalPayout) / float64(Polys)

	return fmt.Sprintf("Market %d resolved to %s. Paid out %.8f to %d users.", marketID, outcome, totalPayoutDisplay, count), nil
}
