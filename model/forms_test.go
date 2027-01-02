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

// TestRule719_3b_APrototypedSpellHasTheAlternativeCharacteristics checks 719.3b and 719.4: the alternative mana cost, power and toughness are those of the prototyped
// form alone, and the card's own are unchanged.
func TestRule719_3b_APrototypedSpellHasTheAlternativeCharacteristics(t *testing.T) {
	t.Parallel()

	own := model.CopiableValues{Name: "Combat Thresher", ManaCost: model.Generic(7), Power: 3, Toughness: 3, Types: model.NewTypeSet(model.CardTypeCreature)}
	card := model.Prototype(model.Permanent(own), model.Generic(3), 1, 1)

	forms := card.Forms()
	if len(forms) != 1 {
		t.Fatalf("%d forms, want 1", len(forms))
	}
	prototyped := forms[0].Values
	if forms[0].Form != model.FormPrototyped || prototyped.ManaCost != model.Generic(3) || prototyped.Power != 1 || prototyped.Toughness != 1 || prototyped.Name != own.Name {
		t.Errorf("form %v with %+v, %d/%d, named %q, want prototyped with {3}, 1/1 and the card's name", forms[0].Form, prototyped.ManaCost, prototyped.Power, prototyped.Toughness, prototyped.Name)
	}
	if got := card.Front(); got.ManaCost != model.Generic(7) || got.Power != 3 || got.Toughness != 3 {
		t.Errorf("the card has %+v and %d/%d, want {7} and 3/3", got.ManaCost, got.Power, got.Toughness)
	}
}
