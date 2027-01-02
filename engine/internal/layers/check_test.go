package layers_test

import (
	"reflect"
	"testing"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// TestSameCharacteristicsComparesEveryField checks that the comparison the checks make of a cached object with one computed again sees each field of its characteristics (#248):
// a field it left out, as the copiable values a copy reads (707.2), would let a stale cache through.
func TestSameCharacteristicsComparesEveryField(t *testing.T) {
	t.Parallel()

	changes := map[string]func(c *layers.Characteristics){
		"Values":         func(c *layers.Characteristics) { c.Values = &cardtext.Face{} },
		"MV":             func(c *layers.Characteristics) { c.MV = layers.MVFront },
		"Name":           func(c *layers.Characteristics) { c.Name = "Grizzly Bears" },
		"Cost":           func(c *layers.Characteristics) { c.Cost.Generic = 1 },
		"Supertypes":     func(c *layers.Characteristics) { c.Supertypes = model.NewSupertypeSet(model.SupertypeLegendary) },
		"Types":          func(c *layers.Characteristics) { c.Types = model.NewTypeSet(model.CardTypeCreature) },
		"Subtypes":       func(c *layers.Characteristics) { c.Subtypes = model.ListOf("Bear") },
		"Keywords":       func(c *layers.Characteristics) { c.Keywords = model.NewKeywordSet(model.KeywordFlying) },
		"Restrictions":   func(c *layers.Characteristics) { c.Restrictions = 1 },
		"Abilities":      func(c *layers.Characteristics) { c.Abilities = []cardtext.Ability{{GrantedAt: 1}} },
		"LostAll":        func(c *layers.Characteristics) { c.LostAll = true },
		"Power":          func(c *layers.Characteristics) { c.Power = 2 },
		"Toughness":      func(c *layers.Characteristics) { c.Toughness = 2 },
		"Colors":         func(c *layers.Characteristics) { c.Colors = model.NewColors(model.ColorGreen) },
		"ColorIndicator": func(c *layers.Characteristics) { c.ColorIndicator = model.NewColors(model.ColorGreen) },
		"Enchant":        func(c *layers.Characteristics) { c.Enchant = &model.ObjectFilter{} },
		"EnchantPlayer":  func(c *layers.Characteristics) { c.EnchantPlayer = new(model.PlayerFilter) },
	}
	for _, f := range reflect.VisibleFields(reflect.TypeFor[layers.Characteristics]()) {
		change, ok := changes[f.Name]
		if !ok {
			t.Errorf("Characteristics.%s has no change in the test: add one, and compare it in SameCharacteristics", f.Name)
			continue
		}
		var a, b layers.Characteristics
		change(&b)
		if layers.SameCharacteristics(a, b) {
			t.Errorf("SameCharacteristics(characteristics that differ in %s) = true, want false", f.Name)
		}
	}
}
