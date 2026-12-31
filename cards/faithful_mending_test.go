package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestFaithfulMendingFlashedBackGainsTwoDrawsTwoAndDiscardsTwo checks "You gain 2 life, draw two cards, then discard two cards." and "Flashback {1}{W}{U}".
func TestFaithfulMendingFlashedBackGainsTwoDrawsTwoAndDiscardsTwo(t *testing.T) {
	t.Parallel()

	const mending = "Faithful Mending"
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Hill Giant"}, Graveyard: []string{mending}, Library: engine.NewLibrary("Forest", "Forest", "Forest")},
			{Life: 20},
		},
		Battlefield: permanentsNamed("Plains", "Island", "Island"),
	})

	mustCastWithFlashback(t, g, mending, engine.CastChoices{})

	if life, hand, graveyard, library := mustPlayer(t, g, 0).Life, len(g.Hand(0)), len(g.Graveyard(0)), len(g.Library(0)); life != 22 || hand != 1 || graveyard != 2 || library != 1 {
		t.Errorf("life, hand, graveyard, library = %d, %d, %d, %d, want 22, 1, 2, 1", life, hand, graveyard, library)
	}
	if got, want := names(g, g.Exile()), []string{mending}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
}
