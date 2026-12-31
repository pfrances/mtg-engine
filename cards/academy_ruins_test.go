package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestAcademyRuinsPutsAnArtifactCardOfYourGraveyardOnTopOfYourLibrary checks "{1}{U}, {T}: Put target artifact card from your graveyard on top of your library.":
// the other card of the graveyard, which is no artifact, can't be its target.
func TestAcademyRuinsPutsAnArtifactCardOfYourGraveyardOnTopOfYourLibrary(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Graveyard: []string{"Grizzly Bears", "Sol Ring"}, Library: engine.NewLibrary("Island")}, {Life: 20, Graveyard: []string{"Darksteel Myr"}}},
		Battlefield: permanentsNamed("Academy Ruins", "Island", "Island"),
	})
	ruins := mustPermanentNamed(t, g, 0, "Academy Ruins")
	for _, id := range []model.ObjectID{g.Graveyard(0)[0], g.Graveyard(1)[0]} {
		if err := g.ActivateAbility(0, ruins.ID, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(id)}}}); err == nil {
			t.Fatalf("ActivateAbility(0, Academy Ruins, %s) returned no error, want the card no target", mustObject(t, g, id).Name)
		}
	}

	if err := g.ActivateAbility(0, ruins.ID, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(g.Graveyard(0)[1])}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Academy Ruins) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Library(0)), []string{"Island", "Sol Ring"}; !slices.Equal(got, want) {
		t.Errorf("Library(0) = %q, want %q, the card on top last", got, want)
	}
}
