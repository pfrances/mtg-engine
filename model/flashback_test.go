package model_test

import (
	"testing"

	"mtg-engine/model"
)

func TestRule702_34a_FlashbackIsForAnInstantOrSorcerySpellOnly(t *testing.T) {
	t.Parallel()

	permission := model.Flashback(model.Cost{Mana: model.Generic(1)})

	tests := []struct {
		name     string
		cardType model.CardType
		want     bool
	}{
		{name: "instant", cardType: model.CardTypeInstant, want: true},
		{name: "sorcery", cardType: model.CardTypeSorcery, want: true},
		{name: "creature", cardType: model.CardTypeCreature},
		{name: "artifact", cardType: model.CardTypeArtifact},
	}
	for _, tc := range tests {
		casting := model.Casting{Spell: model.Object{Characteristics: model.Characteristics{Types: model.NewTypeSet(tc.cardType)}}}
		if got := permission.Spells(nil, casting); got != tc.want {
			t.Errorf("flashback permits a %v spell = %v, want %v", tc.cardType, got, tc.want)
		}
	}
}
