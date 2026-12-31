package paying

// The mana abilities that add mana "in any combination of colors": their controller chooses a color for each mana (105.4, 605.3b).

import (
	"iter"
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/world"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// inCombination returns the n mana of the colors chosen, or why the choice is illegal.
func inCombination(chosen model.Mana, n int) (model.Mana, error) {
	switch {
	case n > 0 && chosen == (model.Mana{}):
		return model.Mana{}, ErrNoColorChosen
	case chosen[0] != 0 || chosen[model.ColorColorless] != 0:
		return model.Mana{}, ErrColorCantBeAdded // 105.2c: colorless isn't a color
	case slices.Min(chosen[:]) < 0 || amount(chosen) != n:
		return model.Mana{}, ErrColorCombination
	}
	return chosen, nil
}

// combinations yields each combination of n mana of the five colors (105.1), the order of the mana apart.
func combinations(n int) iter.Seq[model.Mana] {
	return func(yield func(model.Mana) bool) {
		var from func(color model.Color, left int, chosen model.Mana) bool
		from = func(color model.Color, left int, chosen model.Mana) bool {
			if color == model.ColorGreen {
				chosen[color] = left
				return yield(chosen)
			}
			for of := left; of >= 0; of-- {
				chosen[color] = of
				if !from(color+1, left-of, chosen) {
					return false
				}
			}
			return true
		}
		from(model.ColorWhite, n, model.Mana{})
	}
}

// chooseCombination has player p choose the color of each of the n mana the ability of the permanent adds, one after another.
func chooseCombination(g Asks, p model.PlayerID, id model.ObjectID, n int) (chosen model.Mana) {
	var options []choices.Option
	for color := model.ColorWhite; color <= model.ColorGreen; color++ {
		options = append(options, choices.Option{Kind: choices.OptionKindColor, Color: color})
	}
	for range n {
		chosen[askColor(g, p, id, options)]++
	}
	return chosen
}

// manaChoices yields the choices there may be to make as the mana ability of the index resolves, illegal ones among them ([manaAdded]).
func manaChoices(w *world.State, p model.PlayerID, id model.ObjectID, a *cardtext.ManaDef, index int) iter.Seq[ManaChoice] {
	return func(yield func(ManaChoice) bool) {
		if a.Kind == model.ManaAbilityKindAnyCombination {
			for combination := range combinations(timesAdded(w, p, id, a)) {
				if !yield(ManaChoice{Ability: index, Combination: combination}) {
					return
				}
			}
			return
		}
		for color := model.Color(0); color <= model.ColorColorless; color++ {
			if !yield(ManaChoice{Ability: index, Color: color}) {
				return
			}
		}
	}
}
