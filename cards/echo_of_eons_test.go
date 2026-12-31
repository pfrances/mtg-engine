package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestEchoOfEonsFlashedBackShufflesEveryHandAndGraveyardAndDrawsSeven checks "Each player shuffles their hand and graveyard into their library, then draws seven
// cards." and "Flashback {2}{U}": the card, on the stack as it resolves, isn't shuffled in, and is exiled.
func TestEchoOfEonsFlashedBackShufflesEveryHandAndGraveyardAndDrawsSeven(t *testing.T) {
	t.Parallel()

	const echo = "Echo of Eons"
	forests := []string{"Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Hill Giant"}, Graveyard: []string{echo, "Grizzly Bears"}, Library: engine.NewLibrary(forests...)},
			{Life: 20, Hand: []string{"Forest"}, Graveyard: []string{"Hill Giant"}, Library: engine.NewLibrary(forests...)},
		},
		Battlefield: permanentsNamed("Island", "Island", "Island"),
	})

	mustCastWithFlashback(t, g, echo, engine.CastChoices{})

	for _, p := range []model.PlayerID{0, 1} {
		if hand, deck, graveyard := len(g.Hand(p)), len(g.Library(p)), g.Graveyard(p); hand != 7 || deck != 2 || len(graveyard) != 0 {
			t.Errorf("player %d has %d cards in hand, %d in library and graveyard %q, want 7, 2 and none", p, hand, deck, names(g, graveyard))
		}
	}
	if got, want := names(g, g.Exile()), []string{echo}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
}
