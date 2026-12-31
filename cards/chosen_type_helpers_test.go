package cards_test

import (
	"slices"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// naming chooses the creature type of its name as a permanent asks for one as it enters, and as [engine.DefaultChooser] does otherwise.
type naming string

func (n naming) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionChooseCreatureType {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Text == string(n) })}, true
}

// chosenTypeStart is a start of player 0's main phase with the cards in their hand, six Forests and two Islands on the battlefield, and the library given, from the bottom up.
func chosenTypeStart(hand []string, library ...string) engine.Start {
	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: hand, Library: engine.NewLibrary(library...)},
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
		},
	}
	for _, card := range []string{"Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Island", "Island"} {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: card})
	}
	return s
}
