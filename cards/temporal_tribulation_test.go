package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTemporalTribulationFlashedBackExilesTwoPermanentsUntilTheNextEndStep checks "Exile two target permanents you control. Return those cards to the battlefield
// under their owner's control at the beginning of the next end step." and "Flashback {5}{U}".
func TestTemporalTribulationFlashedBackExilesTwoPermanentsUntilTheNextEndStep(t *testing.T) {
	t.Parallel()

	const tribulation = "Temporal Tribulation"
	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Graveyard: []string{tribulation}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Grizzly Bears"}, {Card: "Sol Ring"}},
	}
	s.Battlefield = append(s.Battlefield, permanentsNamed("Island", "Island", "Island", "Island", "Island", "Island")...)
	g := mustGameAt(t, s)

	mustCastWithFlashback(t, g, tribulation, engine.CastChoices{Targets: [][]model.Target{{
		model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID), model.TargetObject(mustPermanentNamed(t, g, 0, "Sol Ring").ID),
	}}})

	if got := len(g.Exile()); got != 3 {
		t.Fatalf("len(Exile()) = %d, want the two permanents and Temporal Tribulation", got)
	}
	mustPassTo(t, g, g.Turn(), model.StepEnd)
	mustResolveStack(t, g)

	mustPermanentNamed(t, g, 0, "Grizzly Bears")
	mustPermanentNamed(t, g, 0, "Sol Ring")
	if got, want := names(g, g.Exile()), []string{tribulation}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
}
