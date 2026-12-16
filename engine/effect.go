package engine

import (
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Amount is a number a cost uses (107.1), worked out as the cost is paid; its zero value is the number 0.
type Amount = cardtext.Amount

// Fixed returns the amount n, the same each time.
func Fixed(n int) Amount { return cardtext.Fixed(n) }

// ValueOfX returns the value announced for X (107.3a).
func ValueOfX() Amount { return cardtext.ValueOfX() }

// resolve has the spell or ability on the stack, unless the condition of its intervening "if" clause no longer holds (608.2a), follow the instructions of the ability, in order (608.2c), for its controller (109.5).
// A spell or ability with targets, every one of them now illegal, doesn't resolve (608.2b);
// a target that has left the zone it was in is now another object, if any (400.7), so is illegal.
// It returns whether the spell or ability resolved: what happens as a spell resolves, the exile of an Adventure (716.3d), doesn't happen otherwise.
func (g *Game) resolve(id ObjectID, ability objects.OnStack) bool {
	v := g.viewOf(id)
	o := g.objects.Object(id)
	if t := o.Triggering(); t != nil && !t.If(g.viewOf(id)) {
		return false // 608.2a, 603.4
	}
	legal, resolves := g.legalTargets(id, ability, v)
	if !resolves {
		return false
	}
	effect := ability.Effect()
	if o.Triggering() != nil {
		effect = o.Triggering().Effect()
	}
	if effect != nil {
		r := &resolution{view: *v, object: id}
		defer r.end()
		effect.Resolve(r, o.Cast().Modes, legal)
	}
	return true
}

// legalTargets returns the targets of the spell or ability on the stack that are still legal, for each instance of the word "target", as it begins to resolve (608.2b);
// resolves is false if it has targets and none is.
func (g *Game) legalTargets(id ObjectID, ability objects.OnStack, v *view) (legal [][]Target, resolves bool) {
	o := g.objects.Object(id)
	instances := targetInstances(ability.Announcement(o.Triggering()), o.Cast().Modes)
	legal = make([][]Target, len(o.Cast().Targets))
	chosen, left := 0, 0
	for i, targets := range o.Cast().Targets {
		for _, t := range targets {
			if g.targeting.isLegalTarget((*targetingPort)(g), instances[i], t, (*targetingView)(v), id) {
				legal[i] = append(legal[i], t)
			}
		}
		chosen += len(targets)
		left += len(legal[i])
	}
	return legal, chosen == 0 || left > 0
}

// canBeCountered reports whether the object is a spell or ability (701.6a) that can be countered: it doesn't have "This spell can't be countered" (113.6g),
// and, for a spell, no rule in force has it in its scope, Destiny Spinner's "Creature and enchantment spells you control can't be countered" (101.2: the "can't" wins).
// Such a rule is about spells (701.6a), which an ability on the stack isn't, whatever its scope's filter matches, so it reads the rules in force only for a spell without the restriction.
func (g *Game) canBeCountered(id ObjectID) bool {
	if g.objects.Object(id).Zone != zoneStack || g.characteristics(id).Restrictions.Has(model.RestrictionCantBeCountered) {
		return false
	}
	if g.objects.IsAbility(id) {
		return true
	}
	var buf [32]rules.Effect
	cant := rules.Of[model.CantBeCountered]((*rulesPort)(g), g.rulesEffectsInto(buf[:0]))
	obj := g.lazyObject(id)
	for i := range cant {
		if r := &cant[i]; obj.CoveredBy(r.View, r.Scope) {
			return false
		}
	}
	return true
}
