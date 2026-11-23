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

// CastSpell has the player cast a card from their hand (601.2).
func (g *Game) CastSpell(p PlayerID, id ObjectID) error {
	if err := g.checkInGame(p); err != nil {
		return fmt.Errorf("casting %s: %w", g.label(id), err)
	}
	if !g.hasPriority(p) {
		return fmt.Errorf("casting %s: %w", g.label(id), ErrNoPriority) // 117.1
	}
	if !g.inZone(id, zoneHand, p) {
		return fmt.Errorf("casting %s: %w", g.label(id), ErrNotInHand)
	}
	cost, err := g.checkCastable(p, id, 0)
	if err != nil {
		return fmt.Errorf("casting %s: %w", g.Name(id), err)
	}
	g.putOnStack(p, id, cost)
	return nil
}

// checkCastable returns the total cost for player p to cast the object, its mana cost plus the additional generic mana (601.2f),
// or why they can't cast it now: it's a land, it isn't the right time, or they can't pay the cost.
func (g *Game) checkCastable(p PlayerID, id ObjectID, additional int) (ManaCost, error) {
	c := g.def(id)
	if c.Types.Has(CardTypeLand) {
		return ManaCost{}, ErrCantCastLand
	}
	if !c.Types.Has(CardTypeInstant) && !g.canActAtSorcerySpeed(p) {
		return ManaCost{}, ErrCantCastNow // 117.1a, 304.1
	}
	cost := c.Cost
	cost.Generic += additional
	if !g.players[p].pool.canPay(cost) {
		return ManaCost{}, ErrNotEnoughMana // 601.2h: unpayable costs can't be paid
	}
	return cost, nil
}

// putOnStack moves the object player p casts to the top of the stack as their spell (601.2a) and has them pay its cost (601.2h); they then receive priority (117.3c).
func (g *Game) putOnStack(p PlayerID, id ObjectID, cost ManaCost) {
	g.removeObject(id)
	g.putCard(g.objects[id].card, zoneStack, p)
	g.players[p].pool.pay(cost)
	g.retainPriority()
}

// resolveTop resolves the object on top of the stack (405.5, 608.1), then the active player receives priority (117.3b).
func (g *Game) resolveTop() {
	top := g.stack[len(g.stack)-1]
	o := g.objects[top]
	g.removeObject(top)
	if g.def(top).Types.isPermanent() {
		g.putCard(o.card, zoneBattlefield, o.controller) // 608.3a
	} else {
		g.putCard(o.card, zoneGraveyard, g.owner(top)) // 608.2n
	}
	g.passes = 0
	g.giveActivePlayerPriority() // 117.3b
}

// Stack returns the objects on the stack, from the bottom up: the last one is on top (405.2).
func (g *Game) Stack() []ObjectID { return slices.Clone(g.stack) }
