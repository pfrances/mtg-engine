package model_test

import (
	"reflect"
	"testing"

	"mtg-engine/model"
)

// watching is a view from object 1, of player 0.
type watching struct{ model.View }

func (watching) You() model.PlayerID    { return 0 }
func (watching) Source() model.ObjectID { return 1 }

// TestRule109_2_AFilterSaysWhatAnObjectIsNotWhereItIs checks 109.2, 109.3, 111.1, 109.5: each part of a filter, and its negation, on a creature, on a creature spell
// (which a "noncreature" filter doesn't match), and on what isn't an object, which none matches.
func TestRule109_2_AFilterSaysWhatAnObjectIsNotWhereItIs(t *testing.T) {
	t.Parallel()

	creature, artifact := model.NewTypeSet(model.CardTypeCreature), model.NewTypeSet(model.CardTypeArtifact)
	legendary := model.NewSupertypeSet(model.SupertypeLegendary)
	flying, trample := model.NewKeywordSet(model.KeywordFlying), model.NewKeywordSet(model.KeywordTrample)
	flyer := model.Characteristics{Types: creature, Supertypes: legendary, Subtypes: model.ListOf("Bird", "Wizard"), Abilities: model.AbilitiesOf(model.KeywordFlying)}
	bird := model.Object{ID: 1, Kind: model.ObjectKindPermanent, Token: true}.As(flyer, 0, nil)
	spell := model.Object{ID: 2, Kind: model.ObjectKindSpell}.As(model.Characteristics{Types: creature}, 1, nil)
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

			if got := tc.filter.Matches(watching{}, bird); got != tc.bird {
				t.Errorf("Matches(bird) = %t, want %t", got, tc.bird)
			}
			if got := tc.filter.Matches(watching{}, spell); got != tc.spell {
				t.Errorf("Matches(spell) = %t, want %t", got, tc.spell)
			}
			if tc.filter.Matches(watching{}, model.Object{}) {
				t.Error("Matches(no object) = true, want false")
			}
			if got, want := tc.filter.IsZero(), tc.name == "any"; got != want {
				t.Errorf("IsZero() = %t, want %t", got, want)
			}
		})
	}
}

// TestRule109_3_EveryPartOfAFilterCounts checks on each field of ObjectFilter, so that one added isn't forgotten, that set alone it has an object not match that the zero filter matches,
// and the filter isn't zero.
func TestRule109_3_EveryPartOfAFilterCounts(t *testing.T) {
	t.Parallel()

	all := model.Characteristics{
		Types: model.NewTypeSet(model.CardTypeCreature), Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Subtypes: model.ListOf("Bird"), Abilities: model.AbilitiesOf(model.KeywordFlying),
	}
	bird := model.Object{ID: 1, Kind: model.ObjectKindPermanent, Token: true}.As(all, 0, nil)
	nothing := model.Object{ID: 2, Kind: model.ObjectKindPermanent}.As(model.Characteristics{}, 1, nil)
	for i := range reflect.TypeFor[model.ObjectFilter]().NumField() {
		var f model.ObjectFilter
		field := reflect.ValueOf(&f).Elem().Field(i)
		switch set := field.Addr().Interface().(type) {
		case *model.TypeSet:
			*set = all.Types
		case *model.SupertypeSet:
			*set = all.Supertypes
		case *model.List[string]:
			*set = all.Subtypes
		case *model.KeywordSet:
			*set = model.NewKeywordSet(model.KeywordFlying)
		case *bool:
			*set = true
		case *model.ControllerFilter:
			*set = model.ControllerYou
		case *func(model.View, model.Object) bool:
			*set = func(model.View, model.Object) bool { return false }
		default:
			t.Fatalf("field %d of ObjectFilter is a %s, which the test has no value of", i, field.Type())
		}
		name := reflect.TypeFor[model.ObjectFilter]().Field(i).Name
		if f.Matches(watching{}, bird) && f.Matches(watching{}, nothing) {
			t.Errorf("%s: Matches() = true for every object, want false for one", name)
		}
		if f.IsZero() {
			t.Errorf("%s: IsZero() = true, want false", name)
		}
	}
}

// TestRule613_8a_WhatIsReadOfAnObjectIsNoted checks on each characteristic an object has, and its controller, that the layers that can change it are noted as it is read,
// among them the one of 613.1 that is for it.
func TestRule613_8a_WhatIsReadOfAnObjectIsNoted(t *testing.T) {
	t.Parallel()

	layers := map[string]model.Layer{
		"Name": model.LayerText, "ManaCost": model.LayerCopy, "Supertypes": model.LayerType, "Types": model.LayerType, "Subtypes": model.LayerType, "Abilities": model.LayerAbility,
		"Power": model.LayerPTModify, "Toughness": model.LayerPTModify, "Controller": model.LayerControl,
	}
	for field := range reflect.TypeFor[model.Characteristics]().Fields() {
		if layers[field.Name] == 0 {
			t.Errorf("Characteristics.%s: no layer, want one", field.Name)
		}
	}
	for name, layer := range layers {
		var read model.LayerSet
		o := model.Object{ID: 1, Kind: model.ObjectKindPermanent}.As(model.Characteristics{}, 0, &read)
		method := reflect.ValueOf(o).MethodByName(name)
		if !method.IsValid() {
			t.Fatalf("Object has no method %s", name)
		}
		method.Call(nil)
		if !read.Has(layer) {
			t.Errorf("%s: layers noted = %b, want %d among them", name, read, layer)
		}
	}
}
