package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSpitFlameDealsFourDamageToACreature checks "Spit Flame deals 4 damage to target creature.".
func TestSpitFlameDealsFourDamageToACreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Spit Flame", []string{"Mountain", "Mountain", "Mountain"}, opponents("Craw Giant")...))

	mustCastAt(t, g, g.Permanents(1)[0])

	if got := countNamed(g, 1, "Craw Giant"); got != 0 {
		t.Errorf("Craw Giants = %d, want none", got)
	}
}

// TestSpitFlameReturnsFromYourGraveyardForRedAsYourDragonEnters checks "Whenever a Dragon you control enters, you may pay {R}. If you do, return this card from
// your graveyard to your hand.".
func TestSpitFlameReturnsFromYourGraveyardForRedAsYourDragonEnters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		caster   model.PlayerID
		card     string
		chooser  engine.Chooser
		returned bool
	}{
		{name: "your_Dragon", card: "Rapacious Dragon", returned: true},
		{name: "declined", card: "Rapacious Dragon", chooser: decliner{declined: []model.Action{model.ActionPayMana}}},
		{name: "a_creature_that_is_no_Dragon", card: "Hill Giant"},
		{name: "an_opponents_Dragon", caster: 1, card: "Rapacious Dragon"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			permanents := append(lands("Mountain", 6), opponents("Mountain", "Mountain", "Mountain", "Mountain", "Mountain")...)
			s := mainPhase(nil, permanents...)
			s.Active = tc.caster
			s.Players[tc.caster].Hand = []string{tc.card}
			s.Players[0].Graveyard = []string{"Spit Flame"}
			g := mustGameChoosingAt(t, tc.chooser, s)

			if err := g.CastSpell(tc.caster, g.Hand(tc.caster)[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell() returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := slices.Contains(names(g, g.Hand(0)), "Spit Flame"); got != tc.returned {
				t.Errorf("returned = %t, want %t", got, tc.returned)
			}
		})
	}
}
