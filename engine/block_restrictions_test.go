package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule509_1b_CantBeBlockedExceptByCreaturesWithFlying checks 509.1b, 604.2: Silhana Ledgewalker's static ability says it can't be blocked except by creatures with flying,
// so Vampire Nighthawk can block it, and Giant Spider, with reach, and Grizzly Bears can't (reach isn't flying, Silhana Ledgewalker's ruling of 2007-05-01).
func TestRule509_1b_CantBeBlockedExceptByCreaturesWithFlying(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		blocker string
		wantErr error
	}{
		{name: "flying", blocker: "Vampire Nighthawk"},
		{name: "reach", blocker: "Giant Spider", wantErr: engine.ErrCantBlock},
		{name: "neither", blocker: "Grizzly Bears", wantErr: engine.ErrCantBlock},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			silhana := engine.PutOntoBattlefield(g, 0, "Silhana Ledgewalker")
			bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			blocker := engine.PutOntoBattlefield(g, 1, tc.blocker)
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: silhana, Defender: 1}, model.Attack{Attacker: bears, Defender: 1}) // so player 1 has a declaration to make (509.1b)
			passAll(t, g)

			err := g.DeclareBlockers(1, []model.Block{{Blocker: blocker, Attacker: silhana}})
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("DeclareBlockers(1, %s blocking Silhana Ledgewalker) error = %v, want %v", tc.blocker, err, tc.wantErr)
			}
		})
	}
}

// TestRule509_1b_AnotherPermanentsStaticAbilityRestrictsBlocking checks 509.1b, 604.2, 611.3a, 109.5: Champion of Lambholt's static ability keeps creatures with power less than its power
// from blocking creatures its controller controls, whichever permanent has them and whoever is the defending player: "you" is its controller.
func TestRule509_1b_AnotherPermanentsStaticAbilityRestrictsBlocking(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// championOf is the player who controls Champion of Lambholt, with counters (+1/+1) put on it, so that its power is 1 plus them.
		championOf model.PlayerID
		counters   int
		// anthem puts Glorious Anthem on the battlefield under Champion of Lambholt's controller, so that its power, read through the layers, is 1 more.
		anthem  bool
		blocker string
		wantErr error
	}{
		{name: "lesser_power", championOf: 0, counters: 2, blocker: "Grizzly Bears", wantErr: engine.ErrCantBlock},
		{name: "power_from_the_layers", championOf: 0, counters: 1, anthem: true, blocker: "Grizzly Bears", wantErr: engine.ErrCantBlock},
		{name: "greater_power", championOf: 0, counters: 2, blocker: "Serra Angel"},
		{name: "equal_power", championOf: 0, counters: 1, blocker: "Grizzly Bears"},
		{name: "defending_player_controls_it", championOf: 1, counters: 2, blocker: "Grizzly Bears"},
		{name: "a_player_not_in_combat_controls_it", championOf: 2, counters: 2, blocker: "Grizzly Bears"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			champion := engine.PutOntoBattlefield(g, tc.championOf, "Champion of Lambholt")
			engine.PutCounters(g, champion, model.CounterKindPlusOnePlusOne, tc.counters)
			if tc.anthem {
				engine.PutOntoBattlefield(g, tc.championOf, "Glorious Anthem")
			}
			blocker := engine.PutOntoBattlefield(g, 1, tc.blocker)
			engine.PutOntoBattlefield(g, 1, "Serra Angel") // so player 1 has a declaration to make (509.1b), in every row
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
			passAll(t, g)

			err := g.DeclareBlockers(1, []model.Block{{Blocker: blocker, Attacker: bears}})
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("DeclareBlockers(1, %s blocking Grizzly Bears) with Champion of Lambholt of %d counters (anthem: %t) controlled by player %d error = %v, want %v",
					tc.blocker, tc.counters, tc.anthem, tc.championOf, err, tc.wantErr)
			}
		})
	}
}

// TestRule509_1b_ChampionOfLambholtRestrictsBlockingOnItsControllersTurn checks 509.1b, 109.5: Champion of Lambholt, controlled by the active player in a game of four, keeps the creature
// of power 2 of the player it attacks from blocking a creature of its controller, as it is its controller's turn and not player 0's.
func TestRule509_1b_ChampionOfLambholtRestrictsBlockingOnItsControllersTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	champion := engine.PutOntoBattlefield(g, 1, "Champion of Lambholt")
	engine.PutCounters(g, champion, model.CounterKindPlusOnePlusOne, 2)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	blocker := engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 2, "Serra Angel") // so player 2 has a declaration to make (509.1b)
	mustPassUntil(t, g, 2, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 2})
	passAll(t, g)

	err := g.DeclareBlockers(2, []model.Block{{Blocker: blocker, Attacker: bears}})
	if !errors.Is(err, engine.ErrCantBlock) {
		t.Errorf("DeclareBlockers(2, Grizzly Bears blocking player 1's Grizzly Bears) on player 1's turn with their Champion of Lambholt of power 3 error = %v, want ErrCantBlock", err)
	}
}

// TestRule509_1b_YourOpponentsCantBlockWithCreaturesWithEvenManaValues checks 509.1b, 604.2, 109.5: Void Winnower's static ability keeps its controller's opponents from blocking with
// creatures with even mana values, so Grizzly Bears (2) can't block and Vampire Nighthawk (3) can.
func TestRule509_1b_YourOpponentsCantBlockWithCreaturesWithEvenManaValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		blocker string
		wantErr error
	}{
		{name: "even", blocker: "Grizzly Bears", wantErr: engine.ErrCantBlock},
		{name: "odd", blocker: "Vampire Nighthawk"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, 0, "Void Winnower")
			attacker := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			blocker := engine.PutOntoBattlefield(g, 1, tc.blocker)
			engine.PutOntoBattlefield(g, 1, "Vampire Nighthawk") // so player 1 has a declaration to make (509.1b), in every row
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
			passAll(t, g)

			err := g.DeclareBlockers(1, []model.Block{{Blocker: blocker, Attacker: attacker}})
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("DeclareBlockers(1, %s blocking Grizzly Bears) with Void Winnower of player 0 error = %v, want %v", tc.blocker, err, tc.wantErr)
			}
		})
	}
}

// TestRule509_1b_NobodyDeclaresBlockersWhoseCreaturesAllLackThePowerToBlock checks 509.1b, 802.4: a defending player none of whose creatures can block, as Champion of Lambholt
// keeps them from blocking, doesn't declare blockers.
func TestRule509_1b_NobodyDeclaresBlockersWhoseCreaturesAllLackThePowerToBlock(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	champion := engine.PutOntoBattlefield(g, 0, "Champion of Lambholt")
	engine.PutCounters(g, champion, model.CounterKindPlusOnePlusOne, 2)
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
	passAll(t, g)

	if p, ok := engine.DeclaringPlayer(g); ok {
		t.Errorf("DeclaringPlayer() with Champion of Lambholt of power 3 keeping player 1's only creature from blocking = %d, %t, want _, false", p, ok)
	}
}

// TestRule613_1f_ACreatureThatLostAStaticRestrictionOnBlockingCanBeBlocked checks 613.1f, 604.2, 509.1b: Dress Down, which has creatures lose all abilities, takes from Silhana Ledgewalker
// and Blighted Agent the static ability that says they can't be blocked (except by creatures with flying), so Grizzly Bears can block them.
func TestRule613_1f_ACreatureThatLostAStaticRestrictionOnBlockingCanBeBlocked(t *testing.T) {
	t.Parallel()

	for _, attacker := range []string{"Silhana Ledgewalker", "Blighted Agent"} {
		t.Run(attacker, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			attacking := engine.PutOntoBattlefield(g, 0, attacker)
			blocker := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			engine.PutOntoBattlefield(g, 1, "Dress Down")
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: attacking, Defender: 1})
			passAll(t, g)

			if err := g.DeclareBlockers(1, []model.Block{{Blocker: blocker, Attacker: attacking}}); err != nil {
				t.Errorf("DeclareBlockers(1, Grizzly Bears blocking %s) under Dress Down returned unexpected error: %v", attacker, err)
			}
		})
	}
}

// TestRule603_2_ChampionOfLambholtGetsACounterAsAnotherCreatureYouControlEnters checks 603.2, 122.1: Champion of Lambholt gets a +1/+1 counter as a creature its controller controls enters,
// and doesn't as one an opponent controls does.
func TestRule603_2_ChampionOfLambholtGetsACounterAsAnotherCreatureYouControlEnters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		enters       model.PlayerID
		wantCounters int
	}{
		{name: "creature_you_control", enters: 0, wantCounters: 1},
		{name: "creature_an_opponent_controls", enters: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			champion := engine.PutOntoBattlefield(g, 0, "Champion of Lambholt")
			mustPassUntil(t, g, int(tc.enters)+1, model.StepPrecombatMain) // the turn of the player who casts Grizzly Bears
			mustCastWith(t, g, tc.enters, "Grizzly Bears", engine.CastChoices{}, model.ColorGreen, model.ColorGreen)
			resolveStack(t, g)

			if got := g.Power(champion); got != 1+tc.wantCounters {
				t.Errorf("Power(Champion of Lambholt) after a Grizzly Bears entered under player %d = %d, want %d", tc.enters, got, 1+tc.wantCounters)
			}
		})
	}
}

// TestRule702_9b_ACreatureThatLostFlyingOrMenaceCanBeBlockedByASingleCreatureWithoutIt checks 702.9b, 702.111b, 113.3d, 604.2, 613.1f: flying and menace are static abilities, so Dress Down, which has creatures lose all abilities,
// takes the restriction it puts on blockers from Serra Angel and from Boggart Brute's menace its minimum, and Grizzly Bears alone can block each.
func TestRule702_9b_ACreatureThatLostFlyingOrMenaceCanBeBlockedByASingleCreatureWithoutIt(t *testing.T) {
	t.Parallel()

	for _, attacker := range []string{"Serra Angel", "Boggart Brute"} {
		t.Run(attacker, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			attacking := engine.PutOntoBattlefield(g, 0, attacker)
			blocker := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			engine.PutOntoBattlefield(g, 1, "Dress Down")
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: attacking, Defender: 1})
			passAll(t, g)

			if err := g.DeclareBlockers(1, []model.Block{{Blocker: blocker, Attacker: attacking}}); err != nil {
				t.Errorf("DeclareBlockers(1, Grizzly Bears blocking %s) under Dress Down returned unexpected error: %v", attacker, err)
			}
		})
	}
}

// TestRule702_28b_ShadowCanBeBlockedOnlyByCreaturesWithShadow checks 702.28b, 509.1b: a creature with shadow, as Dauthi Horror, can't be blocked by creatures without shadow,
// and can be blocked by one with it.
func TestRule702_28b_ShadowCanBeBlockedOnlyByCreaturesWithShadow(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		blocker string
		wantErr error
	}{
		{name: "without_shadow", blocker: "Grizzly Bears", wantErr: engine.ErrCantBlock},
		{name: "with_shadow", blocker: "Dauthi Horror"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			dauthi := engine.PutOntoBattlefield(g, 0, "Dauthi Horror")
			bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			blocker := engine.PutOntoBattlefield(g, 1, tc.blocker)
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: dauthi, Defender: 1}, model.Attack{Attacker: bears, Defender: 1}) // so player 1 has a declaration to make (509.1b)
			passAll(t, g)

			err := g.DeclareBlockers(1, []model.Block{{Blocker: blocker, Attacker: dauthi}})
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("DeclareBlockers(1, %s blocking Dauthi Horror) error = %v, want %v", tc.blocker, err, tc.wantErr)
			}
		})
	}
}

// TestRule702_28b_ShadowCantBlockACreatureWithoutShadow checks 702.28b, 509.1b: a creature without shadow can't be blocked by creatures with shadow, so Dauthi Horror can't block Grizzly Bears.
func TestRule702_28b_ShadowCantBlockACreatureWithoutShadow(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	dauthi := engine.PutOntoBattlefield(g, 1, "Dauthi Horror")
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears") // so player 1 has a declaration to make (509.1b)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
	passAll(t, g)

	err := g.DeclareBlockers(1, []model.Block{{Blocker: dauthi, Attacker: bears}})
	if !errors.Is(err, engine.ErrCantBlock) {
		t.Errorf("DeclareBlockers(1, Dauthi Horror blocking Grizzly Bears) error = %v, want %v", err, engine.ErrCantBlock)
	}
}

// TestRule509_1b_EvasionAbilitiesAreCumulative checks 509.1b, 702.28b: Dauthi Horror can't be blocked by creatures without shadow and can't be blocked by white creatures either,
// so Soltari Foot Soldier, a white creature with shadow, can't block it, and Dauthi Horror, a black one, can (Dauthi Horror's ruling of 2021-03-19).
func TestRule509_1b_EvasionAbilitiesAreCumulative(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		blocker string
		wantErr error
	}{
		{name: "white_creature_with_shadow", blocker: "Soltari Foot Soldier", wantErr: engine.ErrCantBlock},
		{name: "black_creature_with_shadow", blocker: "Dauthi Horror"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			dauthi := engine.PutOntoBattlefield(g, 0, "Dauthi Horror")
			blocker := engine.PutOntoBattlefield(g, 1, tc.blocker)
			engine.PutOntoBattlefield(g, 1, "Dauthi Horror") // so player 1 has a declaration to make (509.1b), in every row
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: dauthi, Defender: 1})
			passAll(t, g)

			err := g.DeclareBlockers(1, []model.Block{{Blocker: blocker, Attacker: dauthi}})
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("DeclareBlockers(1, %s blocking Dauthi Horror) error = %v, want %v", tc.blocker, err, tc.wantErr)
			}
		})
	}
}

// TestRule509_1b_EachKeywordOfACreatureRestrictsItsBlockers checks 509.1b, 702.9b, 702.111b: Boggart Brute, which has menace, also has flying from Rune of Flight,
// so it can't be blocked by one creature with flying, nor by two creatures without it, and two creatures with flying can block it.
func TestRule509_1b_EachKeywordOfACreatureRestrictsItsBlockers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		blockers []string
		wantErr  error
	}{
		{name: "one_with_flying", blockers: []string{"Serra Angel"}, wantErr: engine.ErrCantBlock},
		{name: "two_without_flying", blockers: []string{"Grizzly Bears", "Grizzly Bears"}, wantErr: engine.ErrCantBlock},
		{name: "two_with_flying", blockers: []string{"Serra Angel", "Serra Angel"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			brute := engine.PutOntoBattlefield(g, 0, "Boggart Brute")
			mustAttach(t, g, engine.PutOntoBattlefield(g, 0, "Rune of Flight"), brute)
			var blocks []model.Block
			for _, name := range tc.blockers {
				blocks = append(blocks, model.Block{Blocker: engine.PutOntoBattlefield(g, 1, name), Attacker: brute})
			}
			engine.PutOntoBattlefield(g, 1, "Serra Angel") // with a second, so player 1 has a declaration to make (509.1b), in every row
			engine.PutOntoBattlefield(g, 1, "Serra Angel")
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: brute, Defender: 1})
			passAll(t, g)

			if err := g.DeclareBlockers(1, blocks); !errors.Is(err, tc.wantErr) {
				t.Errorf("DeclareBlockers(1, %q blocking Boggart Brute) error = %v, want %v", tc.blockers, err, tc.wantErr)
			}
		})
	}
}
