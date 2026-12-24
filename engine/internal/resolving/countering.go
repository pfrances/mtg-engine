package resolving

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

// counteringChecking is what telling whether a spell or ability can be countered asks (701.6a, 113.6g, 101.2).
type counteringChecking interface {
	Zone(id model.ObjectID) model.Zone
	Characteristics(id model.ObjectID) layers.Characteristics
	IsAbility(id model.ObjectID) bool
	View(source model.ObjectID, you model.PlayerID) model.View
	RulesEffects() []rules.Effect
	Lazy(id model.ObjectID) rules.LazyObject
}

// CanBeCountered reports whether the object is a spell or ability (701.6a) that can be countered: it doesn't have "This spell can't be countered" (113.6g),
// and, for a spell, no rule in force has it in its scope, Destiny Spinner's "Creature and enchantment spells you control can't be countered" (101.2: the "can't" wins).
// Such a rule is about spells (701.6a), which an ability on the stack isn't, whatever its scope's filter matches, so it reads the rules in force only for a spell without the restriction.
func (*Resolving) CanBeCountered(g counteringChecking, id model.ObjectID) bool {
	if g.Zone(id) != model.ZoneStack || g.Characteristics(id).Restrictions.Has(model.RestrictionCantBeCountered) {
		return false
	}
	if g.IsAbility(id) {
		return true
	}
	cant := rules.Of[model.CantBeCountered](g, g.RulesEffects())
	obj := g.Lazy(id)
	for i := range cant {
		if r := &cant[i]; obj.CoveredBy(r.View, r.Scope) {
			return false
		}
	}
	return true
}
