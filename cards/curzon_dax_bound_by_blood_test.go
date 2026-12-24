package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCurzonDaxDealsDamageAsAnotherKlingonOrWarriorDies checks "Whenever another Klingon or Warrior you control dies, Curzon Dax deals 1 damage to each opponent.".
func TestCurzonDaxDealsDamageAsAnotherKlingonOrWarriorDies(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		dies     string
		opponent bool
		want     []int
	}{
		{dies: "Ferocious Colonist", want: []int{20, 19, 19}},
		{dies: "Professional Face-Breaker", want: []int{20, 19, 19}},
		{dies: "Grizzly Bears", want: []int{20, 20, 20}},
		{dies: "Ferocious Colonist", opponent: true, want: []int{20, 20, 20}},
	} {
		t.Run(tc.dies, func(t *testing.T) {
			t.Parallel()

			victim := engine.Permanent{Card: tc.dies}
			if tc.opponent {
				victim.Owner, victim.EnteredUnder = 1, 1
			}
			s := threePlayers(engine.Permanent{Card: "Curzon Dax, Bound by Blood"}, victim, engine.Permanent{Card: "Swamp"}, engine.Permanent{Card: "Mountain"})
			s.Players[0].Hand = []string{"Terminate"}
			g := mustGameAt(t, s)
			target := g.Permanents(0)[1]
			if tc.opponent {
				target = g.Permanents(1)[0]
			}

			mustCastAt(t, g, target)

			if got := lifeOfEach(g); !slices.Equal(got, tc.want) {
				t.Errorf("life totals = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestCurzonDaxPutsACreatureCardOntoTheBattlefieldAsItDies checks "When Curzon Dax dies, you may put a creature card with mana value 3 or less from your hand
// onto the battlefield.": of the cards in hand, only Grizzly Bears is a creature card cheap enough, and Curzon Dax deals no damage as it dies itself.
func TestCurzonDaxPutsACreatureCardOntoTheBattlefieldAsItDies(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		declined []model.Action
		want     []string
	}{
		"put":      {want: []string{"Swamp", "Mountain", "Grizzly Bears"}},
		"declined": {declined: []model.Action{model.ActionPutOntoBattlefield}, want: []string{"Swamp", "Mountain"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := threePlayers(permanentsNamed("Curzon Dax, Bound by Blood", "Swamp", "Mountain")...)
			s.Players[0].Hand = []string{"Terminate", "Colossal Dreadmaw", "Lightning Greaves", "Hill Giant", "Grizzly Bears"}
			g := mustGameChoosingAt(t, decliner{declined: tc.declined}, s)

			mustCastAt(t, g, g.Permanents(0)[0])
			if got := names(g, g.Permanents(0)); !slices.Equal(got, tc.want) {
				t.Errorf("Permanents(0) = %q, want %q", got, tc.want)
			}
			if got, want := lifeOfEach(g), []int{20, 20, 20}; !slices.Equal(got, want) {
				t.Errorf("life totals = %v, want %v", got, want)
			}
		})
	}
}
