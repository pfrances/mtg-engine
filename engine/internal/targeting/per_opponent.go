package targeting

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// The targets of an instance of the word "target" with one for each opponent are each that of a different opponent (601.2c): cards that opponent owns,
// which hold their owner wherever they are (108.3), or permanents that opponent controlled as the target was chosen, which the target holds ([model.Target.Player]).

// ofPermanents reports whether the targets of the instance, one with a target for each opponent, are permanents rather than cards.
func ofPermanents(instance model.TargetInstance) bool {
	return instance.AnyOf[0].Kind == model.TargetKindPermanent
}

// opponentOf returns the opponent the target, legal or once legal, is that of.
func opponentOf(v model.View, instance model.TargetInstance, t model.Target) model.PlayerID {
	if ofPermanents(instance) {
		return t.Player
	}
	return v.Object(t.Object).Owner
}

// ofAnOpponent reports whether the target is one of an opponent of the controller: a permanent only while that opponent still controls it (608.2b).
func ofAnOpponent(v model.View, instance model.TargetInstance, t model.Target) bool {
	p := opponentOf(v, instance, t)
	return slices.Contains(v.Opponents(), p) && (!ofPermanents(instance) || v.Object(t.Object).Controller == p)
}

// ofOneOpponentAs reports whether the target is that of the opponent one of the others is that of.
func ofOneOpponentAs(v model.View, instance model.TargetInstance, t model.Target, others []model.Target) bool {
	p := opponentOf(v, instance, t)
	return slices.ContainsFunc(others, func(o model.Target) bool { return opponentOf(v, instance, o) == p })
}

// oneForEachOpponent returns what can be chosen with each candidate's opponent, at most one of each being chosen.
func oneForEachOpponent(v model.View, instance model.TargetInstance, t choices.TargetOptions) choices.TargetOptions {
	t.Opponents = make([]model.PlayerID, len(t.Candidates))
	opponents := 0
	for i, c := range t.Candidates {
		t.Opponents[i] = opponentOf(v, instance, c)
		if !slices.Contains(t.Opponents[:i], t.Opponents[i]) {
			opponents++
		}
	}
	t.Most = min(t.Most, opponents)
	return t
}
