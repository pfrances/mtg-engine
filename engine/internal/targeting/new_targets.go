package targeting

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// ChooseNewTargets has player p, who controls the copy of a spell on the stack, choose new targets for it (707.10c, 115.7d): each may be left unchanged, even if illegal,
// or changed into a legal one that isn't another target of the same instance of the word "target" (115.3), nor, with a target for each opponent, that of an opponent
// another of them is that of (115.7d). The number of targets and their divisions stay (115.7f).
// TODO(#125, 115.7e): two targets of one instance can't be swapped, as those still in place are excluded from each choice.
// TODO(#670, 115.7e): nor can targets be swapped or shifted between instances, one of which says "other": only the final set counts.
func ChooseNewTargets(w *world.State, g Asks, id model.ObjectID, p model.PlayerID) {
	targets := chosenTargets(w, id)
	if len(targets) == 0 {
		return
	}
	v := g.SightOf(id)
	announcement := g.TargetingIn(w.Characteristics(id)).Announcement(nil)
	instances := announcement.TargetInstances(chosenModes(w, id))
	// Cloned one by one, as the copy shares its targets with the spell it copies.
	chosen := make([][]model.Target, len(targets))
	for i := range targets {
		chosen[i] = slices.Clone(targets[i])
	}
	i := 0
	for _, m := range chosenModes(w, id) {
		for _, instance := range announcement.Modes[m].Targets {
			for j := range chosen[i] {
				others := slices.DeleteFunc(legalTargets(w, instance, v, id), func(t model.Target) bool {
					// The same object or player, whomever it was chosen for.
					return targetOfOption(chosen[i], choosing.TargetOption(t)) >= 0 || chosenForAnOther(instances, chosen, i, t) ||
						instance.ForEachOpponent && ofOneOpponentAs(v.Cards(), instance, t, slices.Delete(slices.Clone(chosen[i]), j, j+1))
				})
				// With no other legal target the choice is forced, and nothing is asked.
				options := choices.TargetOptions{Least: 1, Most: 1, Candidates: append([]model.Target{chosen[i][j]}, others...)}
				chosen[i][j] = chooseTargets(g, id, options, announcement.Modes[m].Text, p)[0]
			}
			i++
		}
	}
	w.Objects.SetTargets(id, chosen)
}

// chosenForAnOther reports whether the target is one that the instance of the index can't change into, as it is chosen for another instance of the word "target"
// and one of the two says "other" of those before it (115.3).
func chosenForAnOther(instances []model.TargetInstance, chosen [][]model.Target, i int, t model.Target) bool {
	for k := range instances {
		if (k < i && instances[i].Other() || k > i && instances[k].Other()) && slices.Contains(chosen[k], t) {
			return true
		}
	}
	return false
}
