package targeting

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// retargeting is what having the controller of a copy of a spell choose new targets for it asks (707.10c).
type retargeting interface {
	puttingSighting
	finding
	choiceAsking
	Characteristics(id model.ObjectID) layers.Characteristics
	TargetingIn(c layers.Characteristics) objects.OnStack
	ChosenModes(id model.ObjectID) []int
	ChosenTargets(id model.ObjectID) [][]model.Target
	SetTargets(id model.ObjectID, targets [][]model.Target)
}

// ChooseNewTargets has player p, who controls the copy of a spell on the stack, choose new targets for it (707.10c, 115.7d): each may be left unchanged, even if illegal,
// or changed into a legal one that isn't another target of the same instance of the word "target" (115.3), nor, with a target for each opponent, that of an opponent
// another of them is that of (115.7d). The number of targets and their divisions stay (115.7f).
// TODO(#125, 115.7e): two targets of one instance can't be swapped, as those still in place are excluded from each choice.
func ChooseNewTargets(g retargeting, id model.ObjectID, p model.PlayerID) {
	targets := g.ChosenTargets(id)
	if len(targets) == 0 {
		return
	}
	v := g.SightOf(id)
	announcement := g.TargetingIn(g.Characteristics(id)).Announcement(nil)
	// Cloned one by one, as the copy shares its targets with the spell it copies.
	chosen := make([][]model.Target, len(targets))
	i := 0
	for _, m := range g.ChosenModes(id) {
		for _, instance := range announcement.Modes[m].Targets {
			chosen[i] = slices.Clone(targets[i])
			for j := range chosen[i] {
				others := slices.DeleteFunc(legalTargets(g, instance, v, id), func(t model.Target) bool {
					// The same object or player, whomever it was chosen for.
					return targetOfOption(chosen[i], choosing.TargetOption(t)) >= 0 ||
						instance.ForEachOpponent && ofOneOpponentAs(v.Cards(), instance, t, slices.Delete(slices.Clone(chosen[i]), j, j+1))
				})
				// With no other legal target the choice is forced, and nothing is asked.
				options := choices.TargetOptions{Least: 1, Most: 1, Candidates: append([]model.Target{chosen[i][j]}, others...)}
				chosen[i][j] = chooseTargets(g, id, options, announcement.Modes[m].Text, p)[0]
			}
			i++
		}
	}
	g.SetTargets(id, chosen)
}
