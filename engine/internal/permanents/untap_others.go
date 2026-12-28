package permanents

import (
	"slices"

	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

// alsoUntapping returns the permanents with those the untap step of player step untaps besides their own added (502.3): those a rule in force has untap in other players'
// untap steps, for a rule whose controller isn't that player. A permanent that "doesn't untap during its controller's untap step" untaps all the same, the step not being theirs.
func (*Permanents) alsoUntapping(g untappingOthers, untapped []model.ObjectID, step model.PlayerID) []model.ObjectID {
	var others []rules.Rule[model.UntapsInOtherUntapSteps]
	for _, r := range g.UntapsInOtherUntapStepsRules() {
		if r.View.You() != step {
			others = append(others, r)
		}
	}
	if len(others) == 0 {
		return untapped
	}
	for _, id := range g.Battlefield() {
		obj := g.Lazy(id)
		if slices.ContainsFunc(others, func(r rules.Rule[model.UntapsInOtherUntapSteps]) bool { return obj.CoveredBy(r.View, r.Scope) }) {
			untapped = append(untapped, id)
		}
	}
	return untapped
}

// untappingOthers is what telling which permanents an untap step untaps besides the active player's asks (502.3).
type untappingOthers interface {
	Battlefield() []model.ObjectID           // in the order the permanents entered it
	Lazy(id model.ObjectID) rules.LazyObject // the object, built when a rule asks
	UntapsInOtherUntapStepsRules() []rules.Rule[model.UntapsInOtherUntapSteps]
}
