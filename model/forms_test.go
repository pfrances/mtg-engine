package model_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestRule709_4_ASplitCardHasTheCharacteristicsOfBothHalvesCombined checks 709.4b, 709.4c and 702.102a: a mana cost that is both, the types of both, and a
// third way to cast it, both halves at once, for a card with fuse. The catalog knows the card by its halves' names joined.
func TestRule709_4_ASplitCardHasTheCharacteristicsOfBothHalvesCombined(t *testing.T) {
	t.Parallel()

	spell := model.SpellAbility{Effect: model.Do(nothing)}
	left := model.Instant(model.CopiableValues{Name: "Wear", ManaCost: model.Generic(1), Types: model.NewTypeSet(model.CardTypeInstant), Abilities: []model.Ability{spell}})
	right := model.Sorcery(model.CopiableValues{Name: "Tear", ManaCost: model.Generic(2), Types: model.NewTypeSet(model.CardTypeSorcery), Abilities: []model.Ability{spell}})
	for _, tt := range []struct {
		name string
		fuse bool
		want []model.Form
	}{
		{name: "split", want: []model.Form{model.FormLeftHalf, model.FormRightHalf}},
		{name: "fuse", fuse: true, want: []model.Form{model.FormLeftHalf, model.FormRightHalf, model.FormFused}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			card := model.Split(left, right, tt.fuse)
			both := card.Front()
			if both.Name != "Wear // Tear" || both.ManaCost != model.Generic(3) || both.Types != model.NewTypeSet(model.CardTypeInstant, model.CardTypeSorcery) {
				t.Errorf("name %q, mana cost %+v, types %v, want both halves combined", both.Name, both.ManaCost, both.Types)
			}
			var forms []model.Form
			for _, f := range card.Forms() {
				forms = append(forms, f.Form)
			}
			if !slices.Equal(forms, tt.want) {
				t.Errorf("forms = %v, want %v", forms, tt.want)
			}
		})
	}
}
