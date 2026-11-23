package engine

import (
	"errors"
	"fmt"
)

// ErrNotInHand is returned when a player tries to play a card that isn't in their hand.
var ErrNotInHand = errors.New("card not in hand")

// ErrNotALand is returned when a player tries to play a card that isn't a land as a land (305.1).
var ErrNotALand = errors.New("not a land card")

// ErrCantPlayLandNow is returned when a player tries to play a land outside a main phase of their turn, without priority or while the stack isn't empty (305.1, 505.6b).
var ErrCantPlayLandNow = errors.New("can't play a land now")

// ErrLandAlreadyPlayed is returned when a player tries to play a land after playing one this turn (305.2).
var ErrLandAlreadyPlayed = errors.New("already played a land this turn")

// PlayLand has the player play a land card from their hand (305.1) and returns the permanent it becomes.
func (g *Game) PlayLand(p PlayerID, id ObjectID) (ObjectID, error) {
	if err := g.checkInGame(p); err != nil {
		return 0, fmt.Errorf("playing %s: %w", g.label(id), err)
	}
	if !g.hasPriority(p) || !g.canActAtSorcerySpeed(p) {
		return 0, fmt.Errorf("playing %s: %w", g.label(id), ErrCantPlayLandNow)
	}
	pl := &g.players[p]
	if pl.landsPlayed > 0 {
		return 0, fmt.Errorf("playing %s: %w", g.label(id), ErrLandAlreadyPlayed)
	}
	if !g.inZone(id, zoneHand, p) {
		return 0, fmt.Errorf("playing %s: %w", g.label(id), ErrNotInHand)
	}
	if !g.def(id).Types.Has(CardTypeLand) {
		return 0, fmt.Errorf("playing %s: %w", g.Name(id), ErrNotALand)
	}
	pl.landsPlayed++
	g.removeObject(id)
	perm := g.putCard(g.objects[id].card, zoneBattlefield, p)
	g.retainPriority() // 117.3c: playing a land is a special action (116.2a)
	return perm, nil
}

// Permanents returns the permanents the player controls, in the order they entered the battlefield.
func (g *Game) Permanents(p PlayerID) []ObjectID { return g.permanentsControlledBy(p) }

// IsTapped reports whether the permanent is tapped; ok is false for an object that isn't on the battlefield.
func (g *Game) IsTapped(id ObjectID) (tapped, ok bool) {
	if perm := g.permanent(id); perm != nil {
		return perm.tapped, true
	}
	return false, false
}

// Damage returns the damage marked on the object (120.3e); an object that has ceased to exist keeps what it last had.
func (g *Game) Damage(id ObjectID) int { return g.objects[id].damage }

// MinusOneCounters returns the number of -1/-1 counters on the object (122.1a); an object that has ceased to exist keeps what it last had.
func (g *Game) MinusOneCounters(id ObjectID) int { return g.objects[id].minusOneCounters }
