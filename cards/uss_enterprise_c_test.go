package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestUSSEnterpriseCStationed checks "3+ | Flying", with its power and toughness box.
func TestUSSEnterpriseCStationed(t *testing.T) {
	t.Parallel()

	assertStationedAt(t, "U.S.S. Enterprise-C, Time-Tossed", 3, [2]int{6, 6}, model.KeywordFlying)
}

// TestUSSEnterpriseCDiscardsTheHandAndDrawsAsManyAsItEnters checks "When U.S.S. Enterprise-C enters or dies, you may discard your hand. If you do, draw a card for each card discarded this way.".
func TestUSSEnterpriseCDiscardsTheHandAndDrawsAsManyAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"U.S.S. Enterprise-C, Time-Tossed", "Grizzly Bears", "Grizzly Bears"}, Library: engine.NewLibrary("Island", "Island", "Forest")},
			{Life: 20},
		},
		Battlefield: permanentsNamed("Island", "Island", "Island", "Island", "Island"),
	})

	mustCast(t, g, "U.S.S. Enterprise-C, Time-Tossed")
	mustResolveStack(t, g)

	if got, want := names(g, g.Hand(0)), []string{"Island", "Forest"}; !slices.Equal(slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(want))) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
	if got := len(g.Graveyard(0)); got != 2 {
		t.Errorf("len(Graveyard(0)) = %d, want the two cards discarded", got)
	}
}

// TestUSSEnterpriseCKeepsAHandItsControllerDoesNotDiscard checks "you may discard your hand": declined, nothing is discarded or drawn.
func TestUSSEnterpriseCKeepsAHandItsControllerDoesNotDiscard(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, decliner{declined: []model.Action{model.ActionDiscard}}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"U.S.S. Enterprise-C, Time-Tossed", "Grizzly Bears"}, Library: engine.NewLibrary("Island")},
			{Life: 20},
		},
		Battlefield: permanentsNamed("Island", "Island", "Island", "Island", "Island"),
	})

	mustCast(t, g, "U.S.S. Enterprise-C, Time-Tossed")
	mustResolveStack(t, g)

	if got, want := names(g, g.Hand(0)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}

// TestUSSEnterpriseCDiscardsTheHandAndDrawsAsItDies checks "When U.S.S. Enterprise-C enters or dies, ...": it dies as it is put into a graveyard from the battlefield (700.4).
func TestUSSEnterpriseCDiscardsTheHandAndDrawsAsItDies(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Beast Within", "Grizzly Bears"}, Library: engine.NewLibrary("Forest")},
			{Life: 20},
		},
		Battlefield: permanentsNamed("U.S.S. Enterprise-C, Time-Tossed", "Forest", "Forest", "Forest"),
	})

	mustCast(t, g, "Beast Within", model.TargetObject(mustPermanentNamed(t, g, 0, "U.S.S. Enterprise-C, Time-Tossed").ID))
	mustResolveStack(t, g)

	if got, want := names(g, g.Hand(0)), []string{"Forest"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}
