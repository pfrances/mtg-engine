package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestStargazerCreatesAnAttackingIllusionUntilEndOfCombat checks "Picard Maneuver — Whenever U.S.S. Stargazer attacks, create a tapped and attacking 4/3
// colorless Spacecraft Illusion artifact creature token with flying. Exile that token at end of combat.": the token attacks the player its controller
// chooses, whom the Stargazer doesn't attack (508.4).
func TestStargazerCreatesAnAttackingIllusionUntilEndOfCombat(t *testing.T) {
	t.Parallel()

	const stargazer = "U.S.S. Stargazer, Here and There"
	g := mustGameChoosingAt(t, attacks(2), engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: stargazer, Counters: model.CountersOf(model.CounterKindCharge, 6)}},
	})

	mustAttackWithFirstAndResolve(t, g)

	if got, want := tappedOf(t, g, "Spacecraft Illusion Token"), []bool{true}; !slices.Equal(got, want) {
		t.Errorf("the Illusions are tapped %v, want %v", got, want)
	}
	mustPassTo(t, g, g.Turn(), model.StepEndOfCombat)
	mustResolveStack(t, g)
	if got := tappedOf(t, g, "Spacecraft Illusion Token"); len(got) != 0 {
		t.Errorf("%d Illusions remain at end of combat, want none", len(got))
	}
	if got, want := mustPlayer(t, g, 2).Life, 16; got != want {
		t.Errorf("life total of the player the Illusion attacked = %d, want %d", got, want)
	}
}

// TestStargazerCreatesNoIllusionBelowSixChargeCounters checks that the Picard Maneuver is printed in the "6+" striation, so the Stargazer has it only from 6 charge
// counters (722.2a). No catalog card makes an artifact a creature, so the test's own Probe Animator does.
func TestStargazerCreatesNoIllusionBelowSixChargeCounters(t *testing.T) {
	t.Parallel()

	g := mustAnimatedArtifactsGame(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "U.S.S. Stargazer, Here and There"}, {Card: "Probe Animator"}},
	})

	mustAttackWithFirstAndResolve(t, g)

	if got := tappedOf(t, g, "Spacecraft Illusion Token"); len(got) != 0 {
		t.Errorf("%d Illusions below 6 charge counters, want none", len(got))
	}
}
