package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGarruksHordeRevealsTheTopCardOfYourLibraryToEveryPlayer checks "Play with the top card of your library revealed.".
func TestGarruksHordeRevealsTheTopCardOfYourLibraryToEveryPlayer(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island", "Swamp")}, {Life: 20, Library: engine.NewLibrary("Forest")}},
		Battlefield: permanentsNamed("Garruk's Horde"),
	})
	top := g.Library(0)[1]

	for p := range model.PlayerID(2) {
		if o, ok := g.ViewOf(p).Object(top); !ok || o.Name != "Swamp" {
			t.Errorf("ViewOf(%d).Object(the top card of player 0's library) = %q, %t, want the Swamp", p, o.Name, ok)
		}
		if o, ok := g.ViewOf(p).Object(g.Library(1)[0]); ok {
			t.Errorf("ViewOf(%d).Object(the top card of an opponent's library) = %q, want it unseen", p, o.Name)
		}
	}
}
