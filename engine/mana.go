package engine

import (
	"errors"
	"fmt"
)

// Color is one of the five colors of mana (106.1a), or colorless (106.1b).
type Color int

const (
	ColorWhite Color = iota + 1
	ColorBlue
	ColorBlack
	ColorRed
	ColorGreen
	ColorColorless
)

func (c Color) String() string {
	switch c {
	case ColorWhite:
		return "W"
	case ColorBlue:
		return "U"
	case ColorBlack:
		return "B"
	case ColorRed:
		return "R"
	case ColorGreen:
		return "G"
	case ColorColorless:
		return "C"
	default:
		return fmt.Sprintf("Color(%d)", int(c))
	}
}

// manaPool counts mana by type, indexed by color: a player's unspent mana (106.4), the mana symbols of a cost (107.4), or the mana an ability adds (106.3).
type manaPool [ColorColorless + 1]int

func (mp *manaPool) add(mana manaPool) {
	for c, n := range mana {
		mp[c] += n
	}
}

// canPay reports whether the pool holds the mana to pay the cost in full (118.3).
func (mp *manaPool) canPay(c manaCost) bool {
	left := 0
	for color, n := range c.symbols {
		if mp[color] < n {
			return false
		}
		left += mp[color] - n
	}
	return left >= c.generic
}

// pay removes the cost from the pool (118.3a); the pool must be able to pay it.
// Each symbol takes mana of its own type first; the generic part then takes colorless mana, then colors in WUBRG order.
func (mp *manaPool) pay(c manaCost) {
	for color, n := range c.symbols {
		mp[color] -= n
	}
	generic := c.generic
	// TODO(#6): let the player choose which mana pays the generic part.
	for _, color := range []Color{ColorColorless, ColorWhite, ColorBlue, ColorBlack, ColorRed, ColorGreen} {
		n := min(generic, mp[color])
		mp[color] -= n
		generic -= n
	}
}

// manaCost is what a player must spend from their mana pool to cast a card (202.1a).
type manaCost struct {
	symbols manaPool // the colored and colorless mana symbols, which only mana of that type pays (107.4a, 107.4c)
	generic int      // paid with any type of mana (107.4b)
}

// ErrNotEnoughMana is returned when a player casts a spell without the mana in their pool to pay its cost (118.3).
var ErrNotEnoughMana = errors.New("not enough mana to pay the cost")

// ErrNoPriority is returned when a player without priority casts a spell (117.1) or activates a mana ability (605.3a).
var ErrNoPriority = errors.New("player doesn't have priority")

// ErrNoSuchPermanent is returned when an action names a permanent the player doesn't control.
var ErrNoSuchPermanent = errors.New("no such permanent under the player's control")

// ErrNoManaAbility is returned when a player taps for mana a permanent that has no mana ability.
var ErrNoManaAbility = errors.New("permanent has no mana ability")

// ErrTapped is returned when a {T} cost names a permanent that's already tapped (107.5).
var ErrTapped = errors.New("permanent is already tapped")

// ErrSummoningSick is returned when a player activates the {T} ability of a creature they haven't controlled continuously since their most recent turn began (302.6).
var ErrSummoningSick = errors.New("creature hasn't been under its controller's control since their most recent turn began")

// TapForMana activates the "{T}: Add ..." mana ability of a permanent the player controls (305.6, 605.1a): it taps the permanent and adds the mana to the player's pool at once (605.3b).
func (g *Game) TapForMana(p int, id ObjectID) error {
	if err := g.checkInGame(p); err != nil {
		return fmt.Errorf("tap %d for mana: %w", id, err)
	}
	if !g.hasPriority(p) {
		return fmt.Errorf("tap %d for mana: %w", id, ErrNoPriority) // 605.3a
	}
	pl := &g.players[p]
	perm := pl.permanent(id)
	if perm == nil {
		return fmt.Errorf("tap %d for mana: %w", id, ErrNoSuchPermanent)
	}
	if perm.Tapped {
		return fmt.Errorf("tap %s for mana: %w", perm.Name, ErrTapped)
	}
	c := perm.card()
	if c.tapsFor == (manaPool{}) {
		return fmt.Errorf("tap %s for mana: %w", perm.Name, ErrNoManaAbility)
	}
	if perm.isCreature() && !pl.controlledSinceTurnBegan(*perm) {
		return fmt.Errorf("tap %s for mana: %w", perm.Name, ErrSummoningSick) // 302.6
	}
	perm.Tapped = true
	pl.pool.add(c.tapsFor)
	pl.life -= c.tapDamage // 120.3a
	g.retainPriority()     // 117.3c
	return nil
}

// ManaInPool returns how much mana of the color is in the player's mana pool.
func (g *Game) ManaInPool(p int, c Color) int { return g.players[p].pool[c] }
