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

// ObjectID identifies an object in the game. A card that changes zones becomes a new object with a new ID (400.7).
type ObjectID int

// Permanent is a card on the battlefield (110.1).
type Permanent struct {
	ID     ObjectID
	Name   string
	Tapped bool
	Damage int // the damage marked on it (120.3e), until the cleanup step (120.6)
	// MinusOneCounters is the number of -1/-1 counters on it, each subtracting 1 from its power and toughness (122.1a).
	MinusOneCounters int

	// owner is the player who owns it (108.3); its controller is the player whose battlefield holds it.
	owner PlayerID
	// enteredTurn is the turn it came under its controller's control; 0 for a permanent set up as there since before the game began.
	// TODO(#3): a change of control would have to reset it once control can change.
	enteredTurn int
}

// card returns the characteristics printed on the permanent's card (109.3); only catalogued cards reach the battlefield.
func (perm Permanent) card() *CardDef {
	c, _ := lookupCard(perm.Name)
	return c
}

// isCreature reports whether the permanent is a creature (302).
func (perm Permanent) isCreature() bool { return perm.card().Types.Has(CardTypeCreature) }

// power returns the permanent's power: its card's, less its -1/-1 counters (122.1a, 613.4c).
func (perm Permanent) power() int { return perm.card().Power - perm.MinusOneCounters }

// toughness returns the permanent's toughness: its card's, less its -1/-1 counters (122.1a, 613.4c).
func (perm Permanent) toughness() int { return perm.card().Toughness - perm.MinusOneCounters }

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
	g.lastID++
	pl := &g.players[controller]
	pl.battlefield = append(pl.battlefield, Permanent{ID: g.lastID, Name: name, owner: owner, enteredTurn: g.turn})
	return g.lastID
}

// Permanents returns a copy of the permanents the player controls, in the order they entered the battlefield.
func (g *Game) Permanents(p PlayerID) []Permanent { return slices.Clone(g.players[p].battlefield) }

// IsTapped reports whether the permanent is tapped; ok is false for an object that isn't on the battlefield.
func (g *Game) IsTapped(id ObjectID) (tapped, ok bool) {
	for p := range g.players {
		if perm := g.players[p].permanent(id); perm != nil {
			return perm.Tapped, true
		}
	}
	return false, false
}
