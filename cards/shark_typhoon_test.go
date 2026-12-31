package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSharkTyphoonMakesASharkAsBigAsEachNoncreatureSpell checks "Whenever you cast a noncreature spell, create an X/X blue Shark creature token
// with flying, where X is that spell's mana value": Exsanguinate with X = 2 has mana value 4 (202.3e).
func TestSharkTyphoonMakesASharkAsBigAsEachNoncreatureSpell(t *testing.T) {
	t.Parallel()

	g := mustSharkTyphoonGame(t, []string{"Exsanguinate"}, engine.Permanent{Card: "Shark Typhoon"})
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{X: 2}); err != nil {
		t.Fatalf("CastSpell(0, Exsanguinate) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	wantShark(t, g, 4)
}

// TestSharkTyphoonCycledMakesASharkOfTheXPaid checks "When you cycle this card, create an X/X blue Shark creature token with flying" (702.29c),
// X being that of the cycling cost (107.3e), besides the card drawn.
func TestSharkTyphoonCycledMakesASharkOfTheXPaid(t *testing.T) {
	t.Parallel()

	g := mustSharkTyphoonGame(t, []string{"Shark Typhoon"})
	if err := g.ActivateAbility(0, g.Hand(0)[0], 1, engine.CastChoices{X: 3}); err != nil {
		t.Fatalf("ActivateAbility(0, Shark Typhoon, cycling) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	wantShark(t, g, 3)
	if got, want := names(g, g.Hand(0)), []string{"Island"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}

// TestSharkTyphoonCycledIntoExileStillMakesAShark checks 702.29c, "from whatever zone the card winds up in": Rest in Peace exiles the cycled card (614.1a).
func TestSharkTyphoonCycledIntoExileStillMakesAShark(t *testing.T) {
	t.Parallel()

	g := mustSharkTyphoonGame(t, []string{"Shark Typhoon"}, engine.Permanent{Card: "Rest in Peace"})
	if err := g.ActivateAbility(0, g.Hand(0)[0], 1, engine.CastChoices{X: 2}); err != nil {
		t.Fatalf("ActivateAbility(0, Shark Typhoon, cycling) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Exile()), []string{"Shark Typhoon"}; !slices.Equal(got, want) {
		t.Fatalf("Exile() = %q, want %q", got, want)
	}
	wantShark(t, g, 2)
}

// TestSharkTyphoonDiscardedWithoutBeingCycledMakesNoShark checks 702.29c: the card discarded to the maximum hand size in the cleanup step (514.1) wasn't cycled.
func TestSharkTyphoonDiscardedWithoutBeingCycledMakesNoShark(t *testing.T) {
	t.Parallel()

	hand := append([]string{"Shark Typhoon"}, slices.Repeat([]string{"Island"}, 7)...)
	g := mustSharkTyphoonGame(t, hand)
	mustPassRoundsUntil(t, g, 1)

	if got, want := names(g, g.Graveyard(0)), []string{"Shark Typhoon"}; !slices.Equal(got, want) {
		t.Fatalf("Graveyard(0) = %q, want %q", got, want)
	}
	mustResolveStack(t, g)
	if got := len(g.Permanents(0)); got != 5 {
		t.Errorf("len(Permanents(0)) = %d, want the 5 lands alone", got)
	}
}

// mustSharkTyphoonGame is a game in player 0's main phase, in which they have the cards in hand, five lands (three Islands and two Swamps) and what is given on the battlefield.
func mustSharkTyphoonGame(t *testing.T, hand []string, permanents ...engine.Permanent) *engine.Game {
	t.Helper()

	return mustGameAt(t, engine.Start{
		Turn: 2, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: hand, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
		},
		Battlefield: append(permanents,
			engine.Permanent{Card: "Island"}, engine.Permanent{Card: "Island"}, engine.Permanent{Card: "Island"},
			engine.Permanent{Card: "Swamp"}, engine.Permanent{Card: "Swamp"}),
	})
}

// wantShark checks that player 0 has one Shark token, a blue creature with flying, of the power and toughness given.
func wantShark(t *testing.T, g *engine.Game, size int) {
	t.Helper()

	shark := mustPermanentNamed(t, g, 0, "Shark Token")
	if shark.Power != size || shark.Toughness != size || !shark.Keywords.Has(model.KeywordFlying) || shark.Colors != model.NewColors(model.ColorBlue) {
		t.Errorf("Shark Token = %d/%d, keywords %v, colors %v, want %d/%d blue with flying", shark.Power, shark.Toughness, shark.Keywords, shark.Colors, size, size)
	}
}
