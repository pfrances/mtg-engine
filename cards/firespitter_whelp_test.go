package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestFirespitterWhelpDealsDamageToEachOpponentAsYouCastANoncreatureOrDragonSpell checks "Whenever you cast a noncreature or Dragon spell, this creature deals
// 1 damage to each opponent.".
func TestFirespitterWhelpDealsDamageToEachOpponentAsYouCastANoncreatureOrDragonSpell(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		caster model.PlayerID
		card   string
		life   []int
	}{
		{name: "a_noncreature_spell", card: "Sol Ring", life: []int{20, 19, 19}},
		{name: "a_Dragon_spell", card: "Rapacious Dragon", life: []int{20, 19, 19}},
		{name: "another_creature_spell", card: "Hill Giant", life: []int{20, 20, 20}},
		{name: "an_opponents_noncreature_spell", caster: 1, card: "Sol Ring", life: []int{20, 20, 20}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := threePlayers(append(lands("Mountain", 5), append(opponents("Mountain"), engine.Permanent{Card: "Firespitter Whelp"})...)...)
			s.Active = tc.caster
			s.Players[tc.caster].Hand = []string{tc.card}
			g := mustGameAt(t, s)

			if err := g.CastSpell(tc.caster, g.Hand(tc.caster)[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell() returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := lifeOfEach(g); !slices.Equal(got, tc.life) {
				t.Errorf("life = %v, want %v", got, tc.life)
			}
		})
	}
}
