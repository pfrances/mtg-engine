package model_test

import (
	"testing"

	"mtg-engine/cards"
	"mtg-engine/model"
)

const (
	thalia, karador         = "Thalia, Guardian of Thraben", "Karador, Ghost Chieftain"
	rograkh, ishai          = "Rograkh, Son of Rohgahh", "Ishai, Ojutai Dragonspeaker"
	elmar, sophina          = "Elmar, Ulvenwald Informant", "Sophina, Spearsage Deserter"
	sylvia                  = "Sylvia Brightspear"
	jaheira, raisedByGiants = "Jaheira, Friend of the Forest", "Raised by Giants"
	susanForeman            = "Susan Foreman"
	theNinthDoctor          = "The Ninth Doctor"
	teferi                  = "Teferi, Time Raveler"
	skysovereign            = "Skysovereign, Consul Flagship"
	starshipEnterprise      = "Starship Enterprise"
	freyalise               = "Freyalise, Llanowar's Fury"
)

// oracleCardNamed returns the card of the catalog whose front face has the name.
func oracleCardNamed(t *testing.T, name string) *model.OracleCard {
	t.Helper()

	for _, c := range cards.All() {
		if c.Front().Name == name {
			return c
		}
	}
	t.Fatalf("cards.All() holds no card named %s", name)
	return nil
}

// cardNamed returns the copiable values of the front face of the named card.
func cardNamed(t *testing.T, name string) model.CopiableValues {
	t.Helper()

	return oracleCardNamed(t, name).Front()
}

// TestRule903_3_CommanderRuleBrokenNamesTheRuleACardBreaks checks 903.3, 903.12c and 702.124k: a card that can't be a commander breaks 903.3, or 903.12c in a Brawl game,
// except a legendary Background enchantment card, which breaks 702.124k alone in either, and can be one of two.
func TestRule903_3_CommanderRuleBrokenNamesTheRuleACardBreaks(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		card   string
		paired bool
		brawl  bool
		want   string
	}{
		{name: "a_legendary_creature", card: thalia, want: ""},
		{name: "a_nonlegendary_creature", card: "Grizzly Bears", want: "903.3"},
		{name: "a_noncreature", card: "Sol Ring", want: "903.3"},
		{name: "a_planeswalker", card: teferi, want: "903.3"},
		{name: "a_planeswalker_in_brawl", card: teferi, brawl: true, want: ""},
		{name: "a_nonlegendary_creature_in_brawl", card: "Grizzly Bears", brawl: true, want: "903.12c"},
		{name: "a_background_alone", card: raisedByGiants, want: "702.124k"},
		{name: "a_background_alone_in_brawl", card: raisedByGiants, brawl: true, want: "702.124k"},
		{name: "a_background_of_two", card: raisedByGiants, paired: true, want: ""},
		{name: "a_creature_that_chooses_a_background", card: jaheira, want: ""},
		{name: "a_legendary_vehicle", card: skysovereign, want: ""},
		{name: "a_legendary_vehicle_in_brawl", card: skysovereign, brawl: true, want: ""},
		{name: "a_nonlegendary_vehicle", card: "Cultivator's Caravan", want: "903.3"},
		{name: "a_legendary_spacecraft_with_a_power_and_toughness_box", card: starshipEnterprise, want: ""},
		{name: "a_legendary_spacecraft_with_a_box_in_brawl", card: starshipEnterprise, brawl: true, want: ""},
		{name: "a_nonlegendary_spacecraft_with_a_box", card: "Lumen-Class Frigate", want: "903.3"},
		{name: "a_planeswalker_that_can_be_your_commander", card: freyalise, want: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			v := cardNamed(t, tc.card)

			if got := v.CommanderRuleBroken(tc.paired, tc.brawl); got != tc.want {
				t.Errorf("CommanderRuleBroken(paired %t, brawl %t) of %s = %q, want %q", tc.paired, tc.brawl, tc.card, got, tc.want)
			}
		})
	}
}

// TestRule702_124k_PairRuleBrokenNamesTheRuleAPairBreaks checks 702.124a, 702.124f, 702.124j and 702.124k: two cards that no partner ability allows as commanders break 702.124k
// when either is a legendary Background enchantment card or has "choose a Background", 702.124j when both have "partner with" and don't name each other,
// 702.124f when each has a partner ability and they are not the same, and 702.124a otherwise.
func TestRule702_124k_PairRuleBrokenNamesTheRuleAPairBreaks(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		a, b string
		want string
	}{
		{name: "partner", a: rograkh, b: ishai, want: ""},
		{name: "choose_a_background", a: jaheira, b: raisedByGiants, want: ""},
		{name: "doctors_companion", a: susanForeman, b: theNinthDoctor, want: ""},
		{name: "two_cards_without_partner", a: thalia, b: karador, want: "702.124a"},
		{name: "partner_and_friends_forever", a: rograkh, b: elmar, want: "702.124f"},
		{name: "partner_and_partner_with", a: rograkh, b: sylvia, want: "702.124f"},
		{name: "partner_with_and_friends_forever", a: sylvia, b: elmar, want: "702.124f"},
		{name: "partner_with_naming_another_and_partner", a: sylvia, b: ishai, want: "702.124f"},
		{name: "doctors_companion_and_partner", a: susanForeman, b: rograkh, want: "702.124f"},
		{name: "partner_with_itself", a: sylvia, b: sylvia, want: "702.124j"},
		{name: "doctors_companion_and_itself", a: susanForeman, b: susanForeman, want: "702.124a"},
		{name: "doctor_and_a_card_without_doctors_companion", a: theNinthDoctor, b: thalia, want: "702.124a"},
		{name: "friends_forever_and_a_card_without_partner", a: elmar, b: thalia, want: "702.124a"},
		{name: "doctors_companion_and_a_card_that_is_no_doctor", a: susanForeman, b: thalia, want: "702.124a"},
		{name: "a_background_and_a_card_without_choose_a_background", a: raisedByGiants, b: thalia, want: "702.124k"},
		{name: "choose_a_background_and_a_card_that_is_no_background", a: jaheira, b: thalia, want: "702.124k"},
		{name: "doctors_companion_and_a_background", a: susanForeman, b: raisedByGiants, want: "702.124k"},
		{name: "a_background_and_a_partner", a: raisedByGiants, b: rograkh, want: "702.124k"},
		{name: "choose_a_background_and_a_partner", a: jaheira, b: rograkh, want: "702.124k"},
		{name: "two_backgrounds", a: raisedByGiants, b: raisedByGiants, want: "702.124k"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			a, b := cardNamed(t, tc.a), cardNamed(t, tc.b)

			if got := model.PairRuleBroken(a, b); got != tc.want {
				t.Errorf("PairRuleBroken(%s, %s) = %q, want %q", tc.a, tc.b, got, tc.want)
			}
			if got := model.PairRuleBroken(b, a); got != tc.want {
				t.Errorf("PairRuleBroken(%s, %s) = %q, want %q", tc.b, tc.a, got, tc.want)
			}
		})
	}
}

// TestRule903_3_ASpacecraftWithoutAPowerAndToughnessBoxIsNoCommander checks 903.3, 903.12c: The Eternity Elevator, a legendary Spacecraft card with no power/toughness box, can't be a commander.
// No card of package cards is such a Spacecraft, so the test gives it its printed type line.
func TestRule903_3_ASpacecraftWithoutAPowerAndToughnessBoxIsNoCommander(t *testing.T) {
	t.Parallel()

	elevator := model.CopiableValues{
		Name: "The Eternity Elevator", Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("Spacecraft"),
	}

	for brawl, want := range map[bool]string{false: "903.3", true: "903.12c"} {
		if got := elevator.CommanderRuleBroken(false, brawl); got != want {
			t.Errorf("CommanderRuleBroken(paired false, brawl %t) of The Eternity Elevator = %q, want %q", brawl, got, want)
		}
	}
}
