package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestLathlissCreatesADragonAsAnotherNontokenDragonOfItsControllerEnters checks "Whenever another nontoken Dragon you control enters, create a 5/5 red Dragon
// creature token with flying.": not herself, not the token, not a creature that is no Dragon, not an opponent's Dragon.
func TestLathlissCreatesADragonAsAnotherNontokenDragonOfItsControllerEnters(t *testing.T) {
	t.Parallel()

	lathliss := permanentsNamed("Lathliss, Dragon Queen")
	tests := []struct {
		name   string
		board  []engine.Permanent
		caster model.PlayerID
		card   string
		tokens int
	}{
		{name: "another_dragon", board: lathliss, card: "Rapacious Dragon", tokens: 1},
		{name: "a_creature_that_is_no_dragon", board: lathliss, card: "Hill Giant"},
		{name: "an_opponents_dragon", board: lathliss, caster: 1, card: "Rapacious Dragon"},
		{name: "lathliss_herself", card: "Lathliss, Dragon Queen"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase(nil, slices.Concat(lands("Mountain", 6), opponents("Mountain", "Mountain", "Mountain", "Mountain", "Mountain"), tc.board)...)
			s.Active = tc.caster
			s.Players[tc.caster].Hand = []string{tc.card}
			g := mustGameAt(t, s)

			if err := g.CastSpell(tc.caster, g.Hand(tc.caster)[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell(%d, %s) returned unexpected error: %v", tc.caster, tc.card, err)
			}
			mustResolveStack(t, g)

			if got := permanentsCount(g, "Dragon Token"); got != tc.tokens {
				t.Errorf("%d Dragon tokens, want %d", got, tc.tokens)
			}
		})
	}
}

// TestLathlissCreatesADragonForEachDragonThatEntersAtOnce checks that two Dragons entering together trigger her twice (603.2c, 603.6a).
func TestLathlissCreatesADragonForEachDragonThatEntersAtOnce(t *testing.T) {
	t.Parallel()

	g := mustReturnAtOnce(t, nil, []string{"Rapacious Dragon", "Shimmer Dragon"}, permanentsNamed("Lathliss, Dragon Queen")...)

	if got := permanentsCount(g, "Dragon Token"); got != 2 {
		t.Errorf("%d Dragon tokens, want 2", got)
	}
}

// TestLathlissPumpsItsControllersDragons checks "{1}{R}: Dragons you control get +1/+0 until end of turn.".
func TestLathlissPumpsItsControllersDragons(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(opponents("Shimmer Dragon"), "Lathliss, Dragon Queen", "Shimmer Dragon", "Hill Giant", "Mountain", "Mountain")...))

	mustActivateAndResolve(t, g, "Lathliss, Dragon Queen", 1)

	theirs := mustPermanentNamed(t, g, 1, "Shimmer Dragon")
	got := [][2]int{
		powerToughness(t, g, "Lathliss, Dragon Queen"), powerToughness(t, g, "Shimmer Dragon"), powerToughness(t, g, "Hill Giant"), {theirs.Power, theirs.Toughness},
	}
	if want := [][2]int{{7, 6}, {6, 6}, {3, 3}, {5, 6}}; !slices.Equal(got, want) {
		t.Errorf("Lathliss, your Dragon, your Hill Giant and their Dragon = %v, want %v", got, want)
	}
}

// TestLathlissPumpIsOfTheDragonsAsItResolvesAndUntilEndOfTurn checks that a Dragon entering afterwards gets nothing (611.2c), and that the bonus ends with the turn.
func TestLathlissPumpIsOfTheDragonsAsItResolvesAndUntilEndOfTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Rapacious Dragon"}, with(lands("Mountain", 7), "Lathliss, Dragon Queen")...))
	mustActivateAndResolve(t, g, "Lathliss, Dragon Queen", 1)

	mustCastAndResolve(t, g, "Rapacious Dragon")
	if got := powerToughness(t, g, "Rapacious Dragon"); got != [2]int{3, 3} {
		t.Errorf("a Dragon that entered after the ability resolved = %v, want 3/3", got)
	}

	mustPassTo(t, g, g.Turn()+1, model.StepUpkeep)
	if got := powerToughness(t, g, "Lathliss, Dragon Queen"); got != [2]int{6, 6} {
		t.Errorf("Lathliss next turn = %v, want 6/6", got)
	}
}
