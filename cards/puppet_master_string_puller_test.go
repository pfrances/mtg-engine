package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// puppetStart is player 0's main phase of turn 3 with Puppet Master and Hill Giant, against player 1's permanents and player 2's Colossal Dreadmaw.
func puppetStart(theirs ...string) engine.Start {
	s := mainPhase(nil, append(permanentsNamed("Puppet Master, String Puller", "Hill Giant"), opponents(theirs...)...)...)
	s.Players = append(s.Players, engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Forest")})
	s.Players[1].Library = engine.NewLibrary("Forest", "Forest")
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Colossal Dreadmaw", Owner: 2, EnteredUnder: 2})
	return s
}

// TestPuppetMasterGoadsAnOpponentsCreature checks "Whenever you attack, goad target creature an opponent controls." (701.15b).
func TestPuppetMasterGoadsAnOpponentsCreature(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, targeting{"Hill Giant", "Grizzly Bears"}, puppetStart("Grizzly Bears"))

	mustAttackWith(t, g, []string{"Puppet Master, String Puller"}, []model.PlayerID{2})
	mustPassTo(t, g, 4, model.StepDeclareAttackers)

	bears := mustPermanentNamed(t, g, 1, "Grizzly Bears").ID
	if want := []model.Attack{{Attacker: bears, Defender: 2}}; !slices.Equal(g.AttackOptions(1), want) {
		t.Errorf("AttackOptions(1) = %+v, want %+v: Grizzly Bears is goaded", g.AttackOptions(1), want)
	}
}

// TestPuppetMasterStopsTheCreatureBlockingThisTurn checks "It can't block this turn.".
func TestPuppetMasterStopsTheCreatureBlockingThisTurn(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, targeting{"Colossal Dreadmaw"}, puppetStart("Grizzly Bears"))

	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	master := mustPermanentNamed(t, g, 0, "Puppet Master, String Puller").ID
	mustDeclareAttackersOf(t, g, 0, model.Attack{Attacker: master, Defender: 2})
	mustResolveStack(t, g)
	mustPassTo(t, g, 3, model.StepDeclareBlockers)

	if got := g.BlockOptions(2); len(got) != 0 {
		t.Errorf("BlockOptions(2) = %+v, want none: Colossal Dreadmaw can't block", got)
	}

	// On player 1's turn, the Bears attack player 2, and the Dreadmaw, still goaded, can block them.
	mustPassTo(t, g, 4, model.StepDeclareAttackers)
	bears := mustPermanentNamed(t, g, 1, "Grizzly Bears").ID
	mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: bears, Defender: 2})
	mustPassTo(t, g, 4, model.StepDeclareBlockers)

	if got := g.BlockOptions(2); len(got) != 1 {
		t.Errorf("BlockOptions(2) on a later turn = %+v, want the Dreadmaw blocking", got)
	}
}

// TestPuppetMasterTriggersOnlyWhenYouAttack checks "Whenever you attack".
func TestPuppetMasterTriggersOnlyWhenYouAttack(t *testing.T) {
	t.Parallel()

	s := puppetStart("Grizzly Bears")
	s.Active = 1
	g := mustGameAt(t, s)

	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	bears := mustPermanentNamed(t, g, 1, "Grizzly Bears").ID
	mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: bears, Defender: 2})

	if got := names(g, g.Stack()); len(got) != 0 {
		t.Errorf("Stack() = %q, want empty", got)
	}
}

// TestPuppetMasterMakesATreasureWhenGoadedCreaturesDamageYourOpponent checks "Whenever one or more goaded creatures deal combat damage to one of your
// opponents, create a Treasure token.": once for all of them, not for a creature that isn't goaded, and not for damage to you.
func TestPuppetMasterMakesATreasureWhenGoadedCreaturesDamageYourOpponent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		players  int
		goading  bool
		defender model.PlayerID
		want     int
	}{
		{"two goaded creatures", 3, true, 2, 1},
		{"creatures that aren't goaded", 3, false, 2, 0},
		{"goaded creatures damaging you", 2, true, 0, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase([]string{"Taunt from the Rampart"}, append(append(permanentsNamed("Puppet Master, String Puller"), lands("Mountain", 5)...),
				append(lands("Plains", 1), opponents("Grizzly Bears", "Hill Giant")...)...)...)
			s.Players[1].Library = engine.NewLibrary("Forest", "Forest")
			if test.players == 3 {
				s.Players = append(s.Players, engine.PlayerStart{Life: 20})
			}
			g := mustGameAt(t, s)
			if test.goading {
				mustCastAndResolve(t, g, "Taunt from the Rampart")
			}

			mustPassTo(t, g, 4, model.StepDeclareAttackers)
			mustDeclareAttackersOf(t, g, 1,
				model.Attack{Attacker: mustPermanentNamed(t, g, 1, "Grizzly Bears").ID, Defender: test.defender},
				model.Attack{Attacker: mustPermanentNamed(t, g, 1, "Hill Giant").ID, Defender: test.defender})
			mustPassTo(t, g, 4, model.StepPostcombatMain)
			mustResolveStack(t, g)

			if test.defender != 0 && mustPlayer(t, g, test.defender).Life == 20 {
				t.Fatalf("Player(%d).Life = 20, want combat damage", test.defender)
			}
			if got := countNamed(g, 0, "Treasure Token"); got != test.want {
				t.Errorf("Treasure tokens = %d, want %d", got, test.want)
			}
		})
	}
}
