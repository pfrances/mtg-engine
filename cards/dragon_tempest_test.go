package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestDragonTempestGivesHasteToYourFlyingCreaturesAsTheyEnter checks "Whenever a creature you control with flying enters, it gains haste until end of turn.".
func TestDragonTempestGivesHasteToYourFlyingCreaturesAsTheyEnter(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		caster model.PlayerID
		card   string
		haste  bool
	}{
		{name: "a_flying_creature", card: "Segovian Angel", haste: true},
		{name: "a_creature_without_flying", card: "Grizzly Bears"},
		{name: "an_opponents_flying_creature", caster: 1, card: "Segovian Angel"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			permanents := append(permanentsNamed("Dragon Tempest", "Plains", "Forest"), opponents("Plains", "Forest")...)
			s := mainPhase(nil, permanents...)
			s.Active = tc.caster
			s.Players[tc.caster].Hand = []string{tc.card}
			g := mustGameAt(t, s)

			if err := g.CastSpell(tc.caster, g.Hand(tc.caster)[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell() returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := mustPermanentNamed(t, g, tc.caster, tc.card).Keywords.Has(model.KeywordHaste); got != tc.haste {
				t.Errorf("haste = %t, want %t", got, tc.haste)
			}
		})
	}
}

// TestDragonTempestHasAnEnteringDragonDealDamageForEachDragon checks "Whenever a Dragon you control enters, it deals X damage to any target, where X is the
// number of Dragons you control.".
func TestDragonTempestHasAnEnteringDragonDealDamageForEachDragon(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		caster model.PlayerID
		card   string
		damage int
	}{
		{name: "your_Dragon", card: "Rapacious Dragon", damage: 2},
		{name: "a_creature_that_is_no_Dragon", card: "Hill Giant"},
		{name: "an_opponents_Dragon", caster: 1, card: "Rapacious Dragon"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			permanents := append(lands("Mountain", 5), permanentsNamed("Dragon Tempest", "Shimmer Dragon")...)
			permanents = append(permanents, opponents("Craw Giant", "Shimmer Dragon", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain")...)
			s := mainPhase(nil, permanents...)
			s.Active = tc.caster
			s.Players[tc.caster].Hand = []string{tc.card}
			g := mustGameChoosingAt(t, targeting{"Craw Giant"}, s)

			if err := g.CastSpell(tc.caster, g.Hand(tc.caster)[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell() returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := mustPermanentNamed(t, g, 1, "Craw Giant").Damage; got != tc.damage {
				t.Errorf("damage on Craw Giant = %d, want %d", got, tc.damage)
			}
		})
	}
}
