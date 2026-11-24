package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule702_1_KeywordsAreAbilities checks 702.1, 113.10, 113.10b, 702.164b: keyword abilities are among the abilities, in order; adding some leaves those it was asked of as they were,
// removing one removes all instances of it, and the total toxic value is that of those left.
func TestRule702_1_KeywordsAreAbilities(t *testing.T) {
	t.Parallel()

	printed := model.AbilitiesOf(model.KeywordFlying, model.Toxic(1), model.Whenever(draw(), nothing))
	gained := printed.Plus(model.Toxic(2), model.KeywordFlying)
	tests := []struct {
		name        string
		abilities   model.Abilities
		n, toxic    int
		flying, has bool // whether it has flying, and toxic
	}{
		{name: "none"},
		{name: "printed", abilities: printed, n: 3, toxic: 1, flying: true, has: true},
		{name: "gained", abilities: gained, n: 5, toxic: 3, flying: true, has: true},
		{name: "lost_flying", abilities: gained.Without(model.KeywordFlying), n: 3, toxic: 3, has: true},
		{name: "lost_toxic", abilities: gained.Without(model.KeywordToxic), n: 3, flying: true},
		{name: "lost_what_it_hasnt", abilities: printed.Without(model.KeywordHaste), n: 3, toxic: 1, flying: true, has: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.abilities.Len(); got != tc.n {
				t.Errorf("Len() = %d, want %d", got, tc.n)
			}
			if got := tc.abilities.ToxicValue(); got != tc.toxic {
				t.Errorf("ToxicValue() = %d, want %d", got, tc.toxic)
			}
			if got := tc.abilities.Has(model.KeywordFlying); got != tc.flying {
				t.Errorf("Has(flying) = %t, want %t", got, tc.flying)
			}
			if got := tc.abilities.Has(model.KeywordToxic); got != tc.has {
				t.Errorf("Has(toxic) = %t, want %t", got, tc.has)
			}
		})
	}
}
