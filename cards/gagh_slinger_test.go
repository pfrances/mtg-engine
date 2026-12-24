package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGaghSlingerReducesTheCostOfKlingonAndWarriorSpells checks "Klingon spells and Warrior spells you cast cost {1} less to cast.": once, even for a Klingon Warrior.
func TestGaghSlingerReducesTheCostOfKlingonAndWarriorSpells(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		spell string
		lands []string
		want  bool
	}{
		{spell: "Ferocious Colonist", lands: []string{"Mountain"}, want: true},
		{spell: "Professional Face-Breaker", lands: []string{"Mountain", "Mountain"}, want: true},
		{spell: "Martok, Hero of the Empire", lands: []string{"Plains"}},
		{spell: "Martok, Hero of the Empire", lands: []string{"Plains", "Plains"}, want: true},
		{spell: "Grizzly Bears", lands: []string{"Forest"}},
	} {
		t.Run(tc.spell, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, spellStart(tc.spell, tc.lands, engine.Permanent{Card: "Gagh Slinger"}))

			err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{})

			if got := err == nil; got != tc.want {
				t.Errorf("CastSpell(0, %s) with %v returned %v, want success = %t", tc.spell, tc.lands, err, tc.want)
			}
		})
	}
}

// TestGaghSlingerDealsDamageAsAnotherKlingonOrWarriorEnters checks "Whenever another Klingon or Warrior you control enters, this creature deals 1 damage to each opponent.".
func TestGaghSlingerDealsDamageAsAnotherKlingonOrWarriorEnters(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		spell string
		lands []string
		want  []int
	}{
		{spell: "Ferocious Colonist", lands: []string{"Mountain", "Mountain"}, want: []int{20, 19, 19}},
		{spell: "Professional Face-Breaker", lands: []string{"Mountain", "Mountain", "Mountain"}, want: []int{20, 19, 19}},
		{spell: "Gagh Slinger", lands: []string{"Mountain", "Mountain", "Mountain"}, want: []int{20, 19, 19}},
		{spell: "Grizzly Bears", lands: []string{"Forest", "Forest"}, want: []int{20, 20, 20}},
	} {
		t.Run(tc.spell, func(t *testing.T) {
			t.Parallel()

			s := threePlayers(engine.Permanent{Card: "Gagh Slinger"})
			s.Players[0].Hand = []string{tc.spell}
			for _, land := range tc.lands {
				s.Battlefield = append(s.Battlefield, engine.Permanent{Card: land})
			}
			g := mustGameAt(t, s)

			mustCastFromHandAndResolve(t, g)

			if got := lifeOfEach(g); !slices.Equal(got, tc.want) {
				t.Errorf("life totals = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestGaghSlingerDealsNoDamageAsItEnters checks "another": the only Gagh Slinger's own entering doesn't trigger it.
func TestGaghSlingerDealsNoDamageAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Gagh Slinger", []string{"Mountain", "Mountain", "Mountain"}))

	mustCastFromHandAndResolve(t, g)

	if got, want := lifeOfEach(g), []int{20, 20}; !slices.Equal(got, want) {
		t.Errorf("life totals = %v, want %v", got, want)
	}
}

// TestGaghSlingerLeavesAnOpponentsSpellsAtTheirCost checks "you cast".
func TestGaghSlingerLeavesAnOpponentsSpellsAtTheirCost(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 4, Active: 1, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20, Hand: []string{"Ferocious Colonist"}}},
		Battlefield: append(opponents("Mountain"), engine.Permanent{Card: "Gagh Slinger"}),
	})

	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err == nil {
		t.Error("CastSpell(1, Ferocious Colonist) with one Mountain returned no error")
	}
}
