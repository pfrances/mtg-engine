package activating

import (
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/pricing"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// ruleViews is what collecting the rules in force of one kind asks (613.11).
type ruleViews interface {
	View(source model.ObjectID, you model.PlayerID) model.View
}

// lazyReading is what reading an object as a scope sees it, once per object, asks (602.5, 602.2b).
type lazyReading interface {
	Lazy(id model.ObjectID) rules.LazyObject
}

// costDetermining is what determining the total cost of an activation asks (602.2b, 601.2f).
type costDetermining interface {
	ruleViews
	lazyReading
	CommanderIdentity(p model.PlayerID) (colors model.Colors, defined bool) // 903.4, 903.4f
}

// ruleBuilding is what collecting the rules in force about activating abilities from effects asks (602.5, 602.2b, 609.4b).
type ruleBuilding interface {
	ruleViews
	Active() model.PlayerID
}

// ruleFinding is what walking the rules in force and collecting those about activating abilities asks (602.5, 602.2b).
type ruleFinding interface {
	ruleBuilding
	RulesEffects() []rules.Effect
}

// RuleSet is what the rules in force say of the activations of one player now, which a call that asks about activating collects once, from its one walk of the rules,
// and then asks of each object: whether the player may activate its abilities (602.5), what it costs them (602.2b), and how they may pay it (609.4b).
// It lives on the caller's stack, and the call doesn't outlive the game's state it read.
type RuleSet struct {
	player       model.PlayerID
	prohibitions []rules.Rule[model.ActivationProhibition] // those whose filter covers the player's activation now: who they keep from activating and when, which doesn't depend on the permanent
	costs        []rules.Rule[model.ActivationCostEffect]
	spend        model.SpendAsThough // how the player may spend mana to pay for an activation (609.4b)
	asked        rules.LazyObject    // the object last asked about, as a scope reads it, which every question about it shares
}

// RulesFor returns the rules about activating abilities among the effects, for the activations of player p now.
func RulesFor(g ruleBuilding, effects []rules.Effect, p model.PlayerID) RuleSet {
	prohibitions := rules.Of[model.ActivationProhibition](g, effects)
	a := model.Activation{Player: p, Active: g.Active()}
	kept := prohibitions[:0]
	for i := range prohibitions {
		if r := &prohibitions[i]; r.Mod.Activations == nil || r.Mod.Activations(r.View, a) {
			kept = append(kept, *r)
		}
	}
	return RuleSet{player: p, prohibitions: kept, costs: rules.Of[model.ActivationCostEffect](g, effects), spend: rules.Spending(rules.Of[model.SpendMana](g, effects), p)}
}

// Allows reports whether the player may activate an ability of the source, a mana ability included (602.5, 605.3), which is a loyalty ability if loyalty says so (606.2):
// no prohibition that covers such an ability has the source in its scope.
// It says nothing of the timing (602.5d), nor of the restrictions on an ability's use, which [Restriction] does: 101.2 has the prohibition win where those allow.
func (r *RuleSet) Allows(g lazyReading, source model.ObjectID, loyalty bool) bool {
	obj := r.about(g, source)
	for i := range r.prohibitions {
		if p := &r.prohibitions[i]; (loyalty || !p.Mod.LoyaltyAbilities) && obj.CoveredBy(p.View, p.Scope) {
			return false
		}
	}
	return true
}

// Cost returns the total cost of activating the ability of the source with the value x announced for X (602.2b, 601.2f): its cost, with what the ability itself and the cost effects in force that
// cover the source add and take (Suppression Field, Training Grounds), in the order [pricing.Changes] says, X being generic mana while they apply,
// and with the life it counts counted: a cost that still has some to count can't be paid ([model.Cost.LifePerCommanderColor]).
// TODO(#158): this is asked for a [cardtext.ActivatedDef] only, so no effect changes a mana ability's cost: see [model.ActivationCostEffect].
func (r *RuleSet) Cost(g costDetermining, source model.ObjectID, a *cardtext.ActivatedDef, x int) model.Cost {
	var effects pricing.Changes
	obj := r.about(g, source)
	for i := range r.costs {
		if c := &r.costs[i]; obj.CoveredBy(c.View, c.Scope) {
			effects.Add(c.Mod.CostChange)
		}
	}
	effects.Add(r.ownChange(g, source, a))
	cost := a.Cost
	if cost.LifePerCommanderColor {
		if identity, ok := g.CommanderIdentity(r.player); ok {
			cost.Life += identity.Count()
			cost.LifePerCommanderColor = false
		}
	}
	if effects.None() {
		return cost
	}
	cost.Mana = pricing.LeavingX(effects.Apply(pricing.CountingX(cost.Mana, x)), x)
	return cost
}

// ownChange returns what the ability of the source says of its own cost (601.2f), nothing for most.
func (r *RuleSet) ownChange(g ruleViews, source model.ObjectID, a *cardtext.ActivatedDef) model.CostChange {
	if a.CostChange == nil {
		return model.CostChange{}
	}
	return a.CostChange(g.View(source, r.player))
}

// reductions returns the most generic mana the ability of the source itself, and the cost effects in force, whichever sources they cover, may take off its cost (601.2f).
func (r *RuleSet) reductions(g ruleViews, source model.ObjectID, a *cardtext.ActivatedDef) int {
	n := pricing.ReducedBy(r.ownChange(g, source, a))
	for _, c := range r.costs {
		n += pricing.ReducedBy(c.Mod.CostChange)
	}
	return n
}

// about returns the source as a scope reads it, built once for as long as the questions are about it.
func (r *RuleSet) about(g lazyReading, source model.ObjectID) *rules.LazyObject {
	if !r.asked.Is(source) {
		r.asked = g.Lazy(source)
	}
	return &r.asked
}

// Payable returns the cost of an activation of an ability of the source as the player pays it (601.2h, 602.2b): with the mana the rules in force about them let them spend (609.4b), Chromatic Orrery's.
// engine.Game.Actions, [Options] and [Activate] all read it, so an activation listed as payable is one the player can pay.
func (r *RuleSet) Payable(c model.Cost, source model.ObjectID) payment.Payment {
	return payment.Of(c, r.spend).For(model.ManaUse{Source: source}) // 106.6
}

// Allowance returns whether player p may activate a mana ability of an object now, as [RuleSet.Allows] says, for a caller that has no walk of the rules in force
// of its own: it makes the one, and each question reads the rules it collected (602.5, 605.3).
func Allowance(g interface {
	ruleFinding
	lazyReading
}, p model.PlayerID) func(model.ObjectID) bool {
	activations := RulesFor(g, g.RulesEffects(), p)
	return func(source model.ObjectID) bool { return activations.Allows(g, source, false) } // mana abilities, which no loyalty ability is (606.2)
}
