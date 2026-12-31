package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestDefiantMirrorMigrantPhasesOutWithACreatureAsItEnters checks "When U.S.S. Defiant enters, it and up to one target creature you control phase out.":
// both are gone until their controller's next untap step, when they phase in (502.1).
func TestDefiantMirrorMigrantPhasesOutWithACreatureAsItEnters(t *testing.T) {
	t.Parallel()

	islands := []string{"Island", "Island"}
	g := mustGameChoosingAt(t, targeting{"Grizzly Bears"}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"U.S.S. Defiant, Mirror Migrant"}, Library: engine.NewLibrary(islands...)}, {Life: 20, Library: engine.NewLibrary(islands...)}},
		Battlefield: []engine.Permanent{{Card: "Island"}, {Card: "Island"}, {Card: "Grizzly Bears"}},
	})

	mustCastFromHandAndResolve(t, g)
	mustResolveStack(t, g)
	if got, want := names(g, g.Permanents(0)), []string{"Island", "Island"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) = %q, want %q", got, want)
	}

	mustPassTo(t, g, 5, model.StepUpkeep)
	mustPermanentNamed(t, g, 0, "Grizzly Bears")
	mustPermanentNamed(t, g, 0, "U.S.S. Defiant, Mirror Migrant")
}

// TestDefiantMirrorMigrantFliesFromEightChargeCounters checks its station symbol "8+: Flying".
func TestDefiantMirrorMigrantFliesFromEightChargeCounters(t *testing.T) {
	t.Parallel()

	assertStationedAt(t, "U.S.S. Defiant, Mirror Migrant", 8, [2]int{5, 5}, model.KeywordFlying)
}
