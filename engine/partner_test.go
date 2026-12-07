package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// The tests of the commander pairs (702.124): player 1 has two commanders, and players 0 and 2 have one, so that a rule that is true of the first player,
// or of every player, can't pass for one that is true of the player with the pair.

const (
	rograkh, ishai                = "Rograkh, Son of Rohgahh", "Ishai, Ojutai Dragonspeaker"
	sylvia, khorvath              = "Sylvia Brightspear", "Khorvath Brightflame"
	elmar, sophina                = "Elmar, Ulvenwald Informant", "Sophina, Spearsage Deserter"
	jaheira, raisedByGiants       = "Jaheira, Friend of the Forest", "Raised by Giants"
	susanForeman, theNinthDoctor  = "Susan Foreman", "The Ninth Doctor"
	thalia, karador               = "Thalia, Guardian of Thraben", "Karador, Ghost Chieftain"
	pairedPlayer                  = engine.PlayerID(1)
	opponentOfThePair, otherAtrax = engine.PlayerID(0), engine.PlayerID(2)
)

// pairConfig returns the configuration of a three-player game of the format in which player 1 has the commanders, and the others have Atraxa.
func pairConfig(format engine.Format, commanders ...string) engine.Config {
	cfg := formatConfig(format, 3)
	cfg.Players[pairedPlayer].Commanders = commanders
	for p := range cfg.Players {
		cfg.Players[p].Library = []string{"Island", "Island", "Island", "Island", "Island", "Island", "Island", "Island"}
	}
	return cfg
}

// commanderNamed returns the object of player 1's command zone that is the named card.
func commanderNamed(t *testing.T, g *engine.Game, name string) engine.ObjectID {
	t.Helper()

	for _, id := range g.CommandZone(pairedPlayer) {
		if names(g, []engine.ObjectID{id})[0] == name {
			return id
		}
	}
	t.Fatalf("CommandZone(%d) = %q, want it to hold %s", pairedPlayer, names(g, g.CommandZone(pairedPlayer)), name)
	return 0
}

// cardNamed returns the commander of player 1 that is the named card.
func cardNamed(t *testing.T, g *engine.Game, name string) engine.CardID {
	t.Helper()

	for _, c := range g.Commanders(pairedPlayer) {
		if engine.CommanderName(g, c) == name {
			return c
		}
	}
	t.Fatalf("Commanders(%d) don't include %s", pairedPlayer, name)
	return 0
}

// TestRule702_124a_APairOfCommandersStartsInTheCommandZone checks 702.124a, 702.124b, 903.6: a player may designate two cards as their commanders when a partner ability allows it,
// whichever of partner, partner—Friends forever, partner with, choose a Background or Doctor's companion, in either order, and in a Commander game and a Brawl game alike
// (903.12a: Brawl uses the rules of Commander but for the modifications 903.12 lists, which has no word of partner);
// both begin the game in the command zone.
func TestRule702_124a_APairOfCommandersStartsInTheCommandZone(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		format     engine.Format
		commanders []string
	}{
		{name: "partner_commander", format: engine.FormatCommander, commanders: []string{rograkh, ishai}},
		{name: "partner_commander_reversed", format: engine.FormatCommander, commanders: []string{ishai, rograkh}},
		{name: "partner_brawl", format: engine.FormatBrawl, commanders: []string{rograkh, ishai}},
		{name: "partner_brawl_reversed", format: engine.FormatBrawl, commanders: []string{ishai, rograkh}},
		{name: "partner_with_commander", format: engine.FormatCommander, commanders: []string{sylvia, khorvath}},
		{name: "partner_with_commander_reversed", format: engine.FormatCommander, commanders: []string{khorvath, sylvia}},
		{name: "partner_with_brawl", format: engine.FormatBrawl, commanders: []string{sylvia, khorvath}},
		{name: "partner_with_brawl_reversed", format: engine.FormatBrawl, commanders: []string{khorvath, sylvia}},
		{name: "friends_forever_commander", format: engine.FormatCommander, commanders: []string{elmar, sophina}},
		{name: "friends_forever_commander_reversed", format: engine.FormatCommander, commanders: []string{sophina, elmar}},
		{name: "friends_forever_brawl", format: engine.FormatBrawl, commanders: []string{elmar, sophina}},
		{name: "friends_forever_brawl_reversed", format: engine.FormatBrawl, commanders: []string{sophina, elmar}},
		{name: "choose_a_background_commander", format: engine.FormatCommander, commanders: []string{jaheira, raisedByGiants}},
		{name: "choose_a_background_commander_reversed", format: engine.FormatCommander, commanders: []string{raisedByGiants, jaheira}},
		{name: "choose_a_background_brawl", format: engine.FormatBrawl, commanders: []string{jaheira, raisedByGiants}},
		{name: "choose_a_background_brawl_reversed", format: engine.FormatBrawl, commanders: []string{raisedByGiants, jaheira}},
		{name: "doctors_companion_commander", format: engine.FormatCommander, commanders: []string{susanForeman, theNinthDoctor}},
		{name: "doctors_companion_commander_reversed", format: engine.FormatCommander, commanders: []string{theNinthDoctor, susanForeman}},
		{name: "doctors_companion_brawl", format: engine.FormatBrawl, commanders: []string{susanForeman, theNinthDoctor}},
		{name: "doctors_companion_brawl_reversed", format: engine.FormatBrawl, commanders: []string{theNinthDoctor, susanForeman}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameFrom(t, pairConfig(tc.format, tc.commanders...))

			if got := names(g, g.CommandZone(pairedPlayer)); !slices.Equal(got, tc.commanders) {
				t.Errorf("CommandZone(%d) = %q, want %q", pairedPlayer, got, tc.commanders)
			}
			if got := len(g.Commanders(pairedPlayer)); got != 2 {
				t.Errorf("len(Commanders(%d)) = %d, want 2", pairedPlayer, got)
			}
			if got := len(g.Hand(pairedPlayer)) + g.LibrarySize(pairedPlayer); got != 8 {
				t.Errorf("cards of player %d in hand and library = %d, want their 8 and no commander", pairedPlayer, got)
			}
			for _, p := range []engine.PlayerID{opponentOfThePair, otherAtrax} {
				if got, want := names(g, g.CommandZone(p)), []string{atraxa}; !slices.Equal(got, want) {
					t.Errorf("CommandZone(%d) = %q, want %q", p, got, want)
				}
			}
		})
	}
}

// TestRule702_124a_APairThatNoPartnerAbilityAllowsIsRefused checks 702.124a, 702.124f, 702.124h-m, 903.3: NewGame refuses two commanders that no partner ability lets a player designate,
// which is two cards that don't have the same, or each other's, partner ability; a card that is no commander at all is refused for that (903.3).
func TestRule702_124a_APairThatNoPartnerAbilityAllowsIsRefused(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		commanders []string
		wantErr    error
	}{
		{name: "two_cards_without_partner", commanders: []string{thalia, karador}, wantErr: engine.ErrCommandersCantPair},
		{name: "partner_and_a_card_without_it", commanders: []string{rograkh, thalia}, wantErr: engine.ErrCommandersCantPair},
		{name: "partner_and_friends_forever", commanders: []string{rograkh, elmar}, wantErr: engine.ErrCommandersCantPair},
		{name: "partner_and_partner_with", commanders: []string{rograkh, sylvia}, wantErr: engine.ErrCommandersCantPair},
		{name: "partner_with_and_friends_forever", commanders: []string{sylvia, elmar}, wantErr: engine.ErrCommandersCantPair},
		{name: "partner_with_another_name", commanders: []string{sylvia, ishai}, wantErr: engine.ErrCommandersCantPair},
		{name: "partner_with_itself", commanders: []string{sylvia, sylvia}, wantErr: engine.ErrCommandersCantPair},
		{name: "background_and_a_card_without_choose_a_background", commanders: []string{raisedByGiants, thalia}, wantErr: engine.ErrCommandersCantPair},
		{name: "background_and_a_partner", commanders: []string{raisedByGiants, rograkh}, wantErr: engine.ErrCommandersCantPair},
		{name: "choose_a_background_and_a_card_that_is_no_background", commanders: []string{jaheira, thalia}, wantErr: engine.ErrCommandersCantPair},
		{name: "choose_a_background_and_a_partner", commanders: []string{jaheira, rograkh}, wantErr: engine.ErrCommandersCantPair},
		{name: "doctors_companion_and_a_card_that_is_no_doctor", commanders: []string{susanForeman, thalia}, wantErr: engine.ErrCommandersCantPair},
		{name: "doctors_companion_and_a_background", commanders: []string{susanForeman, raisedByGiants}, wantErr: engine.ErrCommandersCantPair},
		{name: "doctor_and_a_card_without_doctors_companion", commanders: []string{theNinthDoctor, thalia}, wantErr: engine.ErrCommandersCantPair},
		{name: "partner_and_a_nonlegendary_creature", commanders: []string{rograkh, "Grizzly Bears"}, wantErr: engine.ErrCantBeCommander},
		{name: "partner_and_a_noncreature", commanders: []string{rograkh, "Sol Ring"}, wantErr: engine.ErrCantBeCommander},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg := pairConfig(engine.FormatCommander, tc.commanders...)
			cfg.Catalog = mustCatalog(t)
			if _, err := engine.NewGame(cfg); !errors.Is(err, tc.wantErr) {
				t.Errorf("NewGame with player %d's commanders %q error = %v, want %v", pairedPlayer, tc.commanders, err, tc.wantErr)
			}
		})
	}
}

// TestRule702_124g_NoCombinationOfPartnerAbilitiesLetsAPlayerHaveThreeCommanders checks 702.124g: no partner ability or combination of them lets a player have more than two commanders,
// whichever the abilities of the three.
func TestRule702_124g_NoCombinationOfPartnerAbilitiesLetsAPlayerHaveThreeCommanders(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		commanders []string
	}{
		{name: "three_partners", commanders: []string{rograkh, ishai, rograkh}},
		{name: "a_pair_of_partner_with_and_a_partner", commanders: []string{sylvia, khorvath, rograkh}},
		{name: "a_background_a_creature_and_a_third", commanders: []string{jaheira, raisedByGiants, raisedByGiants}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg := pairConfig(engine.FormatCommander, tc.commanders...)
			cfg.Catalog = mustCatalog(t)
			if _, err := engine.NewGame(cfg); !errors.Is(err, engine.ErrWrongCommanderCount) {
				t.Errorf("NewGame with player %d's commanders %q error = %v, want %v", pairedPlayer, tc.commanders, err, engine.ErrWrongCommanderCount)
			}
		})
	}
}

// TestRule702_124k_ABackgroundCantBeTheOnlyCommander checks 702.124k: a legendary Background enchantment card can't be a commander unless the player has also designated a commander with "choose a Background".
func TestRule702_124k_ABackgroundCantBeTheOnlyCommander(t *testing.T) {
	t.Parallel()

	cfg := pairConfig(engine.FormatCommander, raisedByGiants)
	cfg.Catalog = mustCatalog(t)

	if _, err := engine.NewGame(cfg); !errors.Is(err, engine.ErrCantBeCommander) {
		t.Errorf("NewGame with player %d's commander %q alone error = %v, want %v", pairedPlayer, raisedByGiants, err, engine.ErrCantBeCommander)
	}
}

// TestRule702_124a_APairIsRefusedInAGameWithoutCommanders checks 702.124a: partner abilities modify the rules of the Commander variant, so a game of a format without commanders has none, not even a pair that partner allows.
func TestRule702_124a_APairIsRefusedInAGameWithoutCommanders(t *testing.T) {
	t.Parallel()

	cfg := pairConfig(engine.FormatNoCommander, rograkh, ishai)
	cfg.Players[opponentOfThePair].Commanders, cfg.Players[otherAtrax].Commanders = nil, nil
	cfg.Catalog = mustCatalog(t)

	if _, err := engine.NewGame(cfg); !errors.Is(err, engine.ErrCommandersNotAllowed) {
		t.Errorf("NewGame of a game without commanders with a pair error = %v, want %v", err, engine.ErrCommandersNotAllowed)
	}
}

// startPairedPlayersTurn starts a three-player Commander game in which player 1 has the commanders, and moves it to their first precombat main phase.
func startPairedPlayersTurn(t *testing.T, commanders ...string) *engine.Game {
	t.Helper()

	g := mustNewGameFrom(t, pairConfig(engine.FormatCommander, commanders...))
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	if got := g.ActivePlayer(); got != pairedPlayer {
		t.Fatalf("ActivePlayer() = %d, want %d", got, pairedPlayer)
	}
	return g
}

// mustCastFromCommandZone has player 1 cast the named commander with the mana, then has every player pass so it resolves; it returns the permanent it becomes.
func mustCastFromCommandZone(t *testing.T, g *engine.Game, name string, mana ...engine.Color) engine.ObjectID {
	t.Helper()

	for _, c := range mana {
		engine.AddMana(g, pairedPlayer, c)
	}
	if err := g.CastCommander(pairedPlayer, commanderNamed(t, g, name), engine.CastChoices{}); err != nil {
		t.Fatalf("CastCommander(%d, %s) with %v returned unexpected error: %v", pairedPlayer, name, mana, err)
	}
	passAll(g)
	perms := g.Permanents(pairedPlayer)
	return perms[len(perms)-1]
}

// mustReturnToCommandZone has the commander, exiled, be put into the command zone by its owner (903.9a).
func mustReturnToCommandZone(t *testing.T, g *engine.Game, permanent engine.ObjectID, name string) {
	t.Helper()

	engine.ExilePermanent(g, permanent)
	engine.PerformStateBasedActions(g)
	commanderNamed(t, g, name)
}

// TestRule702_124d_TheTaxOfEachCommanderOfAPairIsItsOwn checks 702.124d, 903.8: casting a commander costs {2} more for each time its owner cast it, ignoring how many times they cast their other commander.
// Ishai ({2}{W}{U}) is cast once, so Rograkh ({0}) still costs nothing; then Rograkh, cast once, costs {2} and Ishai, cast once, still {2} more than its cost.
func TestRule702_124d_TheTaxOfEachCommanderOfAPairIsItsOwn(t *testing.T) {
	t.Parallel()

	g := startPairedPlayersTurn(t, rograkh, ishai)
	ishaiCost := []engine.Color{engine.ColorWhite, engine.ColorBlue, engine.ColorColorless, engine.ColorColorless}
	mustReturnToCommandZone(t, g, mustCastFromCommandZone(t, g, ishai, ishaiCost...), ishai)

	// Ishai has been cast once; Rograkh never, so it costs {0}.
	mustReturnToCommandZone(t, g, mustCastFromCommandZone(t, g, rograkh), rograkh)

	// Rograkh costs {2} now: {1} doesn't pay.
	engine.AddMana(g, pairedPlayer, engine.ColorColorless)
	if err := g.CastCommander(pairedPlayer, commanderNamed(t, g, rograkh), engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("CastCommander(%d, Rograkh) the second time with {C} error = %v, want %v", pairedPlayer, err, engine.ErrNotEnoughMana)
	}
	engine.AddMana(g, pairedPlayer, engine.ColorColorless)
	if err := g.CastCommander(pairedPlayer, commanderNamed(t, g, rograkh), engine.CastChoices{}); err != nil {
		t.Fatalf("CastCommander(%d, Rograkh) the second time with {C}{C} returned unexpected error: %v", pairedPlayer, err)
	}
	passAll(g)
	mustReturnToCommandZone(t, g, g.Permanents(pairedPlayer)[0], rograkh)

	// Ishai, cast once, costs {2}{W}{U} and {2} more, whatever Rograkh was cast.
	for _, c := range append(ishaiCost, engine.ColorColorless) {
		engine.AddMana(g, pairedPlayer, c)
	}
	if err := g.CastCommander(pairedPlayer, commanderNamed(t, g, ishai), engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("CastCommander(%d, Ishai) the second time with {W}{U}{C}{C}{C} error = %v, want %v", pairedPlayer, err, engine.ErrNotEnoughMana)
	}
	engine.AddMana(g, pairedPlayer, engine.ColorColorless)
	if err := g.CastCommander(pairedPlayer, commanderNamed(t, g, ishai), engine.CastChoices{}); err != nil {
		t.Errorf("CastCommander(%d, Ishai) the second time with {W}{U}{C}{C}{C}{C} returned unexpected error: %v", pairedPlayer, err)
	}
}

// TestRule702_124d_CommanderDamageOfEachCommanderOfAPairIsCountedSeparately checks 702.124d, 903.10a, 704.6c: a player dealt 10 combat damage by one of two commanders of the same player
// and 20 by the other hasn't lost, and the damage that brings either of them to 21 makes them lose.
func TestRule702_124d_CommanderDamageOfEachCommanderOfAPairIsCountedSeparately(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		hit        string
		hitDamage  int
		wantDamage int
	}{
		{name: "the_first_reaches_21", hit: rograkh, hitDamage: 11, wantDamage: 21},
		{name: "the_second_reaches_21", hit: ishai, hitDamage: 1, wantDamage: 21},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameFrom(t, pairConfig(engine.FormatCommander, rograkh, ishai))
			engine.DealCommanderDamage(g, opponentOfThePair, cardNamed(t, g, rograkh), 10)
			engine.DealCommanderDamage(g, opponentOfThePair, cardNamed(t, g, ishai), 20)

			g.PassPriority()

			if g.HasLost(opponentOfThePair) {
				t.Fatalf("HasLost(%d) with 10 combat damage from one of two commanders and 20 from the other = true, want false", opponentOfThePair)
			}
			for name, want := range map[string]int{rograkh: 10, ishai: 20} {
				if got := g.CommanderDamage(opponentOfThePair, cardNamed(t, g, name)); got != want {
					t.Errorf("CommanderDamage(%d, %s) = %d, want %d", opponentOfThePair, name, got, want)
				}
			}

			engine.DealCommanderDamage(g, opponentOfThePair, cardNamed(t, g, tc.hit), tc.hitDamage)
			g.PassPriority()

			if got := g.CommanderDamage(opponentOfThePair, cardNamed(t, g, tc.hit)); got != tc.wantDamage {
				t.Errorf("CommanderDamage(%d, %s) = %d, want %d", opponentOfThePair, tc.hit, got, tc.wantDamage)
			}
			if !g.HasLost(opponentOfThePair) {
				t.Errorf("HasLost(%d) with %d combat damage from %s = false, want true", opponentOfThePair, tc.wantDamage, tc.hit)
			}
		})
	}
}

// TestRule702_124c_TheColorIdentityOfAPairIsTheCombinedOfBoth checks 702.124c, 903.4: Arcane Signet, "any color in your commander's color identity", adds a color of either of two commanders
// and none outside both: the white of Sylvia Brightspear and the red of Khorvath Brightflame, and the white and blue of Ishai, Ojutai Dragonspeaker with the red that only
// the color indicator of Rograkh, Son of Rohgahh gives.
func TestRule702_124c_TheColorIdentityOfAPairIsTheCombinedOfBoth(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		commanders []string
		color      engine.Color
		wantErr    error
		wantMana   int
	}{
		{name: "white_of_the_first", commanders: []string{sylvia, khorvath}, color: engine.ColorWhite, wantMana: 1},
		{name: "red_of_the_second", commanders: []string{sylvia, khorvath}, color: engine.ColorRed, wantMana: 1},
		{name: "blue_of_neither", commanders: []string{sylvia, khorvath}, color: engine.ColorBlue, wantErr: engine.ErrColorNotInIdentity},
		{name: "green_of_neither", commanders: []string{sylvia, khorvath}, color: engine.ColorGreen, wantErr: engine.ErrColorNotInIdentity},
		{name: "black_of_neither", commanders: []string{sylvia, khorvath}, color: engine.ColorBlack, wantErr: engine.ErrColorNotInIdentity},
		{name: "red_of_a_color_indicator", commanders: []string{rograkh, ishai}, color: engine.ColorRed, wantMana: 1},
		{name: "white_beside_a_color_indicator", commanders: []string{rograkh, ishai}, color: engine.ColorWhite, wantMana: 1},
		{name: "blue_beside_a_color_indicator", commanders: []string{rograkh, ishai}, color: engine.ColorBlue, wantMana: 1},
		{name: "green_beside_a_color_indicator", commanders: []string{rograkh, ishai}, color: engine.ColorGreen, wantErr: engine.ErrColorNotInIdentity},
		{name: "black_beside_a_color_indicator", commanders: []string{rograkh, ishai}, color: engine.ColorBlack, wantErr: engine.ErrColorNotInIdentity},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := startPairedPlayersTurn(t, tc.commanders...)
			signet := engine.PutOntoBattlefield(g, pairedPlayer, "Arcane Signet")

			err := g.TapForMana(pairedPlayer, signet, engine.ManaChoice{Color: tc.color})

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("TapForMana(%d, Arcane Signet, {Color: %v}) error = %v, want %v", pairedPlayer, tc.color, err, tc.wantErr)
			}
			if got := g.ManaInPool(pairedPlayer, tc.color); got != tc.wantMana {
				t.Errorf("ManaInPool(%d, %v) = %d, want %d", pairedPlayer, tc.color, got, tc.wantMana)
			}
		})
	}
}

// TestRule903_8_ABackgroundIsCastFromTheCommandZoneAndAffectsTheCommandersItsOwnerOwns checks 903.8, 903.3: the Background that is the second commander of a player is cast
// from the command zone like a commander that is a creature, and Raised by Giants, "Commander creatures you own have base power and toughness 10/10", makes the player's commander
// creature 10/10, but not their other creatures nor the commander creature of another player.
func TestRule903_8_ABackgroundIsCastFromTheCommandZoneAndAffectsTheCommandersItsOwnerOwns(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name                     string
		target                   func(commander, bears, othersCommander engine.ObjectID) engine.ObjectID
		wantPower, wantToughness int
	}{
		{name: "own_commander_creature", target: func(commander, _, _ engine.ObjectID) engine.ObjectID { return commander }, wantPower: 10, wantToughness: 10},
		{name: "own_creature_that_is_no_commander", target: func(_, bears, _ engine.ObjectID) engine.ObjectID { return bears }, wantPower: 2, wantToughness: 2},
		{name: "commander_creature_of_another_player", target: func(_, _, othersCommander engine.ObjectID) engine.ObjectID { return othersCommander }, wantPower: 4, wantToughness: 4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := startPairedPlayersTurn(t, jaheira, raisedByGiants)
			commander := engine.PutCommanderOntoBattlefield(g, pairedPlayer, pairedPlayer)
			bears := engine.PutOntoBattlefield(g, pairedPlayer, "Grizzly Bears")
			othersCommander := engine.PutCommanderOntoBattlefield(g, opponentOfThePair, opponentOfThePair)
			mustCastFromCommandZone(t, g, raisedByGiants, engine.ColorGreen, engine.ColorColorless, engine.ColorColorless, engine.ColorColorless, engine.ColorColorless, engine.ColorColorless)

			id := tc.target(commander, bears, othersCommander)
			if power, toughness := g.Power(id), g.Toughness(id); power != tc.wantPower || toughness != tc.wantToughness {
				t.Errorf("power and toughness = %d/%d, want %d/%d", power, toughness, tc.wantPower, tc.wantToughness)
			}
		})
	}
}

// TestRule702_124j_PartnerWithSearchesTheLibraryForTheOtherCardWhenItEnters checks 702.124j: when a creature with "partner with [name]" enters, target player may search their library
// for a card named [name], put it into their hand, then shuffle: Sylvia Brightspear, a commander cast from the command zone, has its owner take Khorvath Brightflame from their library.
func TestRule702_124j_PartnerWithSearchesTheLibraryForTheOtherCardWhenItEnters(t *testing.T) {
	t.Parallel()

	chooser := picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		switch {
		case c.Purpose.Action == model.ActionTarget:
			return []int{slices.IndexFunc(c.Options, func(o engine.Option) bool { return o.Kind == engine.OptionKindPlayer && o.Player == pairedPlayer })}
		case c.Purpose.Action == model.ActionSearch && len(c.Options) == 1 && c.Options[0].Kind == engine.OptionKindDo:
			return []int{0}
		}
		return nil
	}}
	cfg := pairConfig(engine.FormatCommander, sylvia)
	cfg.Chooser = chooser
	cfg.Players[pairedPlayer].Library = append(cfg.Players[pairedPlayer].Library, khorvath)
	g := mustNewGameFrom(t, cfg)
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	handBefore := len(g.Hand(pairedPlayer))

	mustCastFromCommandZone(t, g, sylvia, engine.ColorWhite, engine.ColorColorless, engine.ColorColorless)
	passAll(g) // the triggered ability resolves

	hand := names(g, g.Hand(pairedPlayer))
	if len(hand) != handBefore+1 || hand[len(hand)-1] != khorvath {
		t.Errorf("Hand(%d) after Sylvia entered = %q, want %d cards, the last Khorvath Brightflame", pairedPlayer, hand, handBefore+1)
	}
	if got := g.LibrarySize(pairedPlayer); got != 7 { // 9 cards, one drawn on turn 2
		t.Errorf("LibrarySize(%d) after Khorvath was searched for = %d, want 7", pairedPlayer, got)
	}
}
