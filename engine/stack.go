package engine

import (
	"errors"
	"fmt"
	"slices"
)

// ErrCantCastNow is returned when a player casts a noninstant spell outside a main phase of their turn or while the stack isn't empty (117.1a).
var ErrCantCastNow = errors.New("can't cast this spell now")

// ErrCantCastLand is returned when a player tries to cast a land card, which is played instead (305.1, 305.9).
var ErrCantCastLand = errors.New("a land can't be cast")

// spell is a card on the stack (112.1).
type spell struct {
	name       string
	owner      PlayerID
	controller PlayerID
}

// CastSpell has the player cast the named card from their hand (601.2).
func (g *Game) CastSpell(p PlayerID, name string) error {
	if err := g.checkInGame(p); err != nil {
		return fmt.Errorf("casting %s: %w", name, err)
	}
	if !g.hasPriority(p) {
		return fmt.Errorf("casting %s: %w", name, ErrNoPriority) // 117.1
	}
	pl := &g.players[p]
	if !slices.Contains(pl.hand, name) {
		return fmt.Errorf("casting %s: %w", name, ErrNotInHand)
	}
	cost, err := g.checkCastable(p, name, 0)
	if err != nil {
		return fmt.Errorf("casting %s: %w", name, err)
	}
	removeCard(&pl.hand, name)
	g.putOnStack(p, name, cost)
	return nil
}

// checkCastable returns the total cost for player p to cast the named card, its mana cost plus the additional generic mana (601.2f),
// or why they can't cast it now: it isn't in the catalog, it's a land, it isn't the right time, or they can't pay the cost.
func (g *Game) checkCastable(p PlayerID, name string, additional int) (manaCost, error) {
	c, ok := cardNamed(name)
	if !ok {
		return manaCost{}, ErrUnknownCard
	}
	if c.cardType == cardTypeLand {
		return manaCost{}, ErrCantCastLand
	}
	if c.cardType != cardTypeInstant && !g.canActAtSorcerySpeed(p) {
		return manaCost{}, ErrCantCastNow // 117.1a, 304.1
	}
	cost := c.cost
	cost.generic += additional
	if !g.players[p].pool.canPay(cost) {
		return manaCost{}, ErrNotEnoughMana // 601.2h: unpayable costs can't be paid
	}
	return cost, nil
}

// putOnStack has player p pay the cost of the named card they cast (601.2h) and puts it on top of the stack as their spell (601.2a); they then receive priority (117.3c).
func (g *Game) putOnStack(p PlayerID, name string, cost manaCost) {
	g.players[p].pool.pay(cost)
	g.stack = append(g.stack, spell{name: name, owner: p, controller: p})
	g.retainPriority()
}

// resolveTop resolves the object on top of the stack (405.5, 608.1), then the active player receives priority (117.3b).
func (g *Game) resolveTop() {
	top := g.stack[len(g.stack)-1]
	g.stack = g.stack[:len(g.stack)-1]
	c, _ := cardNamed(top.name) // CastSpell put only catalogued cards on the stack
	if c.cardType.isPermanent() {
		g.putOntoBattlefield(top.owner, top.controller, top.name) // 608.3a
	} else {
		owner := &g.players[top.owner]
		owner.graveyard = append(owner.graveyard, top.name) // 608.2n
	}
	g.passes = 0
	g.giveActivePlayerPriority() // 117.3b
}

// Stack returns the names of the objects on the stack, from the bottom up: the last one is on top (405.2).
func (g *Game) Stack() []string {
	names := make([]string, 0, len(g.stack))
	for _, s := range g.stack {
		names = append(names, s.name)
	}
	return names
}
