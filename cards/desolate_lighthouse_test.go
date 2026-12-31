package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestDesolateLighthouseDrawsACardThenDiscardsOne checks "{1}{U}{R}, {T}: Draw a card, then discard a card.".
func TestDesolateLighthouseDrawsACardThenDiscardsOne(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Sol Ring")}, {Life: 20}},
		Battlefield: permanentsNamed("Desolate Lighthouse", "Island", "Island", "Mountain"),
	})
	lighthouse := mustPermanentNamed(t, g, 0, "Desolate Lighthouse")

	if err := g.ActivateAbility(0, lighthouse.ID, 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Desolate Lighthouse) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Graveyard(0)), []string{"Sol Ring"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
	if got := g.Hand(0); len(got) != 0 {
		t.Errorf("Hand(0) = %q, want empty", names(g, got))
	}
	if got := len(g.Library(0)); got != 0 {
		t.Errorf("len(Library(0)) = %d, want the card drawn", got)
	}
}
