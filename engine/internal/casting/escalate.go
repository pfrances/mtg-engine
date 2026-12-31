package casting

import (
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// withEscalate adds to the mana of a total cost the escalate cost of the face once for each mode chosen beyond the first (702.120a, 601.2f).
// It adds nothing while the modes aren't chosen.
func withEscalate(mana model.ManaCost, def *cardtext.Face, modes []int) model.ManaCost {
	for range len(modes) - 1 {
		mana = mana.Plus(def.Escalate)
	}
	return mana
}
