package casting

import (
	"mtg-engine/engine/internal/world"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// withEscalate returns the total cost with the escalate cost of the face once for each mode chosen beyond the first (702.120a, 601.2f),
// or why the engine can't have a spell pay them together, as when both have objects to name ([model.Cost.Plus]).
// It adds nothing while the modes aren't chosen.
func withEscalate(total model.Cost, def *cardtext.Face, modes []int) (model.Cost, error) {
	times := len(modes) - 1
	if times <= 0 || def.Escalate == (model.Cost{}) {
		return total, nil
	}
	var escalate model.Cost
	for range times {
		escalate.Mana = escalate.Mana.Plus(def.Escalate.Mana)
	}
	escalate.TapUntapped = def.Escalate.TapUntapped
	escalate.TapUntapped.N *= times
	return total.Plus(escalate)
}

// withItsEscalate returns the candidate's own cost, as its Cast changes it ([Casting.ownCost]), with its escalate cost for the modes chosen,
// or why they can't be paid together, and then without it.
func (c *Casting) withItsEscalate(w *world.State, cc *castCtx, cand candidate, casting model.AnnouncedCasting) (model.Cost, error) {
	_, own := c.ownCost(w, cc, cand, casting)
	total, err := withEscalate(own, spellFace(w, cand.id, cand.Way), cc.modes)
	if err != nil {
		return own, err
	}
	return total, nil
}
