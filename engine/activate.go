package engine

import (
	"errors"
	"fmt"
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Cost is a cost (118.1): an activation cost (602.1a), a spell's additional cost (118.8) or total cost (601.2f), or a cost an effect asks for as it resolves (118.12a).
// Its zero value is {0}, a cost paid by doing nothing (118.5). [cardtext.Cost] documents its fields and HasX.
type Cost = cardtext.Cost

// ErrNoActivatedAbility is returned when a player activates an ability of a permanent that isn't an activated ability it has (602.1),
// or that is a mana ability, which doesn't use the stack and which [Game.TapForMana] activates instead (605.3a-b).
var ErrNoActivatedAbility = errors.New("permanent has no such activated ability")

// ErrNotEnoughLife is returned when a player activates an ability or casts a spell whose cost has them pay more life than their life total (119.4),
// or any life when a rule in force says they can't lose life (119.8).
var ErrNotEnoughLife = errors.New("not enough life to pay the cost")

// ErrNotEnoughCounters is returned when a player activates an ability whose cost removes more counters than the permanent has,
// or than there are among the permanents the cost names (118.3).
var ErrNotEnoughCounters = errors.New("not enough counters to pay the cost")

// ErrCantPutCounters is returned when a player activates an ability whose cost puts counters on its permanent, none of which a rule in force lets be put (614.17b, 601.2h).
var ErrCantPutCounters = errors.New("a rule in force keeps the counters the cost puts from being put")

// ErrCantActivateNow is returned when a player activates an ability that reads "Activate only as a sorcery" outside a main phase of their turn
// or while the stack isn't empty (602.5d).
var ErrCantActivateNow = errors.New("can't activate this ability now")

// ErrCantActivate is returned when a player activates an ability, a mana ability included, that a rule in force prohibits (602.5, 605.3, 101.2).
var ErrCantActivate = errors.New("a rule in force prohibits activating the ability")

// ActivateAbility has player p activate the activated ability of the index, among the abilities of a permanent they control (602.2), with the choices they make for it,
// its modes, the value of X and its targets (601.2b-c, 602.2b), announced before its total cost is determined (601.2f): the ability goes on the stack as an object that isn't a card (602.2a),
// they pay its cost (601.2h), and they receive priority again (117.3c).
// An illegal activation is undone (602.2, 734): the game is as it was before.
func (g *Game) ActivateAbility(p PlayerID, id ObjectID, ability int, choices CastChoices) error {
	choices = choices.clone()
	return g.act(func(g *Game) error { return g.activateAbility(p, id, ability, choices) })
}

func (g *Game) activateAbility(p PlayerID, id ObjectID, ability int, choices CastChoices) error {
	if err := g.checkInGame(p); err != nil {
		return fmt.Errorf("activating an ability of %s: %w", g.targeting.label((*targetingPort)(g), id), err)
	}
	if !g.turn.HasPriority((*turnPort)(g), p) {
		return fmt.Errorf("activating an ability of %s: %w", g.targeting.label((*targetingPort)(g), id), ErrNoPriority) // 602.2, 117.1b
	}
	if g.permanentControlledBy(p, id) == nil {
		return fmt.Errorf("activating an ability of %s: %w", g.targeting.label((*targetingPort)(g), id), ErrNoSuchPermanent)
	}
	a := activatedAt(g.characteristics(id), ability)
	if a == nil { // 602.1, 605.3b
		return fmt.Errorf("activating ability %d of %s: %w", ability, g.Name(id), ErrNoActivatedAbility)
	}
	if !g.canActivateNow(p, id, a) {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), ErrCantActivateNow) // 602.5d, 606.3
	}
	var buf [32]rules.Effect
	activations := g.activationRules(g.rulesEffectsInto(buf[:0]), p) // the one walk of the rules in force the call makes
	if !activations.allows(id) {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), ErrCantActivate) // 602.5, 101.2: the timing allows it and a rule prohibits it
	}
	if !legalX(a.Cost, choices.X) {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), ErrIllegalX) // 601.2b, 107.1b, 107.3
	}
	choices, err := g.targeting.announce((*targetingPort)(g), id, a, choices, p)
	if err != nil {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), err) // 602.2b, 601.2b-c
	}
	if err := g.costs.checkNamed((*costsPort)(g), p, id, a.Cost, choices.Paid); err != nil {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), err) // 602.2b, 118.3
	}
	// 601.2f: the total cost, determined once the modes, X and targets are announced, is the activation cost with what the rules in force add and take.
	// Its Phyrexian mana symbols are announced with them (601.2b).
	cost := activations.payable(activations.cost(id, a, choices.X)) // 609.4b: how they may spend mana to pay it
	if err := g.mana.checkAffordable((*costsPort)(g), p, id, cost, choices.X); err != nil {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), err) // 601.2g-h
	}
	cost = g.costs.announceCounters((*costsPort)(g), p, id, cost) // the counters it removes are named as the ability is activated (602.2b)
	cost, err = g.mana.payWithManaAbilities((*costsPort)(g), p, id, cost, choices.X, false)
	if err != nil {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), err) // 601.2g-h
	}
	g.activate(p, id, a, cost, choices)
	return nil
}

// activationRules is what the rules in force say of the activations of one player now, which a call that asks about activating collects once, from its one walk of the rules
// ([Game.rulesEffectsInto]), and then asks of each permanent: whether the player may activate its abilities (602.5), what it costs them (602.2b), and how they may pay it (609.4b).
// It lives on the caller's stack, and the call doesn't outlive the game's state it read.
type activationRules struct {
	g       *Game
	prohibs []rules.Rule[model.ActivationProhibition] // those whose filter covers the player's activation now: who they keep from activating and when, which doesn't depend on the permanent
	costs   []rules.Rule[model.ActivationCostEffect]
	spend   model.SpendAsThough // how the player may spend mana to pay for an activation (609.4b)
	asked   rules.LazyObject    // the permanent last asked about, as a scope reads it, which every question about it shares
}

// activationRules returns the rules about activating abilities among the effects, for the activations of player p now.
func (g *Game) activationRules(effects []rules.Effect, p PlayerID) activationRules {
	prohibs := rules.Of[model.ActivationProhibition]((*rulesPort)(g), effects)
	a := model.Activation{Player: p, Active: g.turn.Active()}
	kept := prohibs[:0]
	for i := range prohibs {
		if r := &prohibs[i]; r.Mod.Activations == nil || r.Mod.Activations(r.View, a) {
			kept = append(kept, *r)
		}
	}
	return activationRules{g: g, prohibs: kept, costs: rules.Of[model.ActivationCostEffect]((*rulesPort)(g), effects), spend: spending(rules.Of[model.SpendMana]((*rulesPort)(g), effects), p)}
}

// activationRulesNow is [Game.activationRules] for a caller that has no walk of the rules in force of its own: it makes the one.
func (g *Game) activationRulesNow(p PlayerID) activationRules {
	var buf [32]rules.Effect
	return g.activationRules(g.rulesEffectsInto(buf[:0]), p)
}

// about returns the source as a scope reads it, built once for as long as the questions are about it.
func (r *activationRules) about(source ObjectID) *rules.LazyObject {
	if !r.asked.Is(source) {
		r.asked = r.g.lazyObject(source)
	}
	return &r.asked
}

// allows reports whether the player may activate an ability of the source, a mana ability included (602.5, 605.3): no prohibition has the source in its scope.
// It says nothing of the timing (602.5d), which [Game.canActivateNow] does: 101.2 has the prohibition win where the timing allows.
func (r *activationRules) allows(source ObjectID) bool {
	obj := r.about(source)
	for i := range r.prohibs {
		if p := &r.prohibs[i]; obj.CoveredBy(p.View, p.Scope) {
			return false
		}
	}
	return true
}

// cost returns the total cost of activating the ability of the source with the value x announced for X (602.2b, 601.2f): its cost, with what the cost effects in force that
// cover the source add and take (Suppression Field, Training Grounds), in the order [costEffects] says, X being generic mana while they apply.
// TODO(#158): a mana ability's cost has no mana until then, so no effect changes it, and this is asked for a [cardtext.ActivatedDef] only.
func (r *activationRules) cost(source ObjectID, a *cardtext.ActivatedDef, x int) Cost {
	var effects costEffects
	obj := r.about(source)
	for i := range r.costs {
		if c := &r.costs[i]; obj.CoveredBy(c.View, c.Scope) {
			effects.add(c.Mod.CostChange)
		}
	}
	if effects.none() {
		return a.Cost
	}
	cost := a.Cost
	cost.Mana = leavingX(effects.apply(countingX(cost.Mana, x)), x)
	return cost
}

// payable returns the cost of an activation as the player pays it (601.2h, 602.2b): with the mana the rules in force about them let them spend (609.4b), Chromatic Orrery's.
// [Game.Actions] and [Game.ActivateAbility] both read it, so an activation listed as payable is one the player can pay.
func (r *activationRules) payable(c Cost) payment { return paying(c, r.spend) }

// activatedAt returns the activated ability, not a mana ability, that is the one of the index among the abilities of an object with the characteristics (602.1, 605.3b);
// nil if that one isn't, or there is none. The index is valid as long as the abilities are the same, within one decision.
func activatedAt(c layers.Characteristics, i int) *cardtext.ActivatedDef {
	if i < 0 || i >= len(c.Abilities) {
		return nil
	}
	a, _ := c.Abilities[i].Def.(*cardtext.ActivatedDef)
	return a
}

// activate puts the ability of the permanent player p activates on the stack (602.2a), with the targets they chose (601.2c), and has them pay its cost (601.2h);
// they then receive priority again (117.3c). The permanent is its source, which has it, granted or not (113.7).
func (g *Game) activate(p PlayerID, source ObjectID, a *cardtext.ActivatedDef, cost payment, choices CastChoices) {
	id := g.zoneChanges.putAbility((*zoneChangesPort)(g), source, a, p)
	if a.Loyalty {
		g.objects.SetLoyaltyActivatedTurn(source, g.turn.Number()) // 606.3
	}
	g.setChoices(id, choices.Modes, choices.Targets)
	g.objects.SetX(id, choices.X) // 107.3a
	g.objects.SetPaid(id, choices.Paid)
	if a.Cost.TapUntapped != nil {
		for _, tapped := range choices.Paid {
			g.zoneChanges.setTapped((*zoneChangesPort)(g), tapped, true) // 118.3: tapped as the cost is paid, with the rest of it
		}
	}
	g.costs.payCost((*costsPort)(g), p, source, cost, choices.X)
	if a.Cost.SacrificeN.N > 0 {
		g.costs.sacrificeAsCost((*costsPort)(g), choices.Paid...)
	}
	g.turn.RetainPriority((*turnPort)(g))
}

// canActivateNow reports whether the timing lets player p activate the ability of the permanent: a sorcery-speed ability, only in a main phase of their turn with the stack empty (602.5d),
// and a loyalty ability too only if none of that permanent's loyalty abilities has been activated this turn (606.3).
func (g *Game) canActivateNow(p PlayerID, id ObjectID, a *cardtext.ActivatedDef) bool {
	if (a.SorcerySpeed || a.Loyalty) && !g.turn.CanActAtSorcerySpeed((*turnPort)(g), p) {
		return false
	}
	return !a.Loyalty || g.objects.Object(id).LoyaltyActivatedTurn() != g.turn.Number()
}

// legalX reports whether x is a value that can be announced for X in the cost (107.3a): not negative (107.1b), and 0 for a cost without X (107.3).
func legalX(c Cost, x int) bool { return x >= 0 && (x == 0 || c.HasX()) }

// hasEach reports whether the available options include every one of the wanted, each as many times as it is wanted.
func hasEach(available, wanted []Option) bool {
	left := slices.Clone(available)
	for _, w := range wanted {
		i := slices.Index(left, w)
		if i < 0 {
			return false
		}
		left = slices.Delete(left, i, i+1)
	}
	return true
}
