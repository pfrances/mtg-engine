package engine

import (
	"errors"
	"fmt"
	"iter"
	"math"
	"slices"

	"mtg-engine/model"
)

// Cost is the activation cost of an activated ability (602.1a), everything before the colon, or the additional cost of a spell (118.8);
// its zero value is {0}, a cost paid by doing nothing (118.5). [Game.checkCost] and [Game.payCost] check and pay both, but for what the cost has its controller name,
// which [Game.canAfford] and [Game.checkNamed] check, a spell's additional cost sacrificing one permanent as "Sacrifice N [filter]" does (SacrificeN), or choosing one (Choose).
type Cost struct {
	// Mana is the mana in the cost, such as {4}; X is the value its controller announces (107.3a).
	Mana model.ManaCost
	// Tap reports whether the cost has the tap symbol {T}: tapping the permanent whose ability it is (107.5).
	Tap bool
	// SacrificeSelf reports whether the cost has its controller sacrifice the permanent whose ability it is: "Sacrifice [this]" (701.21a).
	SacrificeSelf bool
	// Life is the life the cost has its controller pay (119.4): a fixed number, [Fixed], or X, [ValueOfX], the value they announce (601.2b, 107.3a).
	Life Amount
	// TapUntapped is "Tap an untapped [filter] you control" (118.3): the permanent its controller names as they activate the ability, which isn't the one whose ability it is
	// unless the filter allows it, and whose summoning sickness doesn't matter (302.6). nil for none.
	TapUntapped *model.ObjectFilter
	// RemoveCounters is the counters the cost has its controller remove from the permanent whose ability it is: "Remove N [kind] counters from [this]".
	RemoveCounters model.CounterCost
	// PutCounters is the counters the cost has its controller put on the permanent whose ability it is: "Put N [kind] counters on [this]", which the replacement effects of counters put apply to (122.6), and which can't be paid if a rule in force lets none be put (614.17b).
	PutCounters model.CounterCost
	// SacrificeN is "Sacrifice N [filter]" (701.21a): the permanents its controller names as they activate the ability, which are sacrificed as they pay. The zero value is none.
	SacrificeN model.SacrificeCost
	// RemoveCountersAmong is "Remove N counters from among [filter]": the counters its controller names as they activate the ability, from the permanents that match.
	RemoveCountersAmong model.CountersAmongCost
	// Choose is, for the additional cost of a spell, "choose a [filter]" (118.8, [model.Cost.Choose]): the one permanent or card in exile its caster names, which isn't sacrificed. nil for none.
	// [Game.canAfford] checks that there is one, and [Game.checkPaid] that the one named is legal; nothing pays it, there being nothing to pay.
	Choose *model.ObjectFilter

	// removed is the counters the cost has its controller remove from among the permanents, as they named them (602.2b): one option of [OptionKindCounter] each.
	removed []Option
	// phyrexianLife is the life the cost has its controller pay for the Phyrexian mana symbols they announced paying with life (601.2b, 107.4f).
	phyrexianLife int
	// spend is how its controller may spend mana to pay it (609.4b), which [Cost.spentAsThough] sets.
	spend model.SpendAsThough
}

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
		return fmt.Errorf("activating an ability of %s: %w", g.label(id), err)
	}
	if !g.hasPriority(p) {
		return fmt.Errorf("activating an ability of %s: %w", g.label(id), ErrNoPriority) // 602.2, 117.1b
	}
	if g.permanentControlledBy(p, id) == nil {
		return fmt.Errorf("activating an ability of %s: %w", g.label(id), ErrNoSuchPermanent)
	}
	a := activatedAt(g.characteristics(id), ability)
	if a == nil { // 602.1, 605.3b
		return fmt.Errorf("activating ability %d of %s: %w", ability, g.Name(id), ErrNoActivatedAbility)
	}
	if !g.canActivateNow(p, id, a) {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), ErrCantActivateNow) // 602.5d, 606.3
	}
	var buf [32]rulesEffect
	rules := g.activationRules(g.rulesEffectsInto(buf[:0]), p) // the one walk of the rules in force the call makes
	if !rules.allows(id) {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), ErrCantActivate) // 602.5, 101.2: the timing allows it and a rule prohibits it
	}
	if !legalX(a.cost, choices.X) {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), ErrIllegalX) // 601.2b, 107.1b, 107.3
	}
	choices, err := g.announce(id, a, choices, p)
	if err != nil {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), err) // 602.2b, 601.2b-c
	}
	if err := g.checkNamed(p, id, a.cost, choices.Paid); err != nil {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), err) // 602.2b, 118.3
	}
	// 601.2f: the total cost, determined once the modes, X and targets are announced, is the activation cost with what the rules in force add and take.
	// Its Phyrexian mana symbols are announced with them (601.2b).
	cost := rules.payable(rules.cost(id, a, choices.X)) // 609.4b: how they may spend mana to pay it
	if err := g.checkAffordable(p, id, cost, choices.X); err != nil {
		return fmt.Errorf("activating an ability of %s: %w", g.Name(id), err) // 601.2g-h
	}
	cost = g.announceCounters(p, id, cost) // the counters it removes are named as the ability is activated (602.2b)
	cost, err = g.payWithManaAbilities(p, id, cost, choices.X, false)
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
	prohibs []rule[model.ActivationProhibition] // those whose filter covers the player's activation now: who they keep from activating and when, which doesn't depend on the permanent
	costs   []rule[model.ActivationCostEffect]
	spend   model.SpendAsThough // how the player may spend mana to pay for an activation (609.4b)
	asked   lazyObject          // the permanent last asked about, as a scope reads it, which every question about it shares
}

// activationRules returns the rules about activating abilities among the effects, for the activations of player p now.
func (g *Game) activationRules(effects []rulesEffect, p PlayerID) activationRules {
	prohibs := rulesOf[model.ActivationProhibition](g, effects)
	a := model.Activation{Player: p, Active: g.active}
	kept := prohibs[:0]
	for i := range prohibs {
		if r := &prohibs[i]; r.mod.Activations == nil || r.mod.Activations(&r.view, a) {
			kept = append(kept, *r)
		}
	}
	return activationRules{g: g, prohibs: kept, costs: rulesOf[model.ActivationCostEffect](g, effects), spend: spending(rulesOf[model.SpendMana](g, effects), p)}
}

// activationRulesNow is [Game.activationRules] for a caller that has no walk of the rules in force of its own: it makes the one.
func (g *Game) activationRulesNow(p PlayerID) activationRules {
	var buf [32]rulesEffect
	return g.activationRules(g.rulesEffectsInto(buf[:0]), p)
}

// about returns the source as a scope reads it, built once for as long as the questions are about it.
func (r *activationRules) about(source ObjectID) *lazyObject {
	if r.asked.g == nil || r.asked.id != source {
		r.asked = r.g.lazyObject(source)
	}
	return &r.asked
}

// allows reports whether the player may activate an ability of the source, a mana ability included (602.5, 605.3): no prohibition has the source in its scope.
// It says nothing of the timing (602.5d), which [Game.canActivateNow] does: 101.2 has the prohibition win where the timing allows.
func (r *activationRules) allows(source ObjectID) bool {
	obj := r.about(source)
	for i := range r.prohibs {
		if p := &r.prohibs[i]; obj.covers(&p.view, p.scope) {
			return false
		}
	}
	return true
}

// cost returns the total cost of activating the ability of the source with the value x announced for X (602.2b, 601.2f): its cost, with what the cost effects in force that
// cover the source add and take (Suppression Field, Training Grounds), in the order [costEffects] says, X being generic mana while they apply.
// TODO(#158): a mana ability's cost has no mana until then, so no effect changes it, and this is asked for an [activatedDef] only.
func (r *activationRules) cost(source ObjectID, a *activatedDef, x int) Cost {
	var effects costEffects
	obj := r.about(source)
	for i := range r.costs {
		if c := &r.costs[i]; obj.covers(&c.view, c.scope) {
			effects.add(c.mod.CostChange)
		}
	}
	if effects.none() {
		return a.cost
	}
	cost := a.cost
	cost.Mana = leavingX(effects.apply(countingX(cost.Mana, x)), x)
	return cost
}

// payable returns the cost of an activation as the player pays it (601.2h, 602.2b): with the mana the rules in force about them let them spend (609.4b), Chromatic Orrery's.
// [Game.Actions] and [Game.ActivateAbility] both read it, so an activation listed as payable is one the player can pay.
func (r *activationRules) payable(c Cost) Cost { return c.spentAsThough(r.spend) }

// activatedAt returns the activated ability, not a mana ability, that is the one of the index among the abilities of an object with the characteristics (602.1, 605.3b);
// nil if that one isn't, or there is none. The index is valid as long as the abilities are the same, within one decision.
func activatedAt(c characteristics, i int) *activatedDef {
	if i < 0 || i >= len(c.abilities) {
		return nil
	}
	a, _ := c.abilities[i].def.(*activatedDef)
	return a
}

// activate puts the ability of the permanent player p activates on the stack (602.2a), with the targets they chose (601.2c), and has them pay its cost (601.2h);
// they then receive priority again (117.3c). The permanent is its source, which has it, granted or not (113.7).
func (g *Game) activate(p PlayerID, source ObjectID, a *activatedDef, cost Cost, choices CastChoices) {
	id := g.putAbility(source, a, p)
	if a.loyalty {
		g.objects[source].loyaltyActivatedTurn = g.turn // 606.3
	}
	g.setChoices(id, choices.Modes, choices.Targets)
	g.objects[id].x = choices.X // 107.3a
	g.objects[id].paid = choices.Paid
	if a.cost.TapUntapped != nil {
		for _, tapped := range choices.Paid {
			g.setTapped(tapped, true) // 118.3: tapped as the cost is paid, with the rest of it
		}
	}
	g.payCost(p, source, cost, choices.X)
	if a.cost.SacrificeN.N > 0 {
		g.sacrificeAsCost(choices.Paid...)
	}
	g.retainPriority()
}

// canActivateNow reports whether the timing lets player p activate the ability of the permanent: a sorcery-speed ability, only in a main phase of their turn with the stack empty (602.5d),
// and a loyalty ability too only if none of that permanent's loyalty abilities has been activated this turn (606.3).
func (g *Game) canActivateNow(p PlayerID, id ObjectID, a *activatedDef) bool {
	if (a.sorcerySpeed || a.loyalty) && !g.canActAtSorcerySpeed(p) {
		return false
	}
	return !a.loyalty || g.objects[id].loyaltyActivatedTurn != g.turn
}

// tapCandidates returns the untapped permanents player p controls that match what the cost has them tap (118.3), for the ability of the source; none for a cost that taps none.
func (g *Game) tapCandidates(p PlayerID, source ObjectID, c Cost) []ObjectID {
	if c.TapUntapped == nil {
		return nil
	}
	return g.view(source, p).matching(slices.DeleteFunc(g.permanentsControlledBy(p), func(id ObjectID) bool { return g.objects[id].tapped }), c.TapUntapped)
}

// sacrificeCandidates returns the permanents player p controls that match what the cost has them sacrifice (701.21a), for the ability of the source; none for a cost that sacrifices none.
func (g *Game) sacrificeCandidates(p PlayerID, source ObjectID, c Cost) []ObjectID {
	return slices.Collect(g.sacrificable(p, source, c))
}

// sacrificable yields the permanents player p controls that match what the cost has them sacrifice (701.21a), for the ability of the source; none for a cost that sacrifices none.
// It is a sequence so that [Game.canAfford], which needs only some of them, builds no slice of them.
func (g *Game) sacrificable(p PlayerID, source ObjectID, c Cost) iter.Seq[ObjectID] {
	return func(yield func(ObjectID) bool) {
		if c.SacrificeN.N == 0 {
			return
		}
		v := g.viewValue(source, p)
		for _, id := range g.battlefield {
			if g.controller(id) == p && v.matches(c.SacrificeN.Filter, id) && !yield(id) {
				return
			}
		}
	}
}

// checkNamed returns why what player p names as the cost of the source's ability, in paid, isn't legal, if it isn't (ErrIllegalPaid): one untapped permanent they control that
// matches, for a cost that has them tap one, as many different permanents they control that match as the cost has them sacrifice, and nothing for another cost.
func (g *Game) checkNamed(p PlayerID, source ObjectID, c Cost, paid []ObjectID) error {
	switch {
	case c.TapUntapped != nil:
		if len(paid) != 1 || !slices.Contains(g.tapCandidates(p, source, c), paid[0]) {
			return ErrIllegalPaid
		}
	case c.SacrificeN.N > 0:
		candidates := g.sacrificeCandidates(p, source, c)
		distinct := len(slices.Compact(slices.Sorted(slices.Values(paid)))) == len(paid)
		if len(paid) != c.SacrificeN.N || !distinct || slices.ContainsFunc(paid, func(id ObjectID) bool { return !slices.Contains(candidates, id) }) {
			return ErrIllegalPaid
		}
	case len(paid) != 0:
		return ErrIllegalPaid
	}
	return nil
}

// HasX reports whether the cost has X in it, whose value its controller announces (107.3a): {X} in its mana, or X life to pay.
func (c Cost) HasX() bool { return c.Mana.X > 0 || c.Life.kind == amountX }

// legalX reports whether x is a value that can be announced for X in the cost (107.3a): not negative (107.1b), and 0 for a cost without X (107.3).
func legalX(c Cost, x int) bool { return x >= 0 && (x == 0 || c.HasX()) }

// paysLife reports whether the cost may have its controller pay life, with the value x announced for X (119.4): life to pay, or a Phyrexian mana symbol, which 2 life may pay (107.4f).
func (c Cost) paysLife(x int) bool { return c.life(x) > 0 || c.Mana.Phyrexian != (Mana{}) }

// life returns the life the cost has its controller pay, with the value x announced for X (119.4).
func (c Cost) life(x int) int {
	if c.Life.kind == amountX {
		return x + c.phyrexianLife
	}
	return c.Life.n + c.phyrexianLife
}

// checkCost returns why player p can't pay the cost, with the value x announced for X, if they can't (601.2h: unpayable costs can't be paid):
// X is illegal (107.1b, 107.3), or a part of it can't be paid. The object is what it is the cost of: the permanent whose activated ability it is, or the spell.
// The mana is paid from their pool and the mana abilities of the sources, which the game would activate for them (601.2g): none once they have activated those they chose.
func (g *Game) checkCost(p PlayerID, id ObjectID, c Cost, x int, sources []manaSource) error {
	if !legalX(c, x) {
		return ErrIllegalX // 107.1b, 107.3
	}
	if c.Tap {
		if err := g.checkTap(id); err != nil {
			return err // 107.5, 302.6, 602.5a
		}
	}
	pool := g.players[p].pool
	if !canPayPhyrexian(pool, c, x, math.MaxInt, sources) { // with life enough to pay it all
		return ErrNotEnoughMana // 118.3
	}
	if c.paysLife(x) && !canPayPhyrexian(pool, c, x, g.payableLife(p), sources) {
		return ErrNotEnoughLife // 119.4, 119.8, 107.4f
	}
	if rc := c.RemoveCounters; rc.N > 0 && g.objects[id].counters.Of(rc.Kind) < rc.N {
		return ErrNotEnoughCounters // 118.3
	}
	if pc := c.PutCounters; pc.N > 0 && g.puttable(model.ProposedCounters{Putter: p, Object: id, Counters: model.CountersOf(pc.Kind, pc.N)}).IsZero() {
		return ErrCantPutCounters // 614.17b, 601.2h: counters no rule lets be put can't be put as a cost
	}
	if ra := c.RemoveCountersAmong; ra.N > 0 {
		available := g.countersAmong(p, id, ra)
		if len(available) < ra.N {
			return ErrNotEnoughCounters // 118.3
		}
		if !hasEach(available, c.removed) {
			return ErrNotEnoughCounters // 601.2h: a counter it named is gone, with its permanent or otherwise
		}
	}
	return nil
}

// countersAmong returns the counters on the permanents that match what the cost has player p remove them from, for the ability of the source (118.3), one option for each counter
// that is on them, which is every counter they could name.
func (g *Game) countersAmong(p PlayerID, source ObjectID, c model.CountersAmongCost) []Option {
	return g.counterOptions(g.view(source, p).matching(g.battlefield, c.Filter)...)
}

// counterOptions returns one option of [OptionKindCounter] for each counter on the objects.
func (g *Game) counterOptions(ids ...ObjectID) []Option {
	var options []Option
	for _, id := range ids {
		for kind, n := range g.objects[id].counters.All() {
			for range n {
				options = append(options, Option{Kind: OptionKindCounter, Object: id, Counter: kind})
			}
		}
	}
	return options
}

// removeChosenCounters removes the counters of the options, one each, all at once (122.1, 603.10a).
func (g *Game) removeChosenCounters(options []Option) {
	g.beginSimultaneous()
	for _, o := range options {
		g.removeCounters(o.Object, o.Counter, 1)
	}
	g.endSimultaneous()
}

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

// announceCounters has player p name the counters the cost removes from among the permanents (602.2b, 601.2b): it returns the cost with them. If there are fewer than the cost
// has them remove, it is returned as it is, which [Game.checkCost] refuses (118.3).
func (g *Game) announceCounters(p PlayerID, id ObjectID, c Cost) Cost {
	ra := c.RemoveCountersAmong
	if ra.N == 0 {
		return c
	}
	options := g.countersAmong(p, id, ra)
	if len(options) < ra.N {
		return c
	}
	c.removed = g.choose(Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionRemoveCounters}, Options: options, Least: ra.N, Most: ra.N})
	return c
}

// payCost has player p pay the cost, which [Game.checkCost] says they can, with the value x announced for X (601.2h).
// The object is what it is the cost of: the permanent whose activated ability it is, or the spell.
func (g *Game) payCost(p PlayerID, id ObjectID, c Cost, x int) {
	g.pay(p, id, c.Mana.WithX(x))
	if c.Tap {
		g.setTapped(id, true)
	}
	g.loseLife(p, c.life(x)) // 119.4: paying life is losing it
	if rc := c.RemoveCounters; rc.N > 0 {
		g.removeCounters(id, rc.Kind, rc.N)
	}
	if pc := c.PutCounters; pc.N > 0 {
		g.putCountersOn(p, id, model.CountersOf(pc.Kind, pc.N)) // 606.4: its controller puts them
	}
	g.removeChosenCounters(c.removed)
	if c.SacrificeSelf {
		g.sacrificeAsCost(id)
	}
}

// sacrificeAsCost has the permanents sacrificed all at once as a cost is paid (701.21a, 601.2h): the one path of "Sacrifice [this]", of a mana ability's, and of "Sacrifice N [filter]".
func (g *Game) sacrificeAsCost(ids ...ObjectID) {
	g.beginSimultaneous()
	for _, id := range ids {
		g.sacrifice(id)
	}
	g.endSimultaneous()
}

// sacrificeEach has each of the players sacrifice n permanents they control that match for them (701.21a), as they choose:
// each one chooses in APNAP order (101.4), then all the permanents chosen are sacrificed at once.
// A player who controls fewer such permanents sacrifices each of them.
func (g *Game) sacrificeEach(players []PlayerID, matches func(PlayerID, ObjectID) bool, n int, resolving ObjectID) []model.LeftZone {
	var chosen []ObjectID
	for _, p := range g.apnap(players) {
		var candidates []ObjectID
		for _, id := range g.permanentsControlledBy(p) {
			if matches(p, id) {
				candidates = append(candidates, id)
			}
		}
		chosen = append(chosen, g.chooseToSacrifice(p, candidates, n, resolving)...)
	}
	ms := make([]zoneMove, len(chosen))
	for i, id := range chosen {
		ms[i] = sacrificing(id)
	}
	return g.moveAll(ms)
}

// chooseToSacrifice returns the n permanents among the candidates player p chooses to sacrifice as the spell or ability resolving directs, or every candidate if there are no more than n.
func (g *Game) chooseToSacrifice(p PlayerID, candidates []ObjectID, n int, resolving ObjectID) []ObjectID {
	n = min(n, len(candidates))
	var chosen []ObjectID
	for _, o := range g.choose(Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: model.ActionSacrifice}, Options: objectOptions(candidates), Least: n, Most: n}) {
		chosen = append(chosen, o.Object)
	}
	return chosen
}

// sacrifice has the controller of the permanent sacrifice it, moving it from the battlefield to its owner's graveyard (701.21a), and returns what happened:
// a replacement may put it elsewhere (614.1a). It isn't destroyed.
func (g *Game) sacrifice(id ObjectID) model.LeftZone { return g.move(sacrificing(id)) }

// sacrificing returns the move that sacrifices the permanent ([Game.sacrifice]).
func sacrificing(id ObjectID) zoneMove {
	return zoneMove{id: id, enters: objectState{zone: zoneGraveyard}}
}
