package paying

// The order the ways of paying mana are offered in, which engine.DefaultChooser, taking the first, follows.

import (
	"cmp"
	"math"
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/model"
)

// ways returns the ways the player could activate now a mana ability of the sources ([offering.helpful]): first those that leave the cost payable with the abilities
// that can be taken back alone, then the other ones that can be, then the [irreversible] ones, those that sacrifice their permanent after those that deal damage
// or cost life, as another source may count it (602.5b). A way whose damage or life is all the life the player has left comes after every other (704.5a).
// It doesn't look for the fewest irreversible activations.
func (f offering) ways() []choices.Option {
	all := f.helpful()
	if !slices.ContainsFunc(f.sources, manaSource.irreversible) {
		return all
	}
	safe := f
	safe.sources = reversibleOnly(f.sources)
	ways := safe.helpful()
	rest := slices.DeleteFunc(all, func(o choices.Option) bool { return slices.Contains(ways, o) })
	slices.SortStableFunc(rest, func(a, b choices.Option) int { return cmp.Compare(f.lasting(a), f.lasting(b)) })
	return append(ways, rest...)
}

// rankHalf ranks a half of a hybrid mana symbol, one mana of the color, for [announceHybrid], as [offering.ways] ranks the ways: first one that leaves the cost
// payable with the abilities that can be taken back alone, then one whose mana such an ability, or the pool, gives it, then another that can be paid,
// and [math.MaxInt] one that can't. It doesn't look for the fewest irreversible activations.
func rankHalf(pool funds, half payment.Payment, color model.Color, x int, allows allowance, sources []manaSource) int {
	reversible := reversibleOnly(sources)
	if canPayAnyWay(pool, half, x, allows, reversible, tapLimit{}) {
		return 0
	}
	if !canPayAnyWay(pool, half, x, allows, sources, tapLimit{}) {
		return math.MaxInt
	}
	if pool.total()[color] > 0 {
		return 1
	}
	for _, s := range reversible {
		others := slices.DeleteFunc(slices.Clone(sources), func(other manaSource) bool { return other.id == s.id })
		for _, o := range s.options {
			if o.mana[color] > 0 && !o.asksMana() && canPayAnyWay(pool.with(o), half, x, allows, others, tapLimit{}) {
				return 1
			}
		}
	}
	return 2
}

// reversibleOnly returns the sources with their mana abilities the game can take back, leaving out those with none.
func reversibleOnly(sources []manaSource) []manaSource {
	var reversible []manaSource
	for _, s := range sources {
		s.options = slices.DeleteFunc(slices.Clone(s.options), func(o manaOption) bool { return o.irreversible })
		if len(s.options) > 0 {
			reversible = append(reversible, s)
		}
	}
	return reversible
}

// lasting returns how much of what the way offered does stays done: nothing, something, the loss of the permanent, or that of the game.
func (f offering) lasting(offered choices.Option) int {
	i := slices.IndexFunc(f.sources, func(s manaSource) bool { return s.id == offered.Object })
	j := slices.IndexFunc(f.sources[i].options, func(o manaOption) bool { return o.ability == offered.Number && o.color == offered.Color })
	o := f.sources[i].options[j]
	dealt, _ := f.allows.dealt(o)
	switch {
	case f.life > 0 && o.life+dealt >= f.life:
		return 3
	case o.sacrifice:
		return 2
	case o.irreversible:
		return 1
	default:
		return 0
	}
}
