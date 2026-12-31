package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestChiefKyleExilesAnotherCreatureUntilTheNextEndStepAsALandEnters checks "Landfall — Whenever a land you control enters, exile up to one other target
// creature you control. Return that card to the battlefield under its owner's control at the beginning of the next end step.": neither Chief Kyle nor the opponent's creature is
// offered, and their land triggers nothing.
func TestChiefKyleExilesAnotherCreatureUntilTheNextEndStepAsALandEnters(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, targeting{"Chief Kyle, Transporter Tech", "Hill Giant", "Grizzly Bears"}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Island"}}, {Life: 20, Hand: []string{"Forest"}, Library: engine.NewLibrary("Island")}},
		Battlefield: []engine.Permanent{{Card: "Chief Kyle, Transporter Tech"}, {Card: "Grizzly Bears"}, {Card: "Hill Giant", Owner: 1, EnteredUnder: 1}},
	})

	if _, err := g.PlayLand(0, g.Hand(0)[0]); err != nil {
		t.Fatalf("PlayLand() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	if got, want := names(g, g.Exile()), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Fatalf("Exile() = %q, want %q", got, want)
	}

	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)
	mustPermanentNamed(t, g, 0, "Grizzly Bears")

	mustPassTo(t, g, 4, model.StepPrecombatMain)
	if _, err := g.PlayLand(1, g.Hand(1)[0]); err != nil {
		t.Fatalf("PlayLand() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	if got := names(g, g.Exile()); len(got) != 0 {
		t.Errorf("Exile() = %q after the opponent's land, want none", got)
	}
}
