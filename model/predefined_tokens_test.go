package model_test

import (
	"reflect"
	"testing"

	"mtg-engine/model"
)

// TestRule111_10_APredefinedTokenIsWhatItsRuleDefines checks 111.10b, f, i, s, u, w, 111.4: each is a colorless artifact token of the subtype it is named after,
// with one ability of the cost its rule
// gives, and a Vibranium token has indestructible too.
func TestRule111_10_APredefinedTokenIsWhatItsRuleDefines(t *testing.T) {
	t.Parallel()

	for subtype, tc := range map[string]struct {
		token    *model.OracleCard
		cost     model.Cost
		keywords model.KeywordSet
	}{
		"Food":      {token: model.FoodToken(), cost: model.Cost{Mana: model.Generic(2), Tap: true, SacrificeSelf: true}},
		"Clue":      {token: model.ClueToken(), cost: model.Cost{Mana: model.Generic(2), SacrificeSelf: true}},
		"Incubator": {token: model.IncubatorToken(), cost: model.Cost{Mana: model.Generic(2)}},
		"Map":       {token: model.MapToken(), cost: model.Cost{Mana: model.Generic(1), Tap: true, SacrificeSelf: true}},
		"Lander":    {token: model.LanderToken(), cost: model.Cost{Mana: model.Generic(2), Tap: true, SacrificeSelf: true}},
		"Vibranium": {token: model.VibraniumToken(), cost: model.Cost{Tap: true}, keywords: model.NewKeywordSet(model.KeywordIndestructible)},
	} {
		t.Run(subtype, func(t *testing.T) {
			t.Parallel()

			if err := tc.token.Check(); err != nil {
				t.Fatalf("Check() = %v, want nil", err)
			}
			v := tc.token.Front()
			if v.Name != subtype+" Token" || v.Types != model.NewTypeSet(model.CardTypeArtifact) || !v.Subtypes.Has(subtype) || v.ColorIndicator != 0 {
				t.Errorf("%s: name %q, types %v, subtypes %v, colors %v, want a colorless %s artifact", subtype, v.Name, v.Types, v.Subtypes, v.ColorIndicator, subtype)
			}
			if v.Keywords != tc.keywords || len(v.Abilities) != 1 {
				t.Fatalf("%s: keywords %v and %d abilities, want %v and one", subtype, v.Keywords, len(v.Abilities), tc.keywords)
			}
			if got := abilityCost(v.Abilities[0]); !reflect.DeepEqual(got, tc.cost) {
				t.Errorf("%s: cost %+v, want %+v", subtype, got, tc.cost)
			}
		})
	}
}

// abilityCost returns the cost of the activated or mana ability, the zero cost of any other.
func abilityCost(a model.Ability) model.Cost {
	if activated, ok := a.(model.ActivatedAbility); ok {
		return activated.Cost
	}
	mana, _ := a.(model.ManaAbility)
	return mana.Cost
}

// TestRule111_10i_AnIncubatorTokenHasAPhyrexianArtifactCreatureOnItsBack checks 111.10i: its back face is a 0/0 colorless Phyrexian artifact creature
// named "Phyrexian Token".
func TestRule111_10i_AnIncubatorTokenHasAPhyrexianArtifactCreatureOnItsBack(t *testing.T) {
	t.Parallel()

	forms := model.IncubatorToken().Forms()
	if len(forms) != 1 || forms[0].Form != model.FormBackFace {
		t.Fatalf("Forms() = %v, want its back face", forms)
	}
	back := forms[0].Values
	if back.Name != "Phyrexian Token" || back.Types != model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature) || !back.Subtypes.Has("Phyrexian") ||
		back.Power != 0 || back.Toughness != 0 || back.ColorIndicator != 0 {
		t.Errorf("back face = %q %v %v %d/%d %v, want a 0/0 colorless Phyrexian artifact creature named Phyrexian Token",
			back.Name, back.Types, back.Subtypes, back.Power, back.Toughness, back.ColorIndicator)
	}
}
