package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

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
	watching := engine.SeenFrom(1, 0)
	tests := []struct {
		name        string
		filter      engine.ObjectFilter
		bird, spell bool
	}{
		{name: "any", bird: true, spell: true},
		{name: "creature", filter: engine.ObjectFilter{Types: creature | artifact}, bird: true, spell: true},
		{name: "artifact", filter: engine.ObjectFilter{Types: artifact}},
		{name: "noncreature", filter: engine.ObjectFilter{ExcludedTypes: creature}},
		{name: "legendary", filter: engine.ObjectFilter{Supertypes: legendary}, bird: true},
		{name: "nonlegendary", filter: engine.ObjectFilter{ExcludedSupertypes: legendary}, spell: true},
		{name: "wizard_or_elf", filter: engine.ObjectFilter{Subtypes: model.ListOf("Elf", "Wizard")}, bird: true},
		{name: "non_bird", filter: engine.ObjectFilter{ExcludedSubtypes: model.ListOf("Bird")}, spell: true},
		{name: "with_flying", filter: engine.ObjectFilter{Keywords: flying}, bird: true},
		{name: "with_flying_and_trample", filter: engine.ObjectFilter{Keywords: flying | trample}},
		{name: "without_flying", filter: engine.ObjectFilter{ExcludedKeywords: flying}, spell: true},
		{name: "token", filter: engine.ObjectFilter{Token: true}, bird: true},
		{name: "nontoken", filter: engine.ObjectFilter{Nontoken: true}, spell: true},
		{name: "this", filter: engine.ObjectFilter{This: true}, bird: true},
		{name: "another", filter: engine.ObjectFilter{Another: true}, spell: true},
		{name: "you_control", filter: engine.ObjectFilter{Controller: engine.ControllerYou}, bird: true},
		{name: "an_opponent_controls", filter: engine.ObjectFilter{Controller: engine.ControllerOpponent}, spell: true},
		{name: "where", filter: engine.ObjectFilter{Where: func(_ engine.View, o model.Object) bool { return o.ID == 2 }}, spell: true},
		{
			name:   "where_and_creature",
			filter: engine.ObjectFilter{Types: artifact, Where: func(engine.View, model.Object) bool { return true }},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.filter.Matches(watching, bird); got != tc.bird {
				t.Errorf("Matches(bird) = %t, want %t", got, tc.bird)
			}
			if got := tc.filter.Matches(watching, spell); got != tc.spell {
				t.Errorf("Matches(spell) = %t, want %t", got, tc.spell)
			}
			if tc.filter.Matches(watching, model.Object{}) {
				t.Error("Matches(no object) = true, want false")
			}
			if got, want := tc.filter.IsZero(), tc.name == "any"; got != want {
				t.Errorf("IsZero() = %t, want %t", got, want)
			}
		})
	}
}
