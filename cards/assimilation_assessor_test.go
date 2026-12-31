package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestAssimilationAssessorAssimilatesACreatureCardExiledWithIt checks "When this creature enters, exile target opponent's graveyard." and "Whenever this creature
// attacks, assimilate a creature card exiled with it.": the Hill Giant the opponent had in exile already isn't exiled with it (607.2a).
func TestAssimilationAssessorAssimilatesACreatureCardExiledWithIt(t *testing.T) {
	t.Parallel()

	library := []string{"Island", "Island", "Island", "Island"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Assimilation Assessor"}, Library: engine.NewLibrary(library...)},
			{Life: 20, Library: engine.NewLibrary(library...), Graveyard: []string{"Opt", "Grizzly Bears"}, Exile: []string{"Hill Giant"}},
		},
		Battlefield: []engine.Permanent{{Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp"}},
	})
	mustCastFromHandAndResolve(t, g)
	if got := g.Graveyard(1); len(got) != 0 {
		t.Fatalf("Graveyard(1) = %v, want it exiled", names(g, got))
	}
	mustPassTo(t, g, 5, model.StepPrecombatMain)

	assessor := g.Permanents(0)[5]
	mustPassTo(t, g, 5, model.StepDeclareAttackers)
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: assessor, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers(0, Assimilation Assessor) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears")
	if got := bears.Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("Grizzly Bears has %d +1/+1 counters, want 1", got)
	}
	if got, want := names(g, g.Exile()), []string{"Hill Giant", "Opt"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %v, want %v", got, want)
	}
}
