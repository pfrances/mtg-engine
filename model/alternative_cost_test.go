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
	type given struct {
		name string
		cost model.Cost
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
			permission: model.CastPermission{From: model.ZoneHand, Spells: model.AnySpell, Instead: model.Alternative(model.WithoutPayingManaCost, model.Cost{})},
			want:       []given{{model.WithoutPayingManaCost, model.Cost{}}},
		},
		{
			name:       "using_warp_the_face_has",
			face:       model.CopiableValues{Own: model.CastRules{Permissions: []model.CastPermission{model.Warp(green)}}},
			permission: model.CastPermission{From: model.ZoneGraveyard, Spells: model.AnySpell, Using: model.WarpCost},
			want:       []given{{model.WarpCost, green}},
		},
		{
			name:       "using_warp_the_face_lacks",
			face:       model.CopiableValues{},
			permission: model.CastPermission{From: model.ZoneGraveyard, Spells: model.AnySpell, Using: model.WarpCost},
		},
		{
			name:       "using_bestow",
			face:       model.CopiableValues{AlternativeCosts: []model.AlternativeCost{model.Bestow(bestowRed)}},
			permission: model.CastPermission{From: model.ZoneGraveyard, Spells: model.AnySpell, Using: model.BestowCost},
			want:       []given{{model.BestowCost, bestowRed}},
		},
		{
			name:       "mana_cost_and_own",
			face:       model.CopiableValues{AlternativeCosts: []model.AlternativeCost{model.Bestow(bestowRed)}},
			permission: model.CastPermission{From: model.ZoneHand, Spells: model.AnySpell},
			want:       []given{{"", model.Cost{}}, {model.BestowCost, bestowRed}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var got []given
			for _, a := range tc.face.CostsThrough(tc.permission) {
				cost := model.Cost{}
				if a.Of != nil {
					cost = a.Of(model.Object{})
				}
				got = append(got, given{a.Name, cost})
			}
			if !slices.Equal(got, tc.want) {
				t.Errorf("CostsThrough(%+v) = %v, want %v", tc.permission, got, tc.want)
			}
		})
	}
}
