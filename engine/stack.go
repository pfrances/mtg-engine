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

// CastChoices holds the choices a player makes as they cast a spell (601.2b-c); its zero value makes none, which is all a spell without targets needs.
type CastChoices struct {
	// Targets are the targets the player chooses for the spell (601.2c), one for each of its target specs, in order.
	Targets []Target
	// X is the value the player announces for X in the spell's mana cost or additional cost (107.3a, 601.2b); it must be 0 for a spell without one.
	X int
}

// ErrIllegalX is returned when a player announces a negative value for X (107.3a), which can't be paid (107.1b),
// or a value other than 0 for a spell or ability without X in its cost (107.3).
var ErrIllegalX = errors.New("illegal value for X")

// CastSpell has the player cast a card from their hand (601.2) with the choices they make for it.
func (g *Game) CastSpell(p PlayerID, id ObjectID, choices CastChoices) error {
	if err := g.checkInGame(p); err != nil {
		return fmt.Errorf("casting %s: %w", g.label(id), err)
	}
	if !g.hasPriority(p) {
		return fmt.Errorf("casting %s: %w", g.label(id), ErrNoPriority) // 117.1
	}
	if !g.inZone(id, zoneHand, p) {
		return fmt.Errorf("casting %s: %w", g.label(id), ErrNotInHand)
	}
	cost, err := g.checkCastable(p, id, 0, choices.X)
	if err != nil {
		return fmt.Errorf("casting %s: %w", g.Name(id), err)
	}
	if err := g.checkTargets(g.targetSpecs(id), choices.Targets, p); err != nil {
		return fmt.Errorf("casting %s: %w", g.Name(id), err)
	}
	g.putOnStack(p, id, cost, choices)
	return nil
}

// checkCastable returns the total mana cost for player p to cast the object, its mana cost with the value x announced for X, plus the additional generic mana (601.2f),
// or why they can't cast it now: it's a land, it isn't the right time, X is illegal, or they can't pay the cost, its mana or the life its additional cost has them pay.
func (g *Game) checkCastable(p PlayerID, id ObjectID, additional, x int) (ManaCost, error) {
	c := g.characteristics(id)
	if c.types.Has(CardTypeLand) {
		return ManaCost{}, ErrCantCastLand
	}
	if !c.types.Has(CardTypeInstant) && !g.canActAtSorcerySpeed(p) {
		return ManaCost{}, ErrCantCastNow // 117.1a, 304.1
	}
	if !c.cost.legalX(x) && (x < 0 || !c.paysXLife) {
		return ManaCost{}, ErrIllegalX // 107.1b, 107.3: X may be in the mana cost, or in the life the additional cost has the caster pay
	}
	if c.paysXLife && g.players[p].life < x {
		return ManaCost{}, ErrNotEnoughLife // 119.4
	}
	cost := c.cost.withX(x) // 107.3a
	cost.Generic += additional
	if !g.players[p].pool.canPay(cost) {
		return ManaCost{}, ErrNotEnoughMana // 601.2h: unpayable costs can't be paid
	}
	return cost, nil
}

// putOnStack moves the object player p casts to the top of the stack as their spell (601.2a), with the targets they chose (601.2c), and has them pay its cost (601.2h),
// its mana cost and any life its additional cost has them pay, after which it becomes cast (601.2i); they then receive priority (117.3c).
func (g *Game) putOnStack(p PlayerID, id ObjectID, cost ManaCost, choices CastChoices) {
	spell := g.moveObject(id, zoneStack, p)
	g.setTargets(spell, choices.Targets) // 601.2c
	g.objects[spell].x = choices.X       // 107.3a
	g.pay(p, cost)
	if g.characteristics(spell).paysXLife {
		g.loseLife(p, choices.X) // 119.4: paying life is losing it
	}
	g.record(event{kind: eventKindCast, object: spell}) // 601.2i
	g.retainPriority()
}

// setTargets makes the objects and players chosen the targets of the spell or ability on the stack (601.2c, 603.3d), recording each object becoming a target as an event.
func (g *Game) setTargets(id ObjectID, targets []Target) {
	g.objects[id].targets = slices.Clone(targets)
	g.beginSimultaneous()
	for _, t := range targets {
		if t.Object != 0 {
			g.record(event{kind: eventKindBecomesTarget, object: t.Object, targeting: id})
		}
	}
	g.endSimultaneous()
}

// pay has player p pay the cost from their mana pool, which can pay it (118.3a): each symbol with mana of its own type, the generic part with the mana they choose.
func (g *Game) pay(p PlayerID, cost ManaCost) {
	pool := &g.players[p].pool
	for color, n := range cost.Symbols {
		pool[color] -= n
	}
	for color, n := range g.chooser.GenericMana(g, p, *pool, cost.Generic) {
		pool[color] -= n
	}
}

// resolveTop resolves the object on top of the stack (405.5, 608.1), then the active player receives priority (117.3b).
func (g *Game) resolveTop() {
	top := g.stack[len(g.stack)-1]
	switch {
	case g.isAbility(top):
		g.resolve(top, g.objects[top].ability)
		g.removeObject(top) // 608.2n: an ability ceases to exist
	case g.characteristics(top).types.isPermanent():
		g.moveObject(top, zoneBattlefield, g.controller(top)) // 608.3a
	default:
		if ability := g.spellAbility(top); ability != nil {
			g.resolve(top, ability)
		}
		g.moveObject(top, zoneGraveyard, g.owner(top)) // 608.2n
	}
	g.passes = 0
	g.givePriority(g.active) // 117.3b
}

// spellAbility returns the spell ability of the instant or sorcery spell (113.3a), which it follows as it resolves (608.2):
// its ability that is neither a mana ability, nor a triggered ability, nor an activated ability.
// It returns nil for a spell without one, and for a permanent spell, which has none (113.3a).
func (g *Game) spellAbility(id ObjectID) *Ability {
	c := g.characteristics(id)
	if !c.types.Has(CardTypeInstant) && !c.types.Has(CardTypeSorcery) {
		return nil
	}
	abilities := c.abilities
	for i := range abilities {
		if !abilities[i].Mana.exists() && abilities[i].Trigger.Kind == 0 && !abilities[i].Activated {
			return &abilities[i]
		}
	}
	return nil
}

// targetSpecs returns what the spell targets (115.1a): the target specs of its spell ability, if it has one.
func (g *Game) targetSpecs(id ObjectID) []TargetSpec {
	if ability := g.spellAbility(id); ability != nil {
		return ability.Targets
	}
	return nil
}

// Stack returns the objects on the stack, from the bottom up: the last one is on top (405.2).
// A triggered ability on the stack is an object of its own (113.1c), named after its source; see [Game.Source].
func (g *Game) Stack() []ObjectID { return slices.Clone(g.stack) }

// Source returns the source of the object (113.7): for an ability on the stack, the object whose ability it is, which may have ceased to exist since;
// for any other object, the object itself. It returns 0 for an ID no object has had.
func (g *Game) Source(id ObjectID) ObjectID {
	if !g.known(id) {
		return 0
	}
	if g.isAbility(id) {
		return g.objects[id].source
	}
	return id
}
