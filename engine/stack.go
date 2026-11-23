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
	id         ObjectID
	name       string
	owner      int
	controller int
}

// CastSpell has the player cast the named card from their hand (601.2).
func (g *Game) CastSpell(p int, name string) error {
	if err := g.checkInGame(p); err != nil {
		return fmt.Errorf("cast %s: %w", name, err)
	}
	if p != g.priority {
		return fmt.Errorf("cast %s: %w", name, ErrNoPriority) // 117.1
	}
	pl := &g.players[p]
	i := slices.Index(pl.hand, name)
	if i < 0 {
		return fmt.Errorf("cast %s: %w", name, ErrNotInHand)
	}
	c := cardNamed(name)
	if c.cardType == cardTypeLand {
		return fmt.Errorf("cast %s: %w", name, ErrCantCastLand)
	}
	if c.cardType != cardTypeInstant && !g.canActAtSorcerySpeed(p) {
		return fmt.Errorf("cast %s: %w", name, ErrCantCastNow) // 117.1a, 304.1
	}
	cost := c.cost
	if !pl.pool.canPay(cost) {
		return fmt.Errorf("cast %s: %w", name, ErrNotEnoughMana) // 601.2h: unpayable costs can't be paid
	}
	pl.hand = slices.Delete(pl.hand, i, i+1)
	pl.pool.pay(cost) // 601.2h
	g.lastID++
	g.stack = append(g.stack, spell{id: g.lastID, name: name, owner: p, controller: p}) // 601.2a
	g.passes = 0                                                                        // 117.3c: the caster keeps priority; 117.4: the passes start over
	return nil
}

// resolveTop resolves the object on top of the stack (405.5, 608.1), then the active player receives priority (117.3b).
func (g *Game) resolveTop() {
	top := g.stack[len(g.stack)-1]
	g.stack = g.stack[:len(g.stack)-1]
	if cardNamed(top.name).cardType.isPermanent() {
		g.lastID++ // 400.7: the permanent is a new object
		pl := &g.players[top.controller]
		pl.battlefield = append(pl.battlefield, permanent{id: g.lastID, name: top.name}) // 608.3a
	} else {
		owner := &g.players[top.owner]
		owner.graveyard = append(owner.graveyard, top.name) // 608.2n
	}
	g.passes = 0
	// TODO(#1): check state-based actions before the active player receives priority.
	g.priority = g.active
	if g.players[g.priority].lost {
		g.priority = g.nextInGame(g.priority) // 800.4j
	}
}

// Stack returns the names of the objects on the stack, from the bottom up: the last one is on top (405.2).
func (g *Game) Stack() []string {
	names := make([]string, 0, len(g.stack))
	for _, s := range g.stack {
		names = append(names, s.name)
	}
	return names
}
