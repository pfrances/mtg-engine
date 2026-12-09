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

// TestRule903_4_CommanderColorIdentityIsTheUnionOfTheCommanders checks 903.4, 702.124c, 903.4f: the color identity of a player's commanders is the combined color identities of the cards,
// none without a commander.
func TestRule903_4_CommanderColorIdentityIsTheUnionOfTheCommanders(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		commanders []string
		want       model.Colors
	}{
		{name: "none", want: 0},
		{name: "one", commanders: []string{thalia}, want: model.NewColors(model.ColorWhite)},
		{name: "two", commanders: []string{thalia, karador}, want: model.NewColors(model.ColorWhite, model.ColorBlack, model.ColorGreen)},
		{name: "the_same_twice", commanders: []string{karador, karador}, want: model.NewColors(model.ColorWhite, model.ColorBlack, model.ColorGreen)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var commanders []model.CopiableValues
			for _, name := range tc.commanders {
				commanders = append(commanders, cardNamed(t, name))
			}

			if got := model.CommanderColorIdentity(commanders...); got != tc.want {
				t.Errorf("CommanderColorIdentity(%q) = %v, want %v", tc.commanders, got, tc.want)
			}
		})
	}
}

// TestRule903_3_CommanderNotYetSupportedNamesTheVehiclesAndSpacecraftTheEngineRefuses checks 903.3: a legendary Vehicle card, or a legendary Spacecraft card with a power/toughness box, can be a commander,
// which the engine doesn't yet allow (#157); a Spacecraft card without one can't be a commander at all.
// No card of package cards is one yet, so the values are constructed: Shorikai, Genesis Engine's, and the type lines of the others.
func TestRule903_3_CommanderNotYetSupportedNamesTheVehiclesAndSpacecraftTheEngineRefuses(t *testing.T) {
	t.Parallel()

	legendary := model.NewSupertypeSet(model.SupertypeLegendary)
	shorikai := model.CopiableValues{
		Name: "Shorikai, Genesis Engine", Supertypes: legendary, Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("Vehicle"), Power: 8, Toughness: 8,
	}
	tests := []struct {
		name string
		card model.CopiableValues
		want bool
	}{
		{name: "shorikai_a_legendary_vehicle", card: shorikai, want: true},
		{name: "a_legendary_spacecraft_with_power_and_toughness", card: model.CopiableValues{Supertypes: legendary, Subtypes: model.ListOf("Spacecraft"), Power: 3, Toughness: 4}, want: true},
		{name: "a_legendary_spacecraft_without_power_and_toughness", card: model.CopiableValues{Supertypes: legendary, Subtypes: model.ListOf("Spacecraft")}, want: false},
		{name: "a_vehicle_that_is_not_legendary", card: model.CopiableValues{Subtypes: model.ListOf("Vehicle"), Power: 3, Toughness: 3}, want: false},
		{name: "a_legendary_creature", card: cardNamed(t, thalia), want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.card.CommanderNotYetSupported(); got != tc.want {
				t.Errorf("CommanderNotYetSupported() = %t, want %t", got, tc.want)
			}
		})
	}
}
