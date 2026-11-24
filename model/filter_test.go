package model_test

import (
	"testing"

	"mtg-engine/model"
)

// watching is a view from object 1, of player 0.
type watching struct{ model.Seen }

func (watching) You() model.PlayerID    { return 0 }
func (watching) Source() model.ObjectID { return 1 }

// TestRule109_2_AFilterSaysWhatAnObjectIsNotWhereItIs checks 109.2, 109.3, 111.1, 109.5: each part of a filter, and its negation, on a creature, on a creature spell
// (which a "noncreature" filter doesn't match), and on what isn't an object, which none matches.
func TestRule109_2_AFilterSaysWhatAnObjectIsNotWhereItIs(t *testing.T) {
	t.Parallel()

	creature, artifact := model.NewTypeSet(model.CardTypeCreature), model.NewTypeSet(model.CardTypeArtifact)
	legendary := model.NewSupertypeSet(model.SupertypeLegendary)
	flying, trample := model.NewKeywordSet(model.KeywordFlying), model.NewKeywordSet(model.KeywordTrample)
	bird := model.Object{
		ID: 1, Kind: model.ObjectKindPermanent, Types: creature, Supertypes: legendary, Subtypes: model.ListOf("Bird", "Wizard"), Keywords: flying, Token: true,
	}
	spell := model.Object{ID: 2, Kind: model.ObjectKindSpell, Types: creature, Controller: 1}
	tests := []struct {
		name        string
		filter      model.ObjectFilter
		bird, spell bool
	}{
		{name: "any", bird: true, spell: true},
		{name: "creature", filter: model.ObjectFilter{Types: creature | artifact}, bird: true, spell: true},
		{name: "artifact", filter: model.ObjectFilter{Types: artifact}},
		{name: "noncreature", filter: model.ObjectFilter{ExcludedTypes: creature}},
		{name: "legendary", filter: model.ObjectFilter{Supertypes: legendary}, bird: true},
		{name: "nonlegendary", filter: model.ObjectFilter{ExcludedSupertypes: legendary}, spell: true},
		{name: "wizard_or_elf", filter: model.ObjectFilter{Subtypes: model.ListOf("Elf", "Wizard")}, bird: true},
		{name: "non_bird", filter: model.ObjectFilter{ExcludedSubtypes: model.ListOf("Bird")}, spell: true},
		{name: "with_flying", filter: model.ObjectFilter{Keywords: flying}, bird: true},
		{name: "with_flying_and_trample", filter: model.ObjectFilter{Keywords: flying | trample}},
		{name: "without_flying", filter: model.ObjectFilter{ExcludedKeywords: flying}, spell: true},
		{name: "token", filter: model.ObjectFilter{Token: true}, bird: true},
		{name: "nontoken", filter: model.ObjectFilter{Nontoken: true}, spell: true},
		{name: "this", filter: model.ObjectFilter{This: true}, bird: true},
		{name: "another", filter: model.ObjectFilter{Another: true}, spell: true},
		{name: "you_control", filter: model.ObjectFilter{Controller: model.ControllerYou}, bird: true},
		{name: "an_opponent_controls", filter: model.ObjectFilter{Controller: model.ControllerOpponent}, spell: true},
		{name: "where", filter: model.ObjectFilter{Where: func(_ model.View, o model.Object) bool { return o.ID == 2 }}, spell: true},
		{
			name:   "where_and_creature",
			filter: model.ObjectFilter{Types: artifact, Where: func(model.View, model.Object) bool { return true }},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.filter.Matches(model.NewView(watching{}), bird); got != tc.bird {
				t.Errorf("Matches(bird) = %t, want %t", got, tc.bird)
			}
			if got := tc.filter.Matches(model.NewView(watching{}), spell); got != tc.spell {
				t.Errorf("Matches(spell) = %t, want %t", got, tc.spell)
			}
			if tc.filter.Matches(model.NewView(watching{}), model.Object{}) {
				t.Error("Matches(no object) = true, want false")
			}
			if got, want := tc.filter.IsZero(), tc.name == "any"; got != want {
				t.Errorf("IsZero() = %t, want %t", got, want)
			}
		})
	}
}
