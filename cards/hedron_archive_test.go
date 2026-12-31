package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestHedronArchiveTapsForTwoColorlessMana checks "{T}: Add {C}{C}.".
func TestHedronArchiveTapsForTwoColorlessMana(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Hedron Archive"}},
	})

	if err := g.TapForMana(0, g.Permanents(0)[0], engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(0, Hedron Archive) returned unexpected error: %v", err)
	}

	if got := mustPlayer(t, g, 0).ManaPool[model.ColorColorless]; got != 2 {
		t.Errorf("Player(0).ManaPool[colorless] = %d, want 2", got)
	}
}

// TestHedronArchiveIsSacrificedToDrawTwoCards checks "{2}, {T}, Sacrifice this artifact: Draw two cards.".
func TestHedronArchiveIsSacrificedToDrawTwoCards(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Forest", "Swamp", "Island")}, {Life: 20}},
		Battlefield: permanentsNamed("Hedron Archive", "Forest", "Forest"),
	})

	if err := g.ActivateAbility(0, g.Permanents(0)[0], 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Hedron Archive, 1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Hand(0)), []string{"Island", "Swamp"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Hedron Archive"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}
