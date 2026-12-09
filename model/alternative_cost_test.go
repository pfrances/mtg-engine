package model_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestRule118_9_ThePermissionAndTheFaceGiveTheCosts checks 118.9, 601.2b, 712.8c: the costs a permission lets a spell be cast for are the one it applies, or the one
// it names that the face has ("using its warp ability"), or else the mana cost and the face's own costs. The values are those of the face cast alone, so no other
// object's permission, nor another face's, can give a cost "using" it: this takes the face and the one permission only.
func TestRule118_9_ThePermissionAndTheFaceGiveTheCosts(t *testing.T) {
	t.Parallel()

	generic := func(n int) model.Cost { return model.Cost{Mana: model.ManaCost{Generic: n}} }
	green := model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 3}}}
	bestowRed := model.Cost{Mana: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorRed: 1}}}
	var spell model.Object
	spell.ManaCost = model.ManaCost{Generic: 4}
	spellCost := model.Cost{Mana: spell.ManaCost} // the mana cost is the cost of none
	type given struct {
		kind    model.AlternativeCostKind
		cost    model.Cost
		becomes bool // the spell becomes something
	}
	tests := []struct {
		name       string
		face       model.CopiableValues
		permission model.CastPermission
		want       []given
	}{
		{
			name:       "instead",
			face:       model.CopiableValues{AlternativeCosts: []model.AlternativeCost{model.Bestow(generic(1))}},
			permission: model.CastPermission{From: model.ZoneHand, Spells: model.AnySpell, Instead: model.WithoutPayingManaCost()},
			want:       []given{{model.AlternativeCostKindWithoutPayingManaCost, model.Cost{}, false}},
		},
		{
			name:       "using_warp_the_face_has",
			face:       model.CopiableValues{Own: model.CastRules{Permissions: []model.CastPermission{model.Warp(green)}}},
			permission: model.CastUsing(model.ZoneGraveyard, model.AlternativeCostKindWarp),
			want:       []given{{model.AlternativeCostKindWarp, green, false}},
		},
		{
			name:       "using_warp_the_face_lacks",
			face:       model.CopiableValues{},
			permission: model.CastUsing(model.ZoneGraveyard, model.AlternativeCostKindWarp),
		},
		{
			name:       "using_bestow",
			face:       model.CopiableValues{AlternativeCosts: []model.AlternativeCost{model.Bestow(bestowRed)}},
			permission: model.CastUsing(model.ZoneGraveyard, model.AlternativeCostKindBestow),
			want:       []given{{model.AlternativeCostKindBestow, bestowRed, true}},
		},
		{
			name:       "mana_cost_and_own",
			face:       model.CopiableValues{AlternativeCosts: []model.AlternativeCost{model.Bestow(bestowRed)}},
			permission: model.CastPermission{From: model.ZoneHand, Spells: model.AnySpell},
			want:       []given{{0, spellCost, false}, {model.AlternativeCostKindBestow, bestowRed, true}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var got []given
			for _, a := range tc.face.CostsThrough(tc.permission) {
				got = append(got, given{a.Kind(), a.Cost(spell), a.Becomes() != nil})
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("CostsThrough(%+v) = %v, want %v", tc.permission, got, tc.want)
			}
		})
	}
}
