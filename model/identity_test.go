package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule903_4_ACardsColorIdentityCountsEveryPartOfIt checks 903.4: a card's color identity has the colors of the mana symbols in its mana cost and rules text, and of its color indicator,
// those of its back face (903.4d) and of its alternative characteristics (903.4e) included, reminder text ignored (903.4c).
// The mana a basic land type lets a land produce isn't in it: 903.5d is its rule.
func TestRule903_4_ACardsColorIdentityCountsEveryPartOfIt(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		card string
		want model.Colors
	}{
		{name: "a_white_mana_cost", card: "Thalia, Guardian of Thraben", want: model.NewColors(model.ColorWhite)},
		{name: "a_colorless_card", card: "Graaz, Unstoppable Juggernaut"},
		{name: "a_color_indicator", card: "Rograkh, Son of Rohgahh", want: model.NewColors(model.ColorRed)},
		{name: "the_color_indicator_of_a_back_face", card: "Archangel Avacyn", want: model.NewColors(model.ColorWhite, model.ColorRed)},
		{name: "the_mana_cost_of_a_back_face", card: "Valentin, Dean of the Vein", want: model.NewColors(model.ColorBlack, model.ColorGreen)},
		{name: "both_halves_of_a_split_card", card: "Far // Away", want: model.NewColors(model.ColorBlue, model.ColorBlack)},
		{name: "a_mana_symbol_in_rules_text", card: "Lieutenant Hikaru Sulu", want: model.NewColors(model.ColorGreen, model.ColorBlue)},
		{name: "the_rules_text_of_a_land", card: "Castle Vantress", want: model.NewColors(model.ColorBlue)},
		{name: "a_phyrexian_mana_symbol", card: "Dismember", want: model.NewColors(model.ColorBlack)},
		{name: "a_prototype", card: "Phyrexian Fleshgorger", want: model.NewColors(model.ColorBlack)},
		{name: "colorless_mana_in_rules_text", card: "Sol Ring"},
		{name: "a_symbol_in_reminder_text_alone", card: "Trinisphere"},
		{name: "a_basic_land", card: "Forest"},
		{name: "two_basic_land_types", card: "Breeding Pool"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := oracleCardNamed(t, tc.card).ColorIdentity(); got != tc.want {
				t.Errorf("ColorIdentity() of %s = %b, want %b", tc.card, got, tc.want)
			}
		})
	}
}

// TestRule903_4_AHybridManaSymbolInRulesTextGivesBothItsColors checks 903.4, 107.4e: Alesha, Who Smiles at Death, a {2}{R} card whose ability costs {W/B}{W/B}, is red, white and black in its color identity.
// No card of the catalog has in its rules text a hybrid or Phyrexian symbol of a color its mana cost lacks, so the card is written here.
func TestRule903_4_AHybridManaSymbolInRulesTextGivesBothItsColors(t *testing.T) {
	t.Parallel()

	alesha := model.Permanent(model.CopiableValues{
		Name:     "Alesha, Who Smiles at Death",
		ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorRed: 1}},
		Oracle:   "First strike\nWhenever Alesha attacks, you may pay {W/B}{W/B}. If you do, return target creature card with power 2 or less from your graveyard to the battlefield tapped and attacking.",
	})

	if got, want := alesha.ColorIdentity(), model.NewColors(model.ColorWhite, model.ColorBlack, model.ColorRed); got != want {
		t.Errorf("ColorIdentity() = %b, want %b", got, want)
	}
}

// TestRule903_4_TheColorsACharacteristicDefiningAbilityDefinesAreInTheColorIdentity checks 903.4, 604.3: Transguild Courier, a {4} creature that "is all colors", has all five in its color identity.
func TestRule903_4_TheColorsACharacteristicDefiningAbilityDefinesAreInTheColorIdentity(t *testing.T) {
	t.Parallel()

	allColors := model.NewColors(model.ColorWhite, model.ColorBlue, model.ColorBlack, model.ColorRed, model.ColorGreen)
	courier := model.Permanent(model.CopiableValues{
		Name:     "Transguild Courier",
		ManaCost: model.ManaCost{Generic: 4},
		Oracle:   "Transguild Courier is all colors.",
		Abilities: []model.Ability{model.Static{
			Effect:                 model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{This: true}}, Mods: []model.Mod{model.SetColors{Colors: allColors}}},
			CharacteristicDefining: true,
		}},
	})

	if got := courier.ColorIdentity(); got != allColors {
		t.Errorf("ColorIdentity() = %b, want %b", got, allColors)
	}
}

// TestRule903_4_TheColorsAnotherStaticAbilityGivesAreNotInTheColorIdentity checks 903.4, 604.3a(3): Witness Protection, a {U} Aura that makes the creature it enchants green and white,
// is blue alone in its color identity.
func TestRule903_4_TheColorsAnotherStaticAbilityGivesAreNotInTheColorIdentity(t *testing.T) {
	t.Parallel()

	blue := model.NewColors(model.ColorBlue)
	witnessProtection := model.Permanent(model.CopiableValues{
		Name:     "Witness Protection",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}},
		Oracle: "Enchant creature\nEnchanted creature loses all abilities and is a green and white Citizen creature with base power and toughness 1/1 named Legitimate Businessperson. " +
			"(It loses all other colors, card types, creature types, and names.)",
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
			Mods:    []model.Mod{model.SetColors{Colors: model.NewColors(model.ColorGreen, model.ColorWhite)}},
		}}},
	})

	if got := witnessProtection.ColorIdentity(); got != blue {
		t.Errorf("ColorIdentity() = %b, want %b", got, blue)
	}
}
