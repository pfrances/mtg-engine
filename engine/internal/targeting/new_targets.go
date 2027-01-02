package targeting

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// ChooseNewTargets has player p, who controls the copy of a spell or ability on the stack, choose new targets for it (707.10c, 115.7d): each may be left unchanged, even if illegal,
// or changed into a legal one. Only the final set counts (115.7e), so a target may take what a later one is, which then changes: see [retargeting.candidates].
// The number of targets and their divisions stay (115.7f).
func ChooseNewTargets(w *world.State, g Asks, id model.ObjectID, p model.PlayerID) {
	targets := chosenTargets(w, id)
	if len(targets) == 0 {
		return
	}
	v := g.SightOf(id)
	announcement := announcementOf(w, g, id, w.Characteristics(id))
	r := retargeting{v: v.Cards(), instances: announcement.TargetInstances(chosenModes(w, id))}
	for i, instance := range r.instances {
		_, divided := instance.Divided(r.v)
		r.divided = append(r.divided, divided)
		r.legal = append(r.legal, legalTargets(w, instance, v, id))
		r.chosen = append(r.chosen, slices.Clone(targets[i])) // cloned one by one, as the copy shares its targets with the spell it copies
		tried := make([]bool, len(targets[i]))
		for j, former := range targets[i] {
			moved := func(t model.Target) bool { return sameTarget(t, former) && t != former }
			tried[j] = instance.Other() || slices.ContainsFunc(r.legal[i], moved)
		}
		r.tried = append(r.tried, tried)
	}
	i := 0
	for _, m := range chosenModes(w, id) {
		for range announcement.Modes[m].Targets {
			for j := range r.chosen[i] {
				// With one candidate the choice is forced, and nothing is asked.
				options := choices.TargetOptions{Least: 1, Most: 1, Candidates: r.candidates(i, j)}
				r.chosen[i][j] = chooseTargets(g, id, options, announcement.Modes[m].Text, p)[0]
			}
			i++
		}
	}
	w.Objects.SetTargets(id, r.chosen)
}

// retargeting is the targets of a copy as new ones are chosen for them one after the other, instance of the word "target" by instance:
// those before the one being chosen are final, those after it are still the former ones, and may yet change.
type retargeting struct {
	v         model.View
	instances []model.TargetInstance
	divided   []bool           // whether each instance divides an amount
	legal     [][]model.Target // what each instance can target
	chosen    [][]model.Target // by instance
	// tried is the targets [retargeting.completes] tries one by one, by instance: those of an "other" instance, and those of a permanent that another opponent
	// controls than the one it is a target for, which two targets of an instance could then both be.
	tried [][]bool
}

// candidates returns what the target j of the instance i may end up being, its former one first: one that clashes with none chosen before it
// and leaves each later one something to be or stay (115.7e). In an instance that divides nothing, the order of the targets means nothing,
// so it is none that a later one of the instance is either; in one that divides an amount, each has its share (115.7f), and two may swap.
func (r *retargeting) candidates(i, j int) []model.Target {
	return slices.DeleteFunc(r.options(i, j), func(t model.Target) bool {
		taken := !r.divided[i] && slices.ContainsFunc(r.chosen[i][j+1:], func(later model.Target) bool { return r.clash(i, t, i, later) })
		return taken || !r.stands(i, j, t)
	})
}

// options returns what the target j of the instance i could be by itself: its former one, then the other legal ones.
func (r *retargeting) options(i, j int) []model.Target {
	former := r.chosen[i][j]
	options := []model.Target{former}
	for _, t := range r.legal[i] {
		if !sameTarget(t, former) {
			options = append(options, t)
		}
	}
	return options
}

// stands reports whether the target j of the instance i can be t: it clashes with none before it, and the later ones can still each be something.
func (r *retargeting) stands(i, j int, t model.Target) bool {
	if r.clashesSettled(i, j, i, j, i, t) {
		return false
	}
	was := r.chosen[i][j]
	r.chosen[i][j] = t
	defer func() { r.chosen[i][j] = was }()
	return r.completes(i, j+1, i, j+1)
}

// completes reports whether the targets from the one from of the instance i on can still each be something, those [retargeting.tried] before the target l
// of the instance k having what was tried for them. It tries what the other ones tried could be, one after the other: they are few, as cards give an "other"
// instance one or two targets. For each, the rest are filled ([retargeting.fills]), which takes polynomial time however many they are.
func (r *retargeting) completes(i, from, k, l int) bool {
	for ; k < len(r.chosen); k, l = k+1, 0 {
		for ; l < len(r.chosen[k]); l++ {
			if !r.tried[k][l] {
				continue
			}
			was := r.chosen[k][l]
			defer func() { r.chosen[k][l] = was }()
			return slices.ContainsFunc(r.options(k, l), func(t model.Target) bool {
				if r.clashesSettled(i, from, k, l, k, t) {
					return false
				}
				r.chosen[k][l] = t
				return r.completes(i, from, k, l+1)
			})
		}
	}
	for ; i < len(r.chosen); i, from = i+1, 0 {
		if !r.fills(i, from) {
			return false
		}
	}
	return true
}

// clashesSettled reports whether t, as a target of the instance of, clashes with a settled one: one before the target from of the instance i, which are final,
// or one [retargeting.tried] before the target l of the instance k.
func (r *retargeting) clashesSettled(i, from, k, l, of int, t model.Target) bool {
	for h := range r.chosen {
		for m, u := range r.chosen[h] {
			final := h < i || h == i && m < from
			tried := r.tried[h][m] && (h < k || h == k && m < l)
			if !final && !tried {
				continue
			}
			if h <= of && r.clash(of, t, h, u) || h > of && r.clash(h, u, of, t) {
				return true
			}
		}
	}
	return false
}

// fills reports whether the targets from the one from of the instance i that aren't [retargeting.tried] can each be something that no other target of the instance
// is, nor one of a later "other" instance. Each takes in turn the first it can, its former one first: only that one is its own, what else one of them can be,
// each of them can, so none is better left to a later one, and there is nothing to go back on.
func (r *retargeting) fills(i, from int) bool {
	var taken []choices.Option // what those filled so far are, as what no two of them share
	for j := from; j < len(r.chosen[i]); j++ {
		if r.tried[i][j] {
			continue
		}
		options := r.options(i, j)
		k := slices.IndexFunc(options, func(t model.Target) bool {
			return !slices.Contains(taken, r.share(i, t)) && !r.clashesSettled(i, from, len(r.chosen), 0, i, t)
		})
		if k < 0 {
			return false
		}
		taken = append(taken, r.share(i, options[k]))
	}
	return true
}

// clash reports whether t, a target of the instance i, and u, one of the instance k, none later than i, can't both stand: one object or player twice for an instance (115.3),
// or two of one opponent for one with a target for each ([retargeting.share]); or one of an earlier instance for one that says "other" (601.2c).
func (r *retargeting) clash(i int, t model.Target, k int, u model.Target) bool {
	if i != k {
		return r.instances[i].Other() && sameTarget(t, u)
	}
	return sameTarget(t, u) || r.share(i, t) == r.share(i, u)
}

// share returns what no two targets of the instance i may have in common: the object or player they are, or for one with a target for each opponent, the opponent,
// which no two targets of one permanent differ by unless one is [retargeting.tried].
func (r *retargeting) share(i int, t model.Target) choices.Option {
	if instance := r.instances[i]; instance.ForEachOpponent {
		t = model.TargetPlayer(opponentOf(r.v, instance, t))
	}
	return choosing.TargetOption(t)
}

// sameTarget reports whether the two are the same object or player, whomever it was chosen for.
func sameTarget(t, u model.Target) bool { return choosing.TargetOption(t) == choosing.TargetOption(u) }
