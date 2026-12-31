package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

const squadron = "The Squadron Sinister"

// TestTheSquadronSinisterStrengthensTheOtherVillains checks "Flying, haste" and "Other Villains you control get +2/+2 and have flying and haste.".
func TestTheSquadronSinisterStrengthensTheOtherVillains(t *testing.T) {
	t.Parallel()

	const ghost = "Red Ghost, Intangible Genius"
	g := mustGameAt(t, mainPhase(nil, with(theirs(ghost), squadron, ghost, "Grizzly Bears")...))

	for _, keyword := range []model.Keyword{model.KeywordFlying, model.KeywordHaste} {
		wantStats(t, g, keyword,
			stats{0, squadron, 5, 5, true}, stats{0, ghost, 4, 5, true}, stats{0, "Grizzly Bears", 2, 2, false}, stats{1, ghost, 2, 3, false})
	}
}

// TestTheSquadronSinisterDiscardedThisTurnIsCastWithMayhem checks "Mayhem {3}{U}{R}".
func TestTheSquadronSinisterDiscardedThisTurnIsCastWithMayhem(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Careful Study", squadron}, append(lands("Mountain", 1), lands("Island", 5)...)...)
	g := mustGameAt(t, s)
	mustCast(t, g, "Careful Study")
	mustResolveStack(t, g)
	i := slices.IndexFunc(g.Graveyard(0), func(id model.ObjectID) bool { return mustObject(t, g, id).Name == squadron })
	if i < 0 {
		t.Fatalf("Graveyard(0) = %q, want the Squadron discarded", names(g, g.Graveyard(0)))
	}

	if err := g.CastSpell(0, g.Graveyard(0)[i], engine.CastChoices{Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindMayhem}}); err != nil {
		t.Fatalf("CastSpell(0, The Squadron Sinister) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := countNamed(g, 0, squadron); got != 1 {
		t.Errorf("Squadrons on the battlefield = %d, want 1", got)
	}
}
