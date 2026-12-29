package casting

import (
	"slices"

	"mtg-engine/engine/spellcast"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// repeatedPayment is the optional cost a spell pays any number of times and, for a replicate, which instance of it that is (702.56b).
type repeatedPayment struct {
	model.OptionalCost

	replicate cardtext.AbilityKey // zero for the face's own cost
}

// repeatedCost returns the optional cost that the spell the card would be, cast that way, pays any number of times, or nil. One count is announced for a spell
// ([spellcast.Announced].Times), so a spell pays one: its face's (model.Check), or else that of the first replicate it has (702.56a), printed or granted (601.3e).
// The values of X are listed without the count, so a spell with {X} has no replicate to pay.
//
// TODO(#538): a spell with {X} is offered no replicate, and a spell with a repeated cost of its own or a second instance of replicate is never offered
// the further replicate (702.56a, 702.56b).
func (c *Casting) repeatedCost(g spellReading, cc *castCtx, way spellcast.Way) *repeatedPayment {
	def := g.Copiable(cc.id, way.Form)
	if i := slices.IndexFunc(def.OptionalCosts, func(o model.OptionalCost) bool { return o.AnyNumber }); i >= 0 {
		return &repeatedPayment{OptionalCost: def.OptionalCosts[i]}
	}
	spell := c.castAs(g, cc, way)
	if spell.Cost.X > 0 {
		return nil
	}
	for _, ab := range spell.Abilities {
		if t, ok := ab.Def.(*cardtext.TriggeredDef); ok {
			if cost, ok := t.Ability.ReplicateCost(); ok {
				return &repeatedPayment{OptionalCost: cost, replicate: ab.Key}
			}
		}
	}
	return nil
}
