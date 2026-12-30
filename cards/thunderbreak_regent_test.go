package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestThunderbreakRegentDamagesTheOpponentTargetingYourDragon checks "Whenever a Dragon you control becomes the target of a spell or ability an opponent controls,
// this creature deals 3 damage to that player.".
func TestThunderbreakRegentDamagesTheOpponentTargetingYourDragon(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		caster model.PlayerID
		target string
		lives  []int
	}{
		{name: "an_opponents_spell_at_another_Dragon", caster: 1, target: "Shimmer Dragon", lives: []int{20, 17}},
		{name: "an_opponents_spell_at_itself", caster: 1, target: "Thunderbreak Regent", lives: []int{20, 17}},
		{name: "an_opponents_spell_at_a_creature_that_is_no_Dragon", caster: 1, target: "Craw Giant", lives: []int{20, 20}},
		{name: "your_spell", target: "Shimmer Dragon", lives: []int{20, 20}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			permanents := append(permanentsNamed("Thunderbreak Regent", "Shimmer Dragon", "Craw Giant", "Mountain"), opponents("Mountain")...)
			s := mainPhase(nil, permanents...)
			s.Active = tc.caster
			s.Players[tc.caster].Hand = []string{"Lightning Bolt"}
			g := mustGameAt(t, s)
			target := mustPermanentNamed(t, g, 0, tc.target).ID

			choices := engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(target)}}}
			if err := g.CastSpell(tc.caster, g.Hand(tc.caster)[0], choices); err != nil {
				t.Fatalf("CastSpell() returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := lifeOfEach(g); !slices.Equal(got, tc.lives) {
				t.Errorf("life totals = %v, want %v", got, tc.lives)
			}
		})
	}
}

// TestThunderbreakRegentDamagesTheOpponentTargetingWithAnAbility checks "spell or ability".
func TestThunderbreakRegentDamagesTheOpponentTargetingWithAnAbility(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, append(permanentsNamed("Thunderbreak Regent"), opponents("Aether Spellbomb", "Island")...)...)
	s.Active = 1
	g := mustGameAt(t, s)

	choices := engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(g.Permanents(0)[0])}}}
	if err := g.ActivateAbility(1, g.Permanents(1)[0], 0, choices); err != nil {
		t.Fatalf("ActivateAbility(1, Aether Spellbomb) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := lifeOfEach(g); !slices.Equal(got, []int{20, 17}) {
		t.Errorf("life totals = %v, want %v", got, []int{20, 17})
	}
}
