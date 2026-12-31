package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTChallaCreatesAVibraniumTokenAsHeEntersAndAttacks checks "Whenever T'Challa enters or attacks, create a tapped Vibranium token.".
func TestTChallaCreatesAVibraniumTokenAsHeEntersAndAttacks(t *testing.T) {
	t.Parallel()

	const tChalla = "T'Challa, the Black Panther"
	g := mustGameAt(t, mainPhase([]string{tChalla}, permanentsNamed("Forest", "Plains", "Island")...))
	mustCast(t, g, tChalla)
	mustResolveStack(t, g)
	if got := countNamed(g, 0, "Vibranium Token"); got != 1 {
		t.Errorf("Vibranium tokens after T'Challa entered = %d, want 1", got)
	}

	g = mustGameAt(t, mainPhase(nil, permanentsNamed(tChalla)...))
	mustAttackWithFirstAndResolve(t, g)
	if got := countNamed(g, 0, "Vibranium Token"); got != 1 {
		t.Errorf("Vibranium tokens after T'Challa attacked = %d, want 1", got)
	}
}

// TestTChallaGrowsAsYouCastAnArtifactSpellOfManaValueFour checks "Whenever you cast an artifact spell with mana value 4 or greater, put two +1/+1 counters on T'Challa.".
func TestTChallaGrowsAsYouCastAnArtifactSpellOfManaValueFour(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		spell    string
		counters int
	}{
		{spell: "Thran Dynamo", counters: 2},
		{spell: "Sol Ring"},
		{spell: "Hill Giant"}, // of mana value 4, no artifact
	} {
		t.Run(tc.spell, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase([]string{tc.spell}, append([]engine.Permanent{{Card: "T'Challa, the Black Panther"}}, lands("Mountain", 4)...)...))

			mustCast(t, g, tc.spell)
			mustResolveStack(t, g)

			if got := mustPermanentNamed(t, g, 0, "T'Challa, the Black Panther").Counters.Of(model.CounterKindPlusOnePlusOne); got != tc.counters {
				t.Errorf("+1/+1 counters on T'Challa = %d, want %d", got, tc.counters)
			}
		})
	}
}
