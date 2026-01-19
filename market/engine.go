package market

import (
	"fmt"
)

// Buy executes a trade
func (s *State) Buy(userID string, marketID int, outcome ShareType, amount float64) (string, error) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	// 1. Validate User
	user, exists := s.Users[userID]
	if !exists {
		// Auto-register (or error, but safer to auto-register for now)
		user = &User{ID: userID, Balance: 1000.0, Shares: make(map[int]map[ShareType]float64)}
		s.Users[userID] = user
	}

	if user.Balance < amount {
		return "", fmt.Errorf("insufficient balance. You have %.2f", user.Balance)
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
		user.Shares[marketID] = make(map[ShareType]float64)
	}
	user.Shares[marketID][outcome] += sharesOut

	// Get new probability for display
	prob := market.GetProb() * 100
	if outcome == ShareNo {
		// Prob of "No" is 1 - Prob(Yes)
		// But let's just show Prob(Yes) usually
	}

	return fmt.Sprintf("Bought %.2f shares of %s in Market %d. New Price: %.1f%%", sharesOut, outcome, marketID, prob), nil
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
	totalPayout := 0.0

	for _, user := range s.Users {
		if sharesMap, ok := user.Shares[marketID]; ok {
			winningShares := sharesMap[outcome]
			if winningShares > 0 {
				// Payout 1.0 currency per share?
				// In LMSR, "shares" usually payout $1 if win.
				// Our cost function was calculating cost for these unit shares.
				// So yes, payout is 1.0 * shares.
				payout := winningShares // 1.0 per share
				user.Balance += payout
				totalPayout += payout
				count++
			}
		}
	}

	return fmt.Sprintf("Market %d resolved to %s. Paid out %.2f to %d users.", marketID, outcome, totalPayout, count), nil
}
