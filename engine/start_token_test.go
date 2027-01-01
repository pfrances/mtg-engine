package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule111_10a_ATreasureOfAStartIsSacrificedForMana checks that a start states a Treasure by its value (111.3, 111.10a): it is sacrificed for mana, and,
// a token off the battlefield, ceases to exist (111.7).
func TestRule111_10a_ATreasureOfAStartIsSacrificedForMana(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startInMainPhase(engine.Permanent{Token: model.TreasureToken()}))
	const treasure = 1

	if o, _ := g.Object(treasure); o.Name != "Treasure Token" || !o.Token || !o.Subtypes.Has("Treasure") {
		t.Fatalf("Object(1) = %+v, want a Treasure token", o)
	}
	if err := g.TapForMana(0, treasure, engine.ManaChoice{Color: model.ColorRed}); err != nil {
		t.Fatalf("TapForMana(0, Treasure, red) returned unexpected error: %v", err)
	}
	if got := g.ManaInPool(0, model.ColorRed); got != 1 {
		t.Errorf("red mana in player 0's pool = %d, want 1", got)
	}
	if got := g.Graveyard(0); len(got) != 0 {
		t.Errorf("Graveyard(0) = %v, want none: the token ceased to exist", names(g, got))
	}
}

// TestRule111_3_AStartStatesTwoTokensOfOneSubtype checks that a start's tokens are what each says it is (111.3), a name being no key: Scute Swarm's Insect
// and Overlord of the Mistmoors', both named Insect Token (111.4).
func TestRule111_3_AStartStatesTwoTokensOfOneSubtype(t *testing.T) {
	t.Parallel()

	green := model.CreatureToken(1, 1, model.NewColors(model.ColorGreen), "Insect")
	white := model.CreatureToken(2, 1, model.NewColors(model.ColorWhite), "Insect").With(model.KeywordFlying)
	g := mustStartAt(t, engine.Config{}, startInMainPhase(engine.Permanent{Token: green}, engine.Permanent{Token: white}))

	tests := []struct {
		id               model.ObjectID
		power, toughness int
		colors           model.Colors
		flying           bool
	}{
		{id: 1, power: 1, toughness: 1, colors: model.NewColors(model.ColorGreen)},
		{id: 2, power: 2, toughness: 1, colors: model.NewColors(model.ColorWhite), flying: true},
	}
	for _, tc := range tests {
		o, _ := g.Object(tc.id)
		if o.Name != "Insect Token" || g.Power(tc.id) != tc.power || g.Toughness(tc.id) != tc.toughness || o.Colors != tc.colors || o.Keywords.Has(model.KeywordFlying) != tc.flying {
			t.Errorf("Object(%d) = %q %d/%d of colors %b, flying %t, want an Insect Token %d/%d of colors %b, flying %t",
				tc.id, o.Name, g.Power(tc.id), g.Toughness(tc.id), o.Colors, o.Keywords.Has(model.KeywordFlying), tc.power, tc.toughness, tc.colors, tc.flying)
		}
	}
}

// TestRule111_3_ASharkOfAStartAttacks checks that a 5/5 flying Shark token a start states, as Shark Typhoon creates one with X 5 (111.3), attacks.
func TestRule111_3_ASharkOfAStartAttacks(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startAt(model.StepDeclareAttackers, engine.Permanent{Token: shark()}))

	mustDeclareAttackers(t, g, model.Attack{Attacker: 1, Defender: 1})
	mustPassUntil(t, g, 3, model.StepEndOfCombat)
	if got, want := g.Life(1), 15; got != want {
		t.Errorf("Life(1) = %d, want %d", got, want)
	}
}

// TestRule707_2_ATokenCopyOfACardOfAStart checks that a start states a token that is a copy of a card by the card's name: it has the card's copiable values,
// mana cost included (707.2), and is a token (111.1).
func TestRule707_2_ATokenCopyOfACardOfAStart(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startInMainPhase(engine.Permanent{TokenCopyOf: "Grizzly Bears"}))

	o, _ := g.Object(1)
	if o.Name != "Grizzly Bears" || !o.Token || o.ManaValue != 2 || o.Power != 2 {
		t.Errorf("Object(1) = %q token %t, mana value %d, power %d, want a token Grizzly Bears of mana value 2 and power 2", o.Name, o.Token, o.ManaValue, o.Power)
	}
}

// TestRule111_1_AStartsTokenIsATokenForAFilter checks that the token a start states is one a static ability about tokens covers, and a card isn't (111.1):
// Intangible Virtue gets the Shark +1/+1 and vigilance.
func TestRule111_1_AStartsTokenIsATokenForAFilter(t *testing.T) {
	t.Parallel()

	virtue := model.Permanent(model.CopiableValues{
		Name: "Intangible Virtue", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Token: true, Controller: model.You()}},
			Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}, model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordVigilance)}},
		}}},
	})
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, virtue)},
		startInMainPhase(engine.Permanent{Token: shark()}, engine.Permanent{Card: "Grizzly Bears"}, engine.Permanent{Card: "Intangible Virtue"}))

	if token, bears := g.Power(1), g.Power(2); token != 6 || bears != 2 {
		t.Errorf("Power(Shark), Power(Grizzly Bears) = %d, %d, want 6 and 2", token, bears)
	}
}

// TestRule111_10i_AnIncubatorTokenOfAStartWithItsBackFaceUp checks that a start states a double-faced token with its back face up, with the counters on it:
// an Incubator token transformed (111.10i).
func TestRule111_10i_AnIncubatorTokenOfAStartWithItsBackFaceUp(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startInMainPhase(
		engine.Permanent{Token: model.IncubatorToken(), BackFaceUp: true, Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 2)}))

	o, _ := g.Object(1)
	if o.Name != "Phyrexian Token" || !o.Transformed || g.Power(1) != 2 {
		t.Errorf("Object(1) = %q transformed %t, power %d, want a transformed Phyrexian Token of power 2", o.Name, o.Transformed, g.Power(1))
	}
}

// TestNewGameAtComesToTheSameGameFromTheSameTokens checks that a start with tokens comes to the same game each time, and that a clone plays on as the game does (#262):
// the Treasure is sacrificed for mana in both, and each act of the game is replayed (engine.Checks.Replay).
func TestNewGameAtComesToTheSameGameFromTheSameTokens(t *testing.T) {
	t.Parallel()

	start := startInMainPhase(engine.Permanent{Token: model.TreasureToken()}, engine.Permanent{Token: shark()}, engine.Permanent{TokenCopyOf: "Grizzly Bears"})
	a := mustStartAt(t, engine.Config{}, start)
	b := mustStartAt(t, engine.Config{}, start)
	if a.Fingerprint() != b.Fingerprint() {
		t.Fatalf("Fingerprint() =\n%v\nwant\n%v", a.Fingerprint(), b.Fingerprint())
	}
	clone := a.Clone()
	for _, g := range []*engine.Game{a, clone} {
		if err := g.TapForMana(0, 1, engine.ManaChoice{Color: model.ColorRed}); err != nil {
			t.Fatalf("TapForMana(0, Treasure, red) returned unexpected error: %v", err)
		}
	}
	if a.Fingerprint() != clone.Fingerprint() {
		t.Errorf("the clone's Fingerprint() =\n%v\nwant\n%v", clone.Fingerprint(), a.Fingerprint())
	}
}

// TestNewGameAtRefusesATokenStatedWrong checks that NewGameAt refuses a permanent that doesn't say what it is in exactly one of Card, Token and TokenCopyOf,
// a token [model.Token.Check] refuses (110.4, 111.5), and a token entered under another player than its owner (111.2), none of them as
// the unknown card a start that states nothing would be (#262).
func TestNewGameAtRefusesATokenStatedWrong(t *testing.T) {
	t.Parallel()

	treasure := model.TreasureToken()
	tests := []struct {
		name      string
		permanent engine.Permanent
	}{
		{name: "none", permanent: engine.Permanent{}},
		{name: "card_and_token", permanent: engine.Permanent{Card: "Grizzly Bears", Token: treasure}},
		{name: "card_and_copy", permanent: engine.Permanent{Card: "Grizzly Bears", TokenCopyOf: "Hill Giant"}},
		{name: "token_and_copy", permanent: engine.Permanent{Token: treasure, TokenCopyOf: "Hill Giant"}},
		{name: "card_and_token_built_from_the_zero_value", permanent: engine.Permanent{Card: "Grizzly Bears", Token: model.Token{}.Also(model.CardTypeCreature).Named("Bear")}},
		{name: "card_and_token_with_no_name", permanent: engine.Permanent{Card: "Grizzly Bears", Token: model.NewToken(model.NewTypeSet(model.CardTypeArtifact), 0)}},
		{name: "instant_token", permanent: engine.Permanent{Token: model.NewToken(model.NewTypeSet(model.CardTypeInstant), 0, "Insect")}},
		{name: "token_with_no_name", permanent: engine.Permanent{Token: model.NewToken(model.NewTypeSet(model.CardTypeArtifact), 0)}},
		{name: "token_entered_under_another", permanent: engine.Permanent{Token: treasure, EnteredUnder: 1}},
		{name: "copy_entered_under_another", permanent: engine.Permanent{TokenCopyOf: "Grizzly Bears", EnteredUnder: 1}},
		{name: "copy_of_a_sorcery", permanent: engine.Permanent{TokenCopyOf: "Shatterskull Smashing"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := engine.NewGameAt(engine.Config{Format: model.FormatNoCommander, Catalog: mustCatalog(t)}, startInMainPhase(tc.permanent))

			if err == nil || errors.Is(err, engine.ErrUnknownCard) {
				t.Errorf("NewGameAt() error = %v, want the permanent refused for what it states", err)
			}
		})
	}
}

// TestNewGameAtRefusesATokenCopyOfACardTheCatalogDoesntHold checks that the copy of an unknown card is refused as the card is (ADR 0001).
func TestNewGameAtRefusesATokenCopyOfACardTheCatalogDoesntHold(t *testing.T) {
	t.Parallel()

	_, err := engine.NewGameAt(engine.Config{Format: model.FormatNoCommander, Catalog: mustCatalog(t)}, startInMainPhase(engine.Permanent{TokenCopyOf: "Nonesuch"}))

	if !errors.Is(err, engine.ErrUnknownCard) {
		t.Errorf("NewGameAt() error = %v, want %v", err, engine.ErrUnknownCard)
	}
}

// shark returns the 5/5 blue Shark creature token with flying that Shark Typhoon creates with X 5.
func shark() model.Token {
	return model.CreatureToken(5, 5, model.NewColors(model.ColorBlue), "Shark").With(model.KeywordFlying)
}
