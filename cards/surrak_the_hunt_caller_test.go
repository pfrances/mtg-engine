package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSurrakGivesHasteAtTheBeginningOfCombatWithTotalPower8 checks formidable: "if creatures you control have total power 8 or greater, target creature you control gains haste".
func TestSurrakGivesHasteAtTheBeginningOfCombatWithTotalPower8(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		permanents []engine.Permanent
		want       bool
	}{
		"8 or more": {permanentsNamed("Surrak, the Hunt Caller", "Hill Giant"), true},
		"less":      {permanentsNamed("Surrak, the Hunt Caller"), false},
		"not yours": {with(opponents("Gigantosaurus"), "Surrak, the Hunt Caller"), false},
	} {
		g := mustGameAt(t, mainPhase(nil, c.permanents...))
		mustPassTo(t, g, 3, model.StepBeginningOfCombat)
		mustResolveStack(t, g)

		if got := mustPermanentNamed(t, g, 0, "Surrak, the Hunt Caller").Keywords.Has(model.KeywordHaste); got != c.want {
			t.Errorf("%s: Surrak has haste = %v, want %v", name, got, c.want)
		}
	}
}

// TestSurrakGivesAnOpponentsCreatureNoHaste checks "target creature you control": the chooser would take the opponent's Hill Giant if it were offered.
func TestSurrakGivesAnOpponentsCreatureNoHaste(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, targeting{"Hill Giant", "Surrak, the Hunt Caller"},
		mainPhase(nil, with(opponents("Hill Giant"), "Surrak, the Hunt Caller", "Gigantosaurus")...))
	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
	mustResolveStack(t, g)

	if mustPermanentNamed(t, g, 1, "Hill Giant").Keywords.Has(model.KeywordHaste) {
		t.Error("an opponent's Hill Giant has haste")
	}
}
