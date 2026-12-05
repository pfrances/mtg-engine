package engine

import (
	"errors"
	"fmt"
	"slices"

	"mtg-engine/model"
)

// ErrCantCastNow is returned when a player casts a noninstant spell outside a main phase of their turn or while the stack isn't empty (117.1a).
var ErrCantCastNow = errors.New("can't cast this spell now")

// ErrCantCastLand is returned when a player tries to cast a land card, which is played instead (305.1, 305.9).
var ErrCantCastLand = errors.New("a land can't be cast")

// CastChoices holds the choices a player makes as they cast a spell or activate an ability (601.2b-c); its zero value makes none, which is all a spell without modes or targets needs.
// [Game.CastOptions] lists what can be chosen.
type CastChoices struct {
	// Modes are the modes the player chooses for a modal spell (601.2b), by index and in the order printed, one several times if it may be (700.2d); none for another spell.
	Modes []int
	// Targets are the targets the player chooses for the spell (601.2c): a list for each instance of the word "target" in the modes chosen, in order.
	Targets [][]Target
	// X is the value the player announces for X in the spell's mana cost or additional cost (107.3a, 601.2b); it must be 0 for a spell without one.
	X int
	// Warp is the announcement that the spell is cast for its warp cost, the alternative cost of 702.185a, rather than its mana cost (601.2b, 118.9a).
	Warp bool
	// Paid is the permanent to sacrifice, or the object to choose, for the spell's additional cost, if it has one of those (118.8, 601.2b, 601.2h).
	Paid []ObjectID
}

// clone returns choices that share nothing with it.
func (c CastChoices) clone() CastChoices {
	c.Modes = slices.Clone(c.Modes)
	c.Paid = slices.Clone(c.Paid)
	c.Targets = slices.Clone(c.Targets)
	for i := range c.Targets {
		c.Targets[i] = slices.Clone(c.Targets[i])
	}
	return c
}

// ErrIllegalX is returned when a player announces a negative value for X (107.3a), which can't be paid (107.1b),
// or a value other than 0 for a spell or ability without X in its cost (107.3).
var ErrIllegalX = errors.New("illegal value for X")

// CastSpell has the player cast a card from their hand (601.2) with the choices they make for it.
func (g *Game) CastSpell(p PlayerID, id ObjectID, choices CastChoices) error {
	choices = choices.clone()
	return g.act(func(g *Game) error { return g.castSpell(p, id, choices) })
}

func (g *Game) castSpell(p PlayerID, id ObjectID, choices CastChoices) error {
	if err := g.checkInGame(p); err != nil {
		return fmt.Errorf("casting %s: %w", g.label(id), err)
	}
	if !g.hasPriority(p) {
		return fmt.Errorf("casting %s: %w", g.label(id), ErrNoPriority) // 117.1
	}
	if !g.canCastFrom(p, id, choices.Warp) {
		return fmt.Errorf("casting %s: %w", g.label(id), ErrNotInHand)
	}
	cost, err := g.checkCastable(p, id, 0, choices.X, choices.Warp)
	if err != nil {
		return fmt.Errorf("casting %s: %w", g.Name(id), err)
	}
	if choices, err = g.announce(id, g.spellAbility(id), choices, p); err != nil {
		return fmt.Errorf("casting %s: %w", g.Name(id), err)
	}
	if err = g.checkPaid(p, id, choices.Paid); err != nil {
		return fmt.Errorf("casting %s: %w", g.Name(id), err)
	}
	g.putOnStack(p, id, cost, choices)
	return nil
}

// checkCastable returns the total cost for player p to cast the object (601.2f): its mana cost plus the additional generic mana, and its additional cost (118.8),
// or why they can't cast it now: it's a land, it isn't the right time, X is illegal, or they can't pay the total cost, with the value x announced for X.
func (g *Game) checkCastable(p PlayerID, id ObjectID, additional, x int, warp bool) (Cost, error) {
	c := g.characteristics(id)
	if c.types.Has(CardTypeLand) {
		return Cost{}, ErrCantCastLand
	}
	if !c.types.Has(CardTypeInstant) && !c.keywords.Has(model.KeywordFlash) && !g.canActAtSorcerySpeed(p) {
		return Cost{}, ErrCantCastNow // 117.1a, 304.1, 702.8a
	}
	def := g.cards[g.objects[id].card].def
	cost := def.AdditionalCost
	if warp { // 118.9, 702.185a: the warp cost stands where the mana cost does
		if def.Warp == nil {
			return Cost{}, ErrNoWarp
		}
		cost.Mana = cost.Mana.Plus(def.Warp.Cost.Mana)
		cost.Life = Fixed(cost.Life.n + def.Warp.Cost.Life)
	} else {
		cost.Mana = cost.Mana.Plus(c.cost)
	}
	cost.Mana.Generic += additional
	// 601.2f: reductions come after increases, and only reduce generic mana, to 0 at the least. They apply to an alternative cost too (118.9d).
	v := g.view(id, p)
	less := 0
	for _, r := range def.Reductions {
		if r.If == nil || r.If(v) {
			less += r.Generic
		}
	}
	cost.Mana.Generic = max(cost.Mana.Generic-less, 0)
	if err := g.checkCost(p, id, cost, x); err != nil {
		return Cost{}, err
	}
	return cost, nil
}

// putOnStack moves the object player p casts to the top of the stack as their spell (601.2a), with the targets they chose (601.2c),
// and has them pay its total cost (601.2h), after which it becomes cast (601.2i); they then receive priority (117.3c).
func (g *Game) putOnStack(p PlayerID, id ObjectID, cost Cost, choices CastChoices) {
	spell := g.moveObject(id, zoneStack, p)
	g.setChoices(spell, choices.Modes, choices.Targets) // 601.2b-c
	g.objects[spell].x = choices.X                      // 107.3a
	g.objects[spell].warped = choices.Warp              // 702.185c
	g.objects[spell].paid = choices.Paid
	g.payCost(p, spell, cost, choices.X)
	if g.cards[g.objects[spell].card].def.SacrificeCost != nil {
		g.sacrifice(choices.Paid[0]) // 601.2h
	}
	g.players[p].cast++
	g.record(model.SpellCast{Spell: spell}) // 601.2i
	g.retainPriority()
}

// setChoices gives the spell or ability on the stack the modes chosen (601.2b, 603.3c) and makes the objects and players chosen its targets (601.2c, 603.3d),
// recording each object becoming a target as an event, once for an object chosen for several instances of the word "target".
func (g *Game) setChoices(id ObjectID, modes []int, targets [][]Target) {
	g.objects[id].modes, g.objects[id].targets = modes, targets
	all := slices.Concat(targets...)
	g.beginSimultaneous()
	for i, t := range all {
		if t.Object != 0 && !slices.ContainsFunc(all[:i], func(o Target) bool { return o.Object == t.Object }) {
			g.record(model.BecameTarget{Object: t.Object, Of: id})
		}
	}
	g.endSimultaneous()
}

// pay has player p pay the cost from their mana pool, which can pay it (118.3a): each symbol with mana of its own type, the generic part with the mana they choose.
// The object is what it is the cost of.
// TODO(#6): let the player choose which mana pays the generic part.
func (g *Game) pay(p PlayerID, id ObjectID, cost ManaCost) {
	pool := &g.players[p].pool
	for color, n := range cost.Symbols {
		pool[color] -= n
	}
	if cost.Generic == 0 {
		return
	}
	c := Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionPayMana}, Least: cost.Generic, Most: cost.Generic}
	for _, color := range [...]Color{ColorColorless, ColorWhite, ColorBlue, ColorBlack, ColorRed, ColorGreen} {
		c.Options = append(c.Options, slices.Repeat([]Option{{Kind: OptionKindMana, Color: color}}, pool[color])...)
	}
	for _, o := range g.choose(c) {
		pool[o.Color]--
	}
}

// resolveTop resolves the object on top of the stack (405.5, 608.1), then the active player receives priority (117.3b).
func (g *Game) resolveTop() {
	top := g.stack[len(g.stack)-1]
	ability := g.objects[top].ability
	if ability == nil {
		ability = g.spellAbility(top)
	}
	g.resolving = true
	switch {
	case g.isAbility(top):
		g.resolve(top, ability)
		g.removeObject(top) // 608.2n: an ability ceases to exist
	case g.characteristics(top).types.IsPermanent():
		warped := g.objects[top].warped
		perm := g.moveObject(top, zoneBattlefield, g.controller(top)) // 608.3a
		if warped {
			g.scheduleWarpExile(perm) // 702.185a
		}
	default:
		if ability != nil {
			g.resolve(top, ability)
		}
		g.moveObject(top, zoneGraveyard, g.owner(top)) // 608.2n
	}
	g.resolving = false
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
		if !abilities[i].Mana.exists() && abilities[i].Trigger.Kind == 0 && abilities[i].triggered == nil && !abilities[i].Activated {
			return &abilities[i]
		}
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
