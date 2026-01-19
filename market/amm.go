package market

import (
	"math"
)

// Initial Liquidity per side for new markets
const InitialLiquidity = 100.0

// CreateMarket initializes a new market with equal yes/no pools.
// K = 100 * 100 = 10,000
func (s *State) CreateMarket(question, creatorID string) *Market {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	m := &Market{
		ID:        s.NextID,
		Question:  question,
		CreatorID: creatorID,
		Resolved:  false,
		YesPool:   InitialLiquidity,
		NoPool:    InitialLiquidity,
		K:         InitialLiquidity * InitialLiquidity,
	}
	s.Markets[s.NextID] = m
	s.NextID++
	return m
}

// GetUser ensures user exists and returns them
func (s *State) GetUser(userID string) *User {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	if _, ok := s.Users[userID]; !ok {
		s.Users[userID] = &User{
			ID:      userID,
			Balance: 1000.0, // Start with 1000 points
			Shares:  make(map[int]map[ShareType]float64),
		}
	}
	return s.Users[userID]
}

// CalculateBuy returns shares received for a given input amount
// Based on Constant Product: (PoolA + Input) * (PoolB - Output) = K
// Output = PoolB - (K / (PoolA + Input))

// LMSR Cost function
func (m *Market) LMSRCost(yes, no float64) float64 {
	b := 100.0 // Liquidity parameter
	return b * math.Log(math.Exp(yes/b)+math.Exp(no/b))
}

// Buy calculates shares for a given dollar amount
// Returns shares purchased
func (m *Market) ExecuteBuy(outcome ShareType, investAmount float64) float64 {
	b := 100.0

	// Current Pools (representing outstanding shares really)
	// For LMSR, YesPool and NoPool track "Quantity of shares outstanding".
	// Initial state: 0, 0 cost is b * ln(2).

	// Wait, we initialized pools to 100. Let's say that's our baseline.

	currentCost := m.LMSRCost(m.YesPool, m.NoPool)
	newTotalCost := currentCost + investAmount

	// Solving for new shares count
	// exp(Cost/b) = exp(Yes/b) + exp(No/b)
	// We are increasing ONE of them.

	// exp((Cost+Invest)/b) = exp(NewYes/b) + exp(No/b)
	term := math.Exp(newTotalCost / b)

	if outcome == ShareYes {
		// exp(NewYes/b) = term - exp(No/b)
		val := term - math.Exp(m.NoPool/b)
		if val <= 0 {
			return 0
		} // Should not happen with log math
		newYes := b * math.Log(val)
		sharesBought := newYes - m.YesPool
		m.YesPool = newYes
		return sharesBought
	} else {
		// outcome == ShareNo
		val := term - math.Exp(m.YesPool/b)
		if val <= 0 {
			return 0
		}
		newNo := b * math.Log(val)
		sharesBought := newNo - m.NoPool
		m.NoPool = newNo
		return sharesBought
	}
}

// GetProb returns current probability of Yes
func (m *Market) GetProb() float64 {
	b := 100.0
	// Prob(Yes) = e^(Yes/b) / (e^(Yes/b) + e^(No/b))
	expYes := math.Exp(m.YesPool / b)
	expNo := math.Exp(m.NoPool / b)
	return expYes / (expYes + expNo)
}
