package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestBolassCitadelLetsYouLookAtTheTopCardOfYourLibraryAlone checks "You may look at the top card of your library any time.": yours, not an opponent's, who doesn't see yours either.
func TestBolassCitadelLetsYouLookAtTheTopCardOfYourLibraryAlone(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island", "Swamp")}, {Life: 20, Library: engine.NewLibrary("Forest")}},
		Battlefield: permanentsNamed("Bolas's Citadel"),
	})
	own, others := g.Library(0)[1], g.Library(1)[0]

	if o, ok := g.ViewOf(0).Object(own); !ok || o.Name != "Swamp" {
		t.Errorf("ViewOf(0).Object(the top card of their library) = %q, %t, want the Swamp", o.Name, ok)
	}
	if o, ok := g.ViewOf(0).Object(others); ok {
		t.Errorf("ViewOf(0).Object(the top card of an opponent's library) = %q, want it unseen", o.Name)
	}
	if o, ok := g.ViewOf(1).Object(own); ok {
		t.Errorf("ViewOf(1).Object(the top card of player 0's library) = %q, want it unseen", o.Name)
	}
}
