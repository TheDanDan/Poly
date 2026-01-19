package market

import "sync"

type ShareType string

const (
	ShareYes ShareType = "YES"
	ShareNo  ShareType = "NO"
)

type Market struct {
	ID         int
	Question   string
	CreatorID  string
	Resolved   bool
	WinningOut ShareType

	// Liquidity Pool (CPMM: YesPool * NoPool = K)
	YesPool float64
	NoPool  float64
	K       float64
}

type User struct {
	ID      string
	Balance float64
	// MarketID -> ShareType -> Amount
	Shares map[int]map[ShareType]float64
}

// Global state (In-Memory for MVP)
type State struct {
	Markets map[int]*Market
	Users   map[string]*User
	NextID  int
	Mu      sync.RWMutex
}

func NewState() *State {
	return &State{
		Markets: make(map[int]*Market),
		Users:   make(map[string]*User),
		NextID:  1,
	}
}
