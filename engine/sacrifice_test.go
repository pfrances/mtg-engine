package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestVraskasFallHasEachOpponentSacrificeACreatureOrPlaneswalkerAndPoisonsThem checks Vraska's Fall and 701.21a: each opponent sacrifices a creature or planeswalker they control,
// moving it to its owner's graveyard, and gets a poison counter; an opponent without one sacrifices nothing, and its caster sacrifices nothing.
func TestVraskasFallHasEachOpponentSacrificeACreatureOrPlaneswalkerAndPoisonsThem(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mine := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 1, "Sol Ring")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 2, "Hill Giant")
	mustCastWithFloatingMana(t, g, 0, "Vraska's Fall", engine.ColorBlack, engine.ColorBlack, engine.ColorBlack)

	passAll(g)

	if !controls(g, 0, mine) {
		t.Errorf("Permanents(0) = %q, want its Grizzly Bears still there", permanentNames(g, 0))
	}
	if got, want := permanentNames(g, 1), []string{"Sol Ring"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(1) = %q, want %q: it sacrificed %s, its only creature", got, want, g.Name(bears))
	}
	if got, want := names(g, g.Graveyard(2)), []string{"Hill Giant"}; !slices.Equal(got, want) || controls(g, 2, giant) {
		t.Errorf("Graveyard(2) = %q, want %q", got, want)
	}
	for p, want := range []int{0, 1, 1, 1} {
		if got := g.PoisonCounters(engine.PlayerID(p)); got != want {
			t.Errorf("PoisonCounters(%d) = %d, want %d", p, got, want)
		}
	}
}
