package replacement

import (
	"slices"

	"mtg-engine/model"
)

// Opportunities are the replacement effects of a draw, and those of them that have had their opportunity to apply to it (614.5),
// which the draws it becomes keep (121.2, 616.1g). The zero value is that of a draw an instruction proposes, which none has had yet.
type Opportunities struct {
	effects []Of[model.ProposedDraw]
	applied []bool
}

// Draw applies to a proposed draw of one card the replacement effects that haven't had their opportunity (had), and returns the draw as they make it
// with the opportunities now had. Once it is several draws, or something other than a draw, no other effect applies: each of the several is proposed
// in turn (121.2), and the other thing is no draw (614.6).
func Draw(w replacingAlone, g Asks, e model.ProposedDraw, had Opportunities) (model.ProposedDraw, Opportunities) {
	if had.effects == nil {
		had.effects = For(w, e)
		had.applied = make([]bool, len(had.effects))
	}
	if len(had.effects) == 0 {
		return e, had
	}
	one := [1]Process[model.ProposedDraw]{NewProcess(e, had.effects)}
	one[0].applied = slices.Clone(had.applied) // each of the draws another was replaced with has its own
	one[0].Happens = func(e model.ProposedDraw) bool { return e.Cards == 1 && e.Instead == nil }
	ReplaceAll(w, g, one[:])
	return one[0].Event, Opportunities{effects: had.effects, applied: one[0].applied}
}
