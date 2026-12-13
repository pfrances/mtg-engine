package engine

import (
	"mtg-engine/engine/internal/choosing"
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
func (g *Game) resolve(id ObjectID, ability onStack) {
	v := g.viewOf(id)
	o := &g.objects.byID[id]
	if t := o.triggering; t != nil && !t.If(g.viewOf(id)) {
		return // 608.2a, 603.4
	}
	legal, resolves := g.legalTargets(id, ability, v)
	if !resolves {
		return
	}
	effect := ability.Effect()
	if o.triggering != nil {
		effect = o.triggering.Effect()
	}
	if effect != nil {
		r := &resolution{view: *v, object: id}
		defer r.end()
		effect.Resolve(r, o.modes, legal)
	}
}

// legalTargets returns the targets of the spell or ability on the stack that are still legal, for each instance of the word "target", as it begins to resolve (608.2b);
// resolves is false if it has targets and none is.
func (g *Game) legalTargets(id ObjectID, ability onStack, v *view) (legal [][]Target, resolves bool) {
	o := &g.objects.byID[id]
	instances := targetInstances(ability.Announcement(o.triggering), o.modes)
	legal = make([][]Target, len(o.targets))
	chosen, left := 0, 0
	for i, targets := range o.targets {
		for _, t := range targets {
			if g.isLegalTarget(instances[i], t, v, id) {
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
	if g.objects.byID[id].Zone != zoneStack || g.characteristics(id).Restrictions.Has(model.RestrictionCantBeCountered) {
		return false
	}
	if g.objects.isAbility(id) {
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

// search has player p search their library for a card matching the filter (701.23a) and returns the one they find; 0 if they find none.
// A search for a card with a stated quality may find none even if the library holds one (701.23b); a search for any card finds one if there is any (701.23d).
func (g *Game) search(p PlayerID, f ObjectFilter, resolving ObjectID) ObjectID {
	var found []ObjectID
	for _, id := range g.objects.byOwner[p].library {
		if g.view(0, p).matches(&f, id) {
			found = append(found, id)
		}
	}
	c := Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: model.ActionSearch}, Options: choosing.ObjectOptions(found), Least: min(len(found), 1), Most: min(len(found), 1)}
	if !f.IsZero() {
		c.Least = 0
	}
	o, _ := first(g.choose(c))
	return o.Object
}

// shuffle randomizes the order of player p's library (701.24a).
func (g *Game) shuffle(p PlayerID) {
	library := g.objects.byOwner[p].library
	g.rng.Shuffle(len(library), func(i, j int) { library[i], library[j] = library[j], library[i] })
}
