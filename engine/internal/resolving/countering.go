package resolving

import (
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// canBeCountered reports whether the object is a spell or ability (701.6a) that can be countered: it doesn't have "This spell can't be countered" (113.6g),
// and, for a spell, no rule in force has it in its scope, Destiny Spinner's "Creature and enchantment spells you control can't be countered" (101.2: the "can't" wins).
// Such a rule is about spells (701.6a), which an ability on the stack isn't, whatever its scope's filter matches, so it reads the rules in force only for a spell without the restriction.
func canBeCountered(w *world.State, id model.ObjectID) bool {
	if w.Zone(id) != model.ZoneStack || w.Characteristics(id).Restrictions.Has(model.RestrictionCantBeCountered) {
		return false
	}
	if w.Objects.IsAbility(id) {
		return true
	}
	cant := rules.InForce[model.CantBeCountered](w)
	obj := rules.Lazy(w, id)
	for i := range cant {
		if r := &cant[i]; obj.CoveredBy(r.View, r.Scope) {
			return false
		}
	}
	return true
}

// Counter counters those of the spells and abilities that can be countered: each is removed from the stack, a spell going to its owner's graveyard (701.6a).
// It returns what left the stack.
func (*Resolving) Counter(w *world.State, g Asks, ids []model.ObjectID) []model.LeftZone {
	w.Batch.Begin() // what is countered leaves the stack as it is countered (603.2c)
	defer w.End(g)
	countered := g.MoveOrCease(ids, model.ZoneGraveyard, func(id model.ObjectID) bool { return canBeCountered(w, id) })
	for _, left := range countered {
		w.Record(model.Countered{Object: left.Object}, g)
	}
	return countered
}
