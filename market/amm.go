package market

import (
	"math"
)

const Polys int64 = 100_000_000

// Initial Liquidity per side for new markets
// 100.0 (previous) * Sats
var InitialLiquidity int64 = 100 * Polys

// CreateMarket initializes a new market with equal yes/no pools.
// K = 100 * 100 = 10,000 (scaled by Sats^2)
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
		// K is techincally Yes * No, but for LMSR constant product isn't exactly matching K in the CPMM sense in the same way.
		// However, we'll store it as product if needed, though K isn't really used for LMSR cost function directly.
		// Let's keep it consistent with previous logic:
		K: InitialLiquidity * InitialLiquidity,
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
			Balance: 1000 * Polys, // Start with 1,000.00 BTC worth of stats (big rich!) or just 1000 sats?
			// Previous was 1000.0. User likely meant "units".
			// If we treat 1.0 as 1 BTC, then 1000 * Sats is correct for "same size money".
			Shares: make(map[int]map[ShareType]int64),
		}
	}
	return s.Users[userID]
}

// LMSR Cost function
// Inputs are in Satoshis (int64).
// Returns Cost in Satoshis (int64).
func (m *Market) LMSRCost(yes, no int64) int64 {
	b := 100.0 * float64(Polys) // Liquidity parameter, scaled
	// Convert int64 -> float64 for math
	yF := float64(yes)
	nF := float64(no)

	costF := b * math.Log(math.Exp(yF/b)+math.Exp(nF/b))
	return int64(math.Ceil(costF)) // Ceil to ensure we don't undercharge? Or Round? Standard is usually Ceil for cost.
}

// ExecuteBuy calculates shares for a given amount
// investAmount is in Satoshis
// Returns shares purchased in Satoshis
func (m *Market) ExecuteBuy(outcome ShareType, investAmount int64) int64 {
	b := 100.0 * float64(Polys)

	// Convert Pools to float
	yesF := float64(m.YesPool)
	noF := float64(m.NoPool)

	currentCostF := b * math.Log(math.Exp(yesF/b)+math.Exp(noF/b))
	newTotalCostF := currentCostF + float64(investAmount)

	// Solving for new shares count
	// exp(Cost/b) = exp(Yes/b) + exp(No/b)
	term := math.Exp(newTotalCostF / b)

	if outcome == ShareYes {
		// exp(NewYes/b) = term - exp(No/b)
		val := term - math.Exp(noF/b)
		if val <= 0 {
			return 0
		}
		newYesF := b * math.Log(val)
		// Let's use Round or Ceil. Ideally matches cost func.
		// If we use Floor for shares bought, we are safer for the system (user gets slightly less).
		newYes := int64(math.Floor(newYesF)) // Be conservative on shares given? Or exact?

		sharesBought := newYes - m.YesPool
		m.YesPool = newYes
		// Note: YesPool increasing means price of Yes goes UP.
		// The pool here represents "outstanding shares" roughly in LMSR formulation used here.

		return sharesBought
	} else {
		// outcome == ShareNo
		val := term - math.Exp(yesF/b)
		if val <= 0 {
			return 0
		}
		newNoF := b * math.Log(val)
		newNo := int64(math.Floor(newNoF))

		sharesBought := newNo - m.NoPool
		m.NoPool = newNo
		return sharesBought
	}
}

// GetProb returns current probability of Yes
func (m *Market) GetProb() float64 {
	b := 100.0 * float64(Polys)
	yesF := float64(m.YesPool)
	noF := float64(m.NoPool)

	// Prob(Yes) = e^(Yes/b) / (e^(Yes/b) + e^(No/b))
	expYes := math.Exp(yesF / b)
	expNo := math.Exp(noF / b)
	return expYes / (expYes + expNo)
}
