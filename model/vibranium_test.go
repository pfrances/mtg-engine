package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule111_10w_VibraniumManaCantCastANonartifactSpell checks 111.10w: the mana is spent on anything but casting a nonartifact spell.
func TestRule111_10w_VibraniumManaCantCastANonartifactSpell(t *testing.T) {
	t.Parallel()

	ability, ok := model.VibraniumToken().Values().Abilities[0].(model.ManaAbility)
	if !ok {
		t.Fatal("no mana ability")
	}
	spell := func(types ...model.CardType) *model.Object { return &model.Object{Types: model.NewTypeSet(types...)} }
	for _, tt := range []struct {
		name string
		use  model.ManaUse
		want bool
	}{
		{name: "an_ability", use: model.ManaUse{Source: 2}, want: true},
		{name: "an_artifact_creature_spell", use: model.ManaUse{Spell: spell(model.CardTypeArtifact, model.CardTypeCreature)}, want: true},
		{name: "a_creature_spell", use: model.ManaUse{Spell: spell(model.CardTypeCreature)}},
		{name: "an_instant", use: model.ManaUse{Spell: spell(model.CardTypeInstant)}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := ability.Terms.Only(board{}, tt.use); got != tt.want {
				t.Errorf("Only() = %t, want %t", got, tt.want)
			}
		})
	}
}
