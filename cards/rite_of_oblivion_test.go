package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRiteOfOblivionFlashedBackSacrificesANonlandPermanentAndExilesOne checks "As an additional cost to cast this spell, sacrifice a nonland permanent.",
// "Exile target nonland permanent." and "Flashback {2}{W}{B}": the additional cost is paid with the flashback cost too (118.9d).
func TestRiteOfOblivionFlashedBackSacrificesANonlandPermanentAndExilesOne(t *testing.T) {
	t.Parallel()

	const rite = "Rite of Oblivion"
	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Graveyard: []string{rite}}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Grizzly Bears"}, {Card: "Hill Giant", Owner: 1, EnteredUnder: 1},
		},
	}
	s.Battlefield = append(s.Battlefield, permanentsNamed("Plains", "Plains", "Swamp", "Swamp")...)
	g := mustGameAt(t, s)

	mustCastWithFlashback(t, g, rite, engine.CastChoices{
		Paid:    []model.ObjectID{mustPermanentNamed(t, g, 0, "Grizzly Bears").ID},
		Targets: [][]model.Target{{model.TargetObject(mustPermanentNamed(t, g, 1, "Hill Giant").ID)}},
	})

	if got, want := names(g, g.Graveyard(0)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
	if got, want := names(g, g.Exile()), []string{rite, "Hill Giant"}; !slices.Equal(slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(want))) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
}
