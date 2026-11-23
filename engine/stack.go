package engine

import (
	"fmt"
	"slices"
)

// spell is a card on the stack (112.1).
type spell struct {
	id         ObjectID
	name       string
	controller int
}

// CastSpell has the player cast the named card from their hand (601.2).
func (g *Game) CastSpell(p int, name string) error {
	pl := &g.players[p]
	i := slices.Index(pl.hand, name)
	if i < 0 {
		return fmt.Errorf("cast %s: %w", name, ErrNotInHand)
	}
	cost := cardManaCost(name)
	if !pl.pool.canPay(cost) {
		return fmt.Errorf("cast %s: %w", name, ErrNotEnoughMana) // 601.2h: unpayable costs can't be paid
	}
	pl.hand = slices.Delete(pl.hand, i, i+1)
	pl.pool.pay(cost) // 601.2h
	g.lastID++
	g.stack = append(g.stack, spell{id: g.lastID, name: name, controller: p}) // 601.2a
	g.passes = 0                                                              // 117.3c: the caster keeps priority; 117.4: the passes start over
	return nil
}

// Stack returns the names of the objects on the stack, from the bottom up: the last one is on top (405.2).
func (g *Game) Stack() []string {
	names := make([]string, 0, len(g.stack))
	for _, s := range g.stack {
		names = append(names, s.name)
	}
	return names
}
