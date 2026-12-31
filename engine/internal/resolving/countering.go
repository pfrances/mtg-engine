package resolving

import (
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// CanBeCountered reports whether the object is a spell or ability (701.6a) that can be countered: it doesn't have "This spell can't be countered" (113.6g),
// and, for a spell, no rule in force has it in its scope, Destiny Spinner's "Creature and enchantment spells you control can't be countered" (101.2: the "can't" wins).
// Such a rule is about spells (701.6a), which an ability on the stack isn't, whatever its scope's filter matches, so it reads the rules in force only for a spell without the restriction.
func CanBeCountered(w *world.State, id model.ObjectID) bool {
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
