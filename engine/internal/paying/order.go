package paying

// The order the ways of paying mana are offered in, which engine.DefaultChooser, taking the first, follows.

import (
	"cmp"
	"slices"

	"mtg-engine/engine/choices"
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
	switch o := f.sources[i].options[j]; {
	case f.life > 0 && o.life+o.damage >= f.life:
		return 3
	case o.sacrifice:
		return 2
	case o.irreversible:
		return 1
	default:
		return 0
	}
}
