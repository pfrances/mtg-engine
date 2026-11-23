package engine

import (
	"errors"
	"fmt"
	"slices"
)

// ErrNotInHand is returned when a player tries to play a card that isn't in their hand.
var ErrNotInHand = errors.New("card not in hand")

// ErrNotALand is returned when a player tries to play a card that isn't a land as a land (305.1).
var ErrNotALand = errors.New("not a land card")

// ErrCantPlayLandNow is returned when a player tries to play a land outside a main phase of their turn or without priority (505.6b).
var ErrCantPlayLandNow = errors.New("can't play a land now")

// ErrLandAlreadyPlayed is returned when a player tries to play a land after playing one this turn (305.2).
var ErrLandAlreadyPlayed = errors.New("already played a land this turn")

// ObjectID identifies an object in the game. A card that changes zones becomes a new object with a new ID (400.7).
type ObjectID int

type permanent struct {
	id     ObjectID
	name   string
	tapped bool
}

// PlayLand has the player play the named land card from their hand (305.1) and returns the permanent it becomes.
func (g *Game) PlayLand(p int, name string) (ObjectID, error) {
	if p != g.active || p != g.priority || !g.step.isMain() {
		return 0, fmt.Errorf("play %s: %w", name, ErrCantPlayLandNow)
	}
	pl := &g.players[p]
	if pl.landsPlayed > 0 {
		return 0, fmt.Errorf("play %s: %w", name, ErrLandAlreadyPlayed)
	}
	i := slices.Index(pl.hand, name)
	if i < 0 {
		return 0, fmt.Errorf("play %s: %w", name, ErrNotInHand)
	}
	if !isLand(name) {
		return 0, fmt.Errorf("play %s: %w", name, ErrNotALand)
	}
	pl.hand = slices.Delete(pl.hand, i, i+1)
	pl.landsPlayed++
	g.lastID++
	pl.battlefield = append(pl.battlefield, permanent{id: g.lastID, name: name})
	return g.lastID, nil
}

// Battlefield returns the names of the permanents the player controls.
func (g *Game) Battlefield(p int) []string {
	names := make([]string, 0, len(g.players[p].battlefield))
	for _, perm := range g.players[p].battlefield {
		names = append(names, perm.name)
	}
	return names
}

// IsTapped reports whether the permanent is tapped; it's false for an object that isn't on the battlefield.
func (g *Game) IsTapped(id ObjectID) bool {
	for p := range g.players {
		if perm := g.players[p].permanent(id); perm != nil {
			return perm.tapped
		}
	}
	return false
}

func (pl *player) permanent(id ObjectID) *permanent {
	for i := range pl.battlefield {
		if pl.battlefield[i].id == id {
			return &pl.battlefield[i]
		}
	}
	return nil
}
