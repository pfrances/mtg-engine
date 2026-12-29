package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestWitchsClinicTargetsOnlyACommander checks "Target commander gains lifelink until end of turn.": no other creature can be targeted.
func TestWitchsClinicTargetsOnlyACommander(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(forests(2), "Witch's Clinic", "Grizzly Bears")...))

	if err := g.ActivateAbility(0, mustPermanentNamed(t, g, 0, "Witch's Clinic").ID, 1, engine.CastChoices{}); err == nil {
		t.Error("ActivateAbility(0, Witch's Clinic) with no commander returned no error")
	}
}

// TestWitchsClinicGivesACommanderLifelink checks "Target commander gains lifelink until end of turn.".
func TestWitchsClinicGivesACommanderLifelink(t *testing.T) {
	t.Parallel()

	g := mustGameOfFormatAt(t, model.FormatCommander, leavingCommandersWhereTheyGo{}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 40, Commanders: []engine.Commander{{Card: "Tobias Andrion"}}},
			{Life: 40, Commanders: []engine.Commander{{Card: "Tobias Andrion"}}},
		},
		Battlefield: permanentsNamed("Plains", "Plains", "Plains", "Island", "Island", "Forest", "Forest", "Witch's Clinic"),
	})
	if err := g.CastSpell(0, g.CommandZone(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Tobias Andrion) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	commander := mustPermanentNamed(t, g, 0, "Tobias Andrion").ID

	if err := g.ActivateAbility(0, mustPermanentNamed(t, g, 0, "Witch's Clinic").ID, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(commander)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Witch's Clinic) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if !mustPermanentNamed(t, g, 0, "Tobias Andrion").Keywords.Has(model.KeywordLifelink) {
		t.Error("Tobias Andrion has no lifelink")
	}
}
