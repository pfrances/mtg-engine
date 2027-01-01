package model_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/model"
)

// TestRule111_10a_ATreasureTokenIsAColorlessTreasureArtifact checks 111.10a, 111.4: a Treasure token is a colorless Treasure artifact token
// with the mana ability "{T}, Sacrifice this token: Add one mana of any color.", and no other.
func TestRule111_10a_ATreasureTokenIsAColorlessTreasureArtifact(t *testing.T) {
	t.Parallel()

	token := model.TreasureToken()
	if err := token.Check(); err != nil {
		t.Fatalf("Check() = %v, want nil", err)
	}
	want := model.CopiableValues{
		Name: "Treasure Token", Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("Treasure"),
		Abilities: []model.Ability{model.ManaAbility{Cost: model.Cost{Tap: true, SacrificeSelf: true}, Kind: model.ManaAbilityKindAnyColor}},
	}
	if diff := cmp.Diff(want, token.Values(), cmp.AllowUnexported(model.CopiableValues{}, model.List[string]{})); diff != "" {
		t.Errorf("TreasureToken() mismatch (-want +got):\n%s", diff)
	}
}
