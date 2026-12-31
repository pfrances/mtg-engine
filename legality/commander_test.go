package legality_test

import (
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/legality"
)

const (
	thalia  = "Thalia, Guardian of Thraben" // a white legendary creature
	surfer  = "Silver Surfer, Galactus's Herald"
	elmar   = "Elmar, Ulvenwald Informant"  // red and green, partner—Friends forever
	sophina = "Sophina, Spearsage Deserter" // red and white, partner—Friends forever

	jaheira, raisedByGiants = "Jaheira, Friend of the Forest", "Raised by Giants" // a green creature that chooses a Background, and a green legendary Background
)

// thaliaDeck returns a Commander deck of Thalia and the other cards.
func thaliaDeck(others ...[]string) legality.Deck {
	return legality.Deck{Commanders: []string{thalia}, Main: cardList(others...)}
}

// TestRule903_3_ALegendaryVehicleOrSpacecraftLeadsACommanderDeck checks 903.3: a deck led by a legendary Vehicle card, or by a legendary Spacecraft card with a power and toughness box,
// breaks no rule of its commander.
func TestRule903_3_ALegendaryVehicleOrSpacecraftLeadsACommanderDeck(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		deck legality.Deck
		want []found
	}{
		// Skysovereign is colorless, so no basic land fills its deck (903.5d): the deck is left short.
		{name: "a_vehicle", deck: legality.Deck{Commanders: []string{"Skysovereign, Consul Flagship"}}, want: []found{{Rule: "903.5a"}}},
		{name: "a_spacecraft", deck: legality.Deck{Commanders: []string{"Shuttlecraft Galileo"}, Main: copies("Plains", 99)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mustCheck(t, legality.Commander, tc.deck)

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Check(Commander, a deck led by %s) mismatch (-want +got):\n%s", tc.deck.Commanders[0], diff)
			}
		})
	}
}

// TestRule903_5a_ACommanderDeckHasExactlyOneHundredCardsIncludingItsCommander checks 903.5a and 702.124b: a Commander deck has 100 cards, its commanders counted.
func TestRule903_5a_ACommanderDeckHasExactlyOneHundredCardsIncludingItsCommander(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		deck legality.Deck
		want []found
	}{
		{name: "one_commander_and_99", deck: thaliaDeck(copies("Plains", 99)), want: nil},
		{name: "one_commander_and_98", deck: thaliaDeck(copies("Plains", 98)), want: []found{{Rule: "903.5a"}}},
		{name: "one_commander_and_100", deck: thaliaDeck(copies("Plains", 100)), want: []found{{Rule: "903.5a"}}},
		{name: "two_commanders_and_98", deck: legality.Deck{Commanders: []string{elmar, sophina}, Main: copies("Mountain", 98)}, want: nil},
		{name: "two_commanders_and_99", deck: legality.Deck{Commanders: []string{elmar, sophina}, Main: copies("Mountain", 99)}, want: []found{{Rule: "702.124b"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mustCheck(t, legality.Commander, tc.deck)

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Check(Commander, %s) mismatch (-want +got):\n%s", tc.name, diff)
			}
		})
	}
}

// TestRule903_5b_ACommanderDeckHasOneOfEachCardExceptBasicLands checks 903.5b: each card but a basic land has a different name from the others, the commander's included.
func TestRule903_5b_ACommanderDeckHasOneOfEachCardExceptBasicLands(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		deck legality.Deck
		want []found
	}{
		{name: "one_of_a_card", deck: thaliaDeck([]string{"Swords to Plowshares"}, copies("Plains", 98)), want: nil},
		{name: "two_of_a_nonbasic_land", deck: thaliaDeck(copies("Ancient Tomb", 2), copies("Plains", 97)), want: []found{{Rule: "903.5b", Cards: []string{"Ancient Tomb"}}}},
		{name: "two_of_a_card", deck: thaliaDeck(copies("Swords to Plowshares", 2), copies("Plains", 97)), want: []found{{Rule: "903.5b", Cards: []string{"Swords to Plowshares"}}}},
		{name: "the_commander_again", deck: thaliaDeck([]string{thalia}, copies("Plains", 98)), want: []found{{Rule: "903.5b", Cards: []string{thalia}}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mustCheck(t, legality.Commander, tc.deck)

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Check(Commander, %s) mismatch (-want +got):\n%s", tc.name, diff)
			}
		})
	}
}

// TestRule903_5c_EveryCardIsWithinTheColorIdentityOfTheCommanders checks 903.5c, 903.4 and 702.124c: each card's color identity is within the commander's, or the two commanders' together.
func TestRule903_5c_EveryCardIsWithinTheColorIdentityOfTheCommanders(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		deck legality.Deck
		want []found
	}{
		{name: "a_card_of_the_identity", deck: thaliaDeck([]string{"Swords to Plowshares"}, copies("Plains", 98)), want: nil},
		{name: "a_card_of_another_color", deck: thaliaDeck([]string{"Heartless Act"}, copies("Plains", 98)), want: []found{{Rule: "903.5c", Cards: []string{"Heartless Act"}}}},
		{name: "a_phyrexian_mana_symbol", deck: thaliaDeck([]string{"Dismember"}, copies("Plains", 98)), want: []found{{Rule: "903.5c", Cards: []string{"Dismember"}}}},
		{name: "a_mana_symbol_in_rules_text", deck: thaliaDeck([]string{"Castle Vantress"}, copies("Plains", 98)), want: []found{{Rule: "903.5c", Cards: []string{"Castle Vantress"}}}},
		{name: "a_mana_symbol_in_reminder_text", deck: thaliaDeck([]string{"Trinisphere"}, copies("Plains", 98)), want: nil},
		{name: "a_colorless_card", deck: thaliaDeck([]string{"Ancient Tomb"}, copies("Plains", 98)), want: nil},
		{name: "a_card_of_a_gold_identity", deck: thaliaDeck([]string{"Shiko, Paragon of the Way"}, copies("Plains", 98)), want: []found{{Rule: "903.5c", Cards: []string{"Shiko, Paragon of the Way"}}}},
		{
			name: "a_card_of_one_of_two_commanders",
			deck: legality.Deck{Commanders: []string{elmar, sophina}, Main: cardList([]string{"Swords to Plowshares", "Heartless Act"}, copies("Mountain", 96))},
			want: []found{{Rule: "903.5c", Cards: []string{"Heartless Act"}}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mustCheck(t, legality.Commander, tc.deck)

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Check(Commander, %s) mismatch (-want +got):\n%s", tc.name, diff)
			}
		})
	}
}

// TestRule903_4_TheCommandersColorIdentityIsItsCards checks 903.4 through the deck check: a commander's color identity has the mana symbols of its rules text, its color indicator and its back face (903.4d),
// and a colorless commander has none (903.5c).
func TestRule903_4_TheCommandersColorIdentityIsItsCards(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		commander string
		cards     []string
		want      []found
	}{
		{name: "its_rules_text", commander: "Lieutenant Hikaru Sulu", cards: []string{"Counterspell", "Abrade"}, want: []found{{Rule: "903.5c", Cards: []string{"Abrade"}}}},
		{name: "its_color_indicator", commander: "Rograkh, Son of Rohgahh", cards: []string{"Abrade", "Heartless Act"}, want: []found{{Rule: "903.5c", Cards: []string{"Heartless Act"}}}},
		{name: "its_back_faces_color_indicator", commander: "Archangel Avacyn", cards: []string{"Abrade", "Swords to Plowshares"}},
		{name: "its_back_faces_mana_cost", commander: "Valentin, Dean of the Vein", cards: []string{"Heartless Act", "Beast Within"}},
		{name: "a_colorless_commander", commander: "Graaz, Unstoppable Juggernaut", cards: []string{"Sol Ring", "Abrade"}, want: []found{{Rule: "903.5c", Cards: []string{"Abrade"}}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mustCheck(t, legality.Commander, legality.Deck{Commanders: []string{tc.commander}, Main: tc.cards})

			want := append([]found{{Rule: "903.5a"}}, tc.want...) // the deck is those cards alone
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("Check(Commander, the deck of %s) mismatch (-want +got):\n%s", tc.commander, diff)
			}
		})
	}
}

// TestRule903_5d_ACardWithABasicLandTypeProducesOnlyColorsOfTheIdentity checks 903.5d: a card with a basic land type is in a deck only if each color of mana it could produce is in the commander's color identity,
// though a basic land has no color in its own.
func TestRule903_5d_ACardWithABasicLandTypeProducesOnlyColorsOfTheIdentity(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		deck legality.Deck
		want []found
	}{
		{name: "a_land_of_the_identity", deck: thaliaDeck(copies("Plains", 99)), want: nil},
		{name: "a_land_of_another_color", deck: thaliaDeck([]string{"Forest"}, copies("Plains", 98)), want: []found{{Rule: "903.5d", Cards: []string{"Forest"}}}},
		{name: "many_lands_of_another_color", deck: thaliaDeck(copies("Forest", 3), copies("Island", 2), copies("Plains", 94)), want: []found{{Rule: "903.5d", Cards: []string{"Forest", "Island"}}}},
		{name: "a_dual_land_with_another_color", deck: thaliaDeck([]string{"Breeding Pool"}, copies("Plains", 98)), want: []found{{Rule: "903.5d", Cards: []string{"Breeding Pool"}}}},
		{name: "a_land_with_no_basic_land_type", deck: thaliaDeck([]string{"Reliquary Tower"}, copies("Plains", 98)), want: nil},
		{name: "a_colorless_commander_and_a_basic_land", deck: legality.Deck{Commanders: []string{surfer}, Main: copies("Forest", 99)}, want: []found{{Rule: "903.5d", Cards: []string{"Forest"}}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mustCheck(t, legality.Commander, tc.deck)

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Check(Commander, %s) mismatch (-want +got):\n%s", tc.name, diff)
			}
		})
	}
}

// TestRule903_5f_ACommanderDeckHasNoSideboard checks 903.5f.
func TestRule903_5f_ACommanderDeckHasNoSideboard(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		sideboard []string
		want      []found
	}{
		{name: "no_sideboard", sideboard: nil, want: nil},
		{name: "a_sideboard", sideboard: []string{"Plains", "Swords to Plowshares", "Plains"}, want: []found{{Rule: "903.5f", Cards: []string{"Plains", "Swords to Plowshares"}}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			deck := thaliaDeck(copies("Plains", 99))
			deck.Sideboard = tc.sideboard

			got := mustCheck(t, legality.Commander, deck)

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Check(Commander, %s) mismatch (-want +got):\n%s", tc.name, diff)
			}
		})
	}
}

// TestRule903_3_ACommanderDeckIsLedByCommandersThatCanBeOnes checks 903.3, 702.124a and 702.124g with the engine's own checks: a legendary creature card, or two that a partner ability pairs, and no more than two.
func TestRule903_3_ACommanderDeckIsLedByCommandersThatCanBeOnes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		commanders []string
		land       string // a basic land of the commanders' color identity
		want       []found
	}{
		{name: "no_commander", commanders: nil, land: "Plains", want: []found{{Rule: "903.3"}}},
		{name: "not_legendary", commanders: []string{"Grizzly Bears"}, land: "Forest", want: []found{{Rule: "903.3", Cards: []string{"Grizzly Bears"}}}},
		{name: "a_pair", commanders: []string{elmar, sophina}, land: "Mountain", want: nil},
		{name: "a_commander_and_a_background", commanders: []string{jaheira, raisedByGiants}, land: "Forest", want: nil},
		{name: "a_background_alone", commanders: []string{raisedByGiants}, land: "Forest", want: []found{{Rule: "702.124k", Cards: []string{raisedByGiants}}}},
		{name: "a_pair_that_cant_pair", commanders: []string{thalia, surfer}, land: "Plains", want: []found{{Rule: "702.124a", Cards: []string{thalia, surfer}}}},
		{name: "an_unknown_commander_and_a_card_that_cant_be_one", commanders: []string{"Not A Card", "Grizzly Bears"}, land: "Forest", want: []found{{Rule: "", Cards: []string{"Not A Card"}}, {Rule: "903.3", Cards: []string{"Grizzly Bears"}}}},
		{name: "three_commanders", commanders: []string{elmar, sophina, thalia}, land: "Mountain", want: []found{{Rule: "702.124g", Cards: []string{elmar, sophina, thalia}}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mustCheck(t, legality.Commander, legality.Deck{Commanders: tc.commanders, Main: copies(tc.land, 100-len(tc.commanders))})

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Check(Commander, commanders %q) mismatch (-want +got):\n%s", tc.commanders, diff)
			}
		})
	}
}

// TestCheckReportsEveryViolationOfACommanderDeck checks the decision of #40: a Commander deck with several problems has each reported, in the order of the checks.
func TestCheckReportsEveryViolationOfACommanderDeck(t *testing.T) {
	t.Parallel()

	deck := thaliaDeck([]string{"Heartless Act", "Heartless Act", "Forest", "Not A Card"}, copies("Plains", 50))
	deck.Sideboard = []string{"Plains"}

	got := mustCheck(t, legality.Commander, deck)

	want := []found{
		{Rule: "", Cards: []string{"Not A Card"}},
		{Rule: "903.5a"},
		{Rule: "903.5b", Cards: []string{"Heartless Act"}},
		{Rule: "903.5c", Cards: []string{"Heartless Act"}},
		{Rule: "903.5d", Cards: []string{"Forest"}},
		{Rule: "903.5f", Cards: []string{"Plains"}},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Check(Commander, a deck with six problems) mismatch (-want +got):\n%s", diff)
	}
}

// TestRule903_12_ABrawlDeckHasSixtyCardsAndOneBasicLandTypeForAColorlessCommander checks 903.12d and 903.12e: a Brawl deck has exactly 60 cards including its commander, and with a commander of no color
// any number of basic lands of one basic land type, the other rules of a Commander deck applying as they do (903.12a).
func TestRule903_12_ABrawlDeckHasSixtyCardsAndOneBasicLandTypeForAColorlessCommander(t *testing.T) {
	t.Parallel()

	const snapshot = `{
		"Plains": {"standardbrawl": "legal"},
		"Forest": {"standardbrawl": "legal"},
		"Mountain": {"standardbrawl": "legal"},
		"Swords to Plowshares": {"standardbrawl": "legal"},
		"Dryad Arbor": {"standardbrawl": "legal"},
		"Thalia, Guardian of Thraben": {"standardbrawl": "legal"},
		"Silver Surfer, Galactus's Herald": {"standardbrawl": "legal"},
		"Elmar, Ulvenwald Informant": {"standardbrawl": "legal"},
		"Sophina, Spearsage Deserter": {"standardbrawl": "legal"}
	}`
	tests := []struct {
		name string
		deck legality.Deck
		want []found
	}{
		{name: "sixty_cards", deck: thaliaDeck(copies("Plains", 59)), want: nil},
		{name: "fifty_nine_cards", deck: thaliaDeck(copies("Plains", 58)), want: []found{{Rule: "903.12d"}}},
		{name: "sixty_one_cards", deck: thaliaDeck(copies("Plains", 60)), want: []found{{Rule: "903.12d"}}},
		{name: "a_pair_and_sixty_cards", deck: legality.Deck{Commanders: []string{elmar, sophina}, Main: copies("Mountain", 58)}, want: nil},
		{name: "a_singleton_rule", deck: thaliaDeck(copies("Swords to Plowshares", 2), copies("Plains", 57)), want: []found{{Rule: "903.5b", Cards: []string{"Swords to Plowshares"}}}},
		{name: "a_colorless_commander_and_one_land_type", deck: legality.Deck{Commanders: []string{surfer}, Main: copies("Forest", 59)}, want: nil},
		{
			name: "a_colorless_commander_and_two_land_types",
			deck: legality.Deck{Commanders: []string{surfer}, Main: cardList(copies("Forest", 30), copies("Mountain", 29))},
			want: []found{{Rule: "903.12e", Cards: []string{"Forest", "Mountain"}}},
		},
		{
			name: "a_colorless_commander_and_a_nonbasic_land_with_a_basic_land_type",
			deck: legality.Deck{Commanders: []string{surfer}, Main: cardList([]string{"Dryad Arbor"}, copies("Mountain", 58))},
			want: []found{{Rule: "903.5c", Cards: []string{"Dryad Arbor"}}, {Rule: "903.5d", Cards: []string{"Dryad Arbor"}}},
		},
		{name: "a_commander_of_a_color_and_a_land_of_another", deck: thaliaDeck([]string{"Forest"}, copies("Plains", 58)), want: []found{{Rule: "903.5d", Cards: []string{"Forest"}}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mustCheckWith(t, legality.Brawl, tc.deck, snapshot)

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Check(Brawl, %s) mismatch (-want +got):\n%s", tc.name, diff)
			}
		})
	}
}

// TestRule903_12c_ABrawlDeckIsLedByACommanderOf903_12c checks 903.12c, 903.3: the rule a Brawl deck breaks without a commander that can be one is 903.12c, and a Commander deck's is 903.3;
// a legendary planeswalker card, Teferi, Time Raveler, may lead a Brawl deck and may not lead a Commander deck.
func TestRule903_12c_ABrawlDeckIsLedByACommanderOf903_12c(t *testing.T) {
	t.Parallel()

	const snapshot = `{
		"Plains": {"standardbrawl": "legal", "commander": "legal"},
		"Teferi, Time Raveler": {"standardbrawl": "legal", "commander": "legal"},
		"Forest": {"standardbrawl": "legal", "commander": "legal"},
		"Grizzly Bears": {"standardbrawl": "legal", "commander": "legal"}
	}`
	tests := []struct {
		name       string
		format     legality.Format
		size       int
		land       string // a basic land of the commanders' color identity
		commanders []string
		want       []found
	}{
		{name: "no_commander_in_brawl", format: legality.Brawl, size: 60, land: "Plains", want: []found{{Rule: "903.12c"}}},
		{name: "no_commander_in_commander", format: legality.Commander, size: 100, land: "Plains", want: []found{{Rule: "903.3"}}},
		{name: "a_card_that_cant_be_a_commander", format: legality.Brawl, size: 60, land: "Forest", commanders: []string{"Grizzly Bears"}, want: []found{{Rule: "903.12c", Cards: []string{"Grizzly Bears"}}}},
		{name: "a_planeswalker_in_brawl", format: legality.Brawl, size: 60, land: "Plains", commanders: []string{"Teferi, Time Raveler"}},
		{name: "a_planeswalker_in_commander", format: legality.Commander, size: 100, land: "Plains", commanders: []string{"Teferi, Time Raveler"}, want: []found{{Rule: "903.3", Cards: []string{"Teferi, Time Raveler"}}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mustCheckWith(t, tc.format, legality.Deck{Commanders: tc.commanders, Main: copies(tc.land, tc.size-len(tc.commanders))}, snapshot)

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Check(%v, commanders %q) mismatch (-want +got):\n%s", tc.format, tc.commanders, diff)
			}
		})
	}
}

// TestCheckAcceptsALegalDeckOfEachFormat checks that a legal deck of each format has no violation, as the engine would start a game with (the checks of #40).
func TestCheckAcceptsALegalDeckOfEachFormat(t *testing.T) {
	t.Parallel()

	const snapshot = `{
		"Grizzly Bears": {"standard": "legal", "pioneer": "legal", "modern": "legal", "legacy": "legal", "vintage": "legal", "pauper": "legal"},
		"Forest": {"standard": "legal", "pioneer": "legal", "modern": "legal", "legacy": "legal", "vintage": "legal", "pauper": "legal", "commander": "legal", "standardbrawl": "legal"},
		"Dismember": {"standard": "legal", "pioneer": "legal", "modern": "legal", "legacy": "legal", "vintage": "legal", "pauper": "legal"},
		"Mountain": {"commander": "legal"},
		"Plains": {"commander": "legal"},
		"Swords to Plowshares": {"commander": "legal"},
		"Arcane Signet": {"commander": "legal"},
		"Elmar, Ulvenwald Informant": {"commander": "legal"},
		"Sophina, Spearsage Deserter": {"commander": "legal"},
		"Fynn, the Fangbearer": {"standardbrawl": "legal"},
		"Llanowar Elves": {"standardbrawl": "legal"}
	}`
	tests := []struct {
		format legality.Format
		deck   legality.Deck
	}{
		{format: legality.Constructed, deck: legality.Deck{Main: cardList(copies("Grizzly Bears", 4), copies("Forest", 56)), Sideboard: copies("Dismember", 4)}},
		{format: legality.Limited, deck: legality.Deck{Main: cardList(copies("Grizzly Bears", 8), copies("Forest", 32))}},
		{format: legality.Commander, deck: legality.Deck{Commanders: []string{elmar, sophina}, Main: cardList([]string{"Swords to Plowshares", "Arcane Signet"}, copies("Mountain", 40), copies("Forest", 30), copies("Plains", 26))}},
		{format: legality.Brawl, deck: legality.Deck{Commanders: []string{"Fynn, the Fangbearer"}, Main: cardList([]string{"Llanowar Elves"}, copies("Forest", 58))}},
	}
	for _, f := range []legality.Format{legality.Standard, legality.Pioneer, legality.Modern, legality.Legacy, legality.Vintage, legality.Pauper} {
		tests = append(tests, struct {
			format legality.Format
			deck   legality.Deck
		}{format: f, deck: legality.Deck{Main: cardList(copies("Grizzly Bears", 4), copies("Forest", 56)), Sideboard: copies("Dismember", 4)}})
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("format_%d", tc.format), func(t *testing.T) {
			t.Parallel()

			if got := mustCheckWith(t, tc.format, tc.deck, snapshot); got != nil {
				t.Errorf("Check(format %d, a legal deck) = %v, want none", tc.format, got)
			}
		})
	}
}
