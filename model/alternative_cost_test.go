package model_test

import (
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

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

// TestRule702_185a_WarpAndDisturbArePermissionsWithTheirCost checks 702.185a, 702.146a: "Warp [cost]" lets the card be cast from the hand for that cost,
// and "Disturb [cost]" lets it be cast transformed from the graveyard for that cost. Both say what the card may be cast for rather than its mana cost.
func TestRule702_185a_WarpAndDisturbArePermissionsWithTheirCost(t *testing.T) {
	t.Parallel()

	cost := model.Cost{Mana: model.Generic(2)}
	tests := []struct {
		name string
		got  model.CastPermission
		kind model.AlternativeCostKind
		want model.CastPermission // but for Instead and Spells, which can't be compared
	}{
		{name: "warp", got: model.Warp(cost), kind: model.AlternativeCostKindWarp, want: model.CastPermission{From: model.ZoneHand}},
		{
			name: "disturb", got: model.Disturb(cost), kind: model.AlternativeCostKindDisturb,
			want: model.CastPermission{From: model.ZoneGraveyard, Transformed: true},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if diff := cmp.Diff(tc.want, tc.got, cmpopts.IgnoreFields(model.CastPermission{}, "Instead", "Spells")); diff != "" {
				t.Errorf("permission mismatch (-want +got):\n%s", diff)
			}
			if !tc.got.Spells(watching{}, model.Casting{}) {
				t.Error("Spells() = false, want the card itself")
			}
			if got := tc.got.Instead.Kind(); got != tc.kind {
				t.Errorf("Instead.Kind() = %v, want %v", got, tc.kind)
			}
			if got := tc.got.Instead.Cost(model.Object{}); got != cost {
				t.Errorf("Instead.Cost() = %+v, want %+v", got, cost)
			}
			if tc.got.Instead.Becomes() != nil {
				t.Errorf("Instead.Becomes() = %v, want nothing", tc.got.Instead.Becomes())
			}
		})
	}
}

// TestRule118_9_ACostFromAnotherEffectIsReadFromTheSpell checks 118.9: a cost another effect applies is what it says for the spell as it is (Bolas's Citadel:
// life equal to its mana value), and casting without paying its mana cost costs nothing.
func TestRule118_9_ACostFromAnotherEffectIsReadFromTheSpell(t *testing.T) {
	t.Parallel()

	citadel := model.CostFromAnotherEffect(func(spell model.Object) model.Cost { return model.Cost{Life: spell.ManaValue()} })
	spell := model.Object{ManaCost: model.Generic(3)}
	tests := []struct {
		name string
		got  model.AlternativeCost
		kind model.AlternativeCostKind
		want model.Cost
	}{
		{name: "citadel", got: citadel, kind: model.AlternativeCostKindFromAnotherEffect, want: model.Cost{Life: 3}},
		{name: "without_paying", got: model.WithoutPayingManaCost(), kind: model.AlternativeCostKindWithoutPayingManaCost},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.got.Kind(); got != tc.kind {
				t.Errorf("Kind() = %v, want %v", got, tc.kind)
			}
			if got := tc.got.Cost(spell); got != tc.want {
				t.Errorf("Cost() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

// TestRule702_187b_TheMayhemCostIsNamedMayhem checks 702.187b: the alternative cost of the ability is its mayhem cost.
func TestRule702_187b_TheMayhemCostIsNamedMayhem(t *testing.T) {
	t.Parallel()

	if got := model.AlternativeCostKindMayhem.String(); got != "mayhem" {
		t.Errorf("String() = %q, want %q", got, "mayhem")
	}
}
