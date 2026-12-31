package casting

import (
	"slices"

	"mtg-engine/engine/internal/world"
	"mtg-engine/engine/spellcast"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// repeatedPayment is an optional cost a spell pays any number of times and, for a replicate, which instance of it that is (702.56b).
type repeatedPayment struct {
	model.OptionalCost

	replicate cardtext.AbilityKey // zero for the face's own cost
}

// repeatedCosts returns the optional costs that the spell the card would be, cast that way, pays any number of times, each announced for itself
// ([spellcast.Announced].Times): its face's (model.Check), then each instance of replicate it has (702.56a, 702.56b), printed or granted (601.3e),
// in the order of its abilities.
func (c *Casting) repeatedCosts(w *world.State, cc *castCtx, way spellcast.Way) []repeatedPayment {
	def := w.Layers.Copiable(w, cc.id, way.Form)
	var costs []repeatedPayment
	if i := slices.IndexFunc(def.OptionalCosts, func(o model.OptionalCost) bool { return o.AnyNumber }); i >= 0 {
		costs = append(costs, repeatedPayment{OptionalCost: def.OptionalCosts[i]})
	}
	for _, ab := range c.castAs(w, cc, way).Abilities {
		if t, ok := ab.Def.(*cardtext.TriggeredDef); ok {
			if cost, ok := t.Ability.ReplicateCost(); ok {
				costs = append(costs, repeatedPayment{OptionalCost: cost, replicate: ab.Key})
			}
		}
	}
	return costs
}
