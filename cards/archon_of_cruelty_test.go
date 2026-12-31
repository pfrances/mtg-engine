package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestArchonOfCrueltyTakesFromTheTargetOpponent checks "Whenever this creature enters or attacks, target opponent sacrifices a creature or planeswalker of their choice,
// discards a card, and loses 3 life. You draw a card and gain 3 life.": the rest happens whatever they have to give, and to that opponent alone.
func TestArchonOfCrueltyTakesFromTheTargetOpponent(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name       string
		theirs     []engine.Permanent
		hand, left []string
		cards      int
	}{
		{name: "a_creature_and_a_card", theirs: opponents("Grizzly Bears", "Sol Ring"), hand: []string{"Island", "Island"}, left: []string{"Sol Ring"}, cards: 1},
		{name: "a_planeswalker", theirs: []engine.Permanent{{Card: "Elspeth, Sun's Champion", Owner: 1, EnteredUnder: 1, Counters: model.CountersOf(model.CounterKindLoyalty, 4)}}},
		{name: "nothing", theirs: opponents("Sol Ring"), left: []string{"Sol Ring"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{
					{Life: 20, Library: engine.NewLibrary("Forest", "Forest")},
					{Life: 20, Hand: tc.hand, Library: engine.NewLibrary("Forest")},
					{Life: 20, Hand: []string{"Island"}, Library: engine.NewLibrary("Forest")},
				},
				Battlefield: append([]engine.Permanent{{Card: "Archon of Cruelty"}, {Card: "Grizzly Bears", Owner: 2, EnteredUnder: 2}}, tc.theirs...),
			}
			g := mustGameAt(t, s)

			mustPassTo(t, g, 3, model.StepDeclareAttackers)
			mustDeclareAttackers(t, g, model.Attack{Attacker: g.Permanents(0)[0], Defender: 2})
			mustResolveStack(t, g)

			if got := names(g, g.Permanents(1)); !slices.Equal(got, tc.left) {
				t.Errorf("player 1 keeps %q, want %q", got, tc.left)
			}
			if got := len(g.Hand(1)); got != tc.cards {
				t.Errorf("player 1 holds %d cards, want %d", got, tc.cards)
			}
			if got, want := lifeOfEach(g), []int{23, 17, 20}; !slices.Equal(got, want) {
				t.Errorf("the life totals are %v, want %v", got, want)
			}
			if got := handSize(g); got != 1 {
				t.Errorf("player 0 holds %d cards, want 1", got)
			}
			if got := len(g.Permanents(2)); got != 1 || len(g.Hand(2)) != 1 {
				t.Errorf("player 2 keeps %d permanents and %d cards, want 1 and 1", got, len(g.Hand(2)))
			}
		})
	}
}

// TestArchonOfCrueltyDoesItAsItEnters checks "enters".
func TestArchonOfCrueltyDoesItAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Archon of Cruelty"}, swamps(8)...))

	mustCastAndResolve(t, g, "Archon of Cruelty")

	if got, want := lifeOfEach(g), []int{23, 17}; !slices.Equal(got, want) {
		t.Errorf("the life totals are %v, want %v", got, want)
	}
}
