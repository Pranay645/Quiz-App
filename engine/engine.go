package engine

import (
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
)

type GameEngine struct {
	correctAnswer string
	winnerUserID  atomic.Value
	mu            sync.RWMutex
	once          sync.Once
}

func NewGameEngine(answer string) *GameEngine {
	return &GameEngine{correctAnswer: strings.TrimSpace(answer)}
}

// Submit applies the quiz rules
func (g *GameEngine) Submit(userID, answer string) (bool, bool) {

	if strings.TrimSpace(answer) != g.correctAnswer {
		return false, false
	}

	if g.winnerUserID.Load() == nil {
		g.winnerUserID.Store(userID) // first correct wins
		fmt.Printf("Winner: %s\n", userID)
		return true, true
	}

	isWinner := g.winnerUserID.Load().(string) == userID
	return true, isWinner
}
