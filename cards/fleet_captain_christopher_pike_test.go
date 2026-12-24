package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestPikeUntapsOrTapsTwoOtherCreatures checks "Yes — {1}, {T}: Untap two other target creatures. No — {2}, {T}: Tap two other target creatures.".
func TestPikeUntapsOrTapsTwoOtherCreatures(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		ability int
		tapped  bool
	}{
		{name: "yes_untaps", ability: 0, tapped: false},
		{name: "no_taps", ability: 1, tapped: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
				Battlefield: []engine.Permanent{
					{Card: "Grizzly Bears", Tapped: !tc.tapped}, {Card: "Hill Giant", Owner: 1, EnteredUnder: 1, Tapped: !tc.tapped},
				},
			}
			s.Battlefield = append(s.Battlefield, permanentsNamed("Fleet Captain Christopher Pike", "Island", "Island")...)
			g := mustGameAt(t, s)
			pike := mustPermanentNamed(t, g, 0, "Fleet Captain Christopher Pike").ID

			choices := engine.CastChoices{Targets: [][]model.Target{{
				model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID), model.TargetObject(mustPermanentNamed(t, g, 1, "Hill Giant").ID),
			}}}
			if err := g.ActivateAbility(0, pike, tc.ability, choices); err != nil {
				t.Fatalf("ActivateAbility() returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			bears, giant := mustPermanentNamed(t, g, 0, "Grizzly Bears"), mustPermanentNamed(t, g, 1, "Hill Giant")
			if bears.Tapped != tc.tapped || giant.Tapped != tc.tapped {
				t.Errorf("Grizzly Bears, Hill Giant tapped = %t, %t, want %t", bears.Tapped, giant.Tapped, tc.tapped)
			}
		})
	}
}

// TestPikeNeedsTwoOtherCreatures checks "two other target creatures": with a single creature besides Pike, neither ability can be activated, not even targeting Pike.
func TestPikeNeedsTwoOtherCreatures(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: permanentsNamed("Fleet Captain Christopher Pike", "Grizzly Bears", "Island", "Island"),
	})
	pike := mustPermanentNamed(t, g, 0, "Fleet Captain Christopher Pike").ID

	bears := model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID)
	for ability := range 2 {
		if err := g.ActivateAbility(0, pike, ability, engine.CastChoices{Targets: [][]model.Target{{bears, model.TargetObject(pike)}}}); err == nil {
			t.Errorf("ActivateAbility(%d) returned no error, want one", ability)
		}
	}
}
