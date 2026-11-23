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

// ErrCantPlayLandNow is returned when a player tries to play a land outside a main phase of their turn, without priority or while the stack isn't empty (305.1, 505.6b).
var ErrCantPlayLandNow = errors.New("can't play a land now")

// ErrLandAlreadyPlayed is returned when a player tries to play a land after playing one this turn (305.2).
var ErrLandAlreadyPlayed = errors.New("already played a land this turn")

// Permanent is a snapshot of a card on the battlefield (110.1).
type Permanent struct {
	ID     ObjectID
	Name   string
	Tapped bool
	Damage int // the damage marked on it (120.3e), until the cleanup step (120.6)
	// MinusOneCounters is the number of -1/-1 counters on it, each subtracting 1 from its power and toughness (122.1a).
	MinusOneCounters int
}

// PlayLand has the player play the named land card from their hand (305.1) and returns the permanent it becomes.
func (g *Game) PlayLand(p PlayerID, name string) (ObjectID, error) {
	if err := g.checkInGame(p); err != nil {
		return 0, fmt.Errorf("playing %s: %w", name, err)
	}
	if !g.hasPriority(p) || !g.canActAtSorcerySpeed(p) {
		return 0, fmt.Errorf("playing %s: %w", name, ErrCantPlayLandNow)
	}
	pl := &g.players[p]
	if pl.landsPlayed > 0 {
		return 0, fmt.Errorf("playing %s: %w", name, ErrLandAlreadyPlayed)
	}
	if !slices.Contains(pl.hand, name) {
		return 0, fmt.Errorf("playing %s: %w", name, ErrNotInHand)
	}
	c, ok := lookupCard(name)
	if !ok {
		return 0, fmt.Errorf("playing %s: %w", name, ErrUnknownCard)
	}
	if !c.Types.Has(CardTypeLand) {
		return 0, fmt.Errorf("playing %s: %w", name, ErrNotALand)
	}
	removeCard(&pl.hand, name)
	pl.landsPlayed++
	id := g.putOntoBattlefield(p, p, name)
	g.retainPriority() // 117.3c: playing a land is a special action (116.2a)
	return id, nil
}

// putOntoBattlefield puts the owner's named card onto the battlefield under the controller's control as a new object (400.7) and returns its ID.
func (g *Game) putOntoBattlefield(owner, controller PlayerID, name string) ObjectID {
	id := g.newObject(object{name: name, owner: owner, controller: controller, onBattlefield: true, enteredTurn: g.turn})
	g.battlefield = append(g.battlefield, id)
	return id
}

// Permanents returns a copy of the permanents the player controls, in the order they entered the battlefield.
func (g *Game) Permanents(p PlayerID) []Permanent {
	var perms []Permanent
	for _, id := range g.permanentsControlledBy(p) {
		o := &g.objects[id]
		perms = append(perms, Permanent{ID: id, Name: o.name, Tapped: o.tapped, Damage: o.damage, MinusOneCounters: o.minusOneCounters})
	}
	return perms
}

// IsTapped reports whether the permanent is tapped; ok is false for an object that isn't on the battlefield.
func (g *Game) IsTapped(id ObjectID) (tapped, ok bool) {
	if perm := g.permanent(id); perm != nil {
		return perm.tapped, true
	}
	return false, false
}
