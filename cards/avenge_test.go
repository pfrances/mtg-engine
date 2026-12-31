package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// avengeGame starts a game in player 1's declare attackers step, attackers not yet declared, where player 0 holds Avenge with four Plains; player 1 has a Grizzly Bears.
func avengeGame(t *testing.T, players, turn int) *engine.Game {
	t.Helper()

	start := engine.Start{
		Turn: turn, Active: 1, Step: model.StepDeclareAttackers,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Avenge"}}},
		Battlefield: []engine.Permanent{
			{Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Grizzly Bears"},
			{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
		},
	}
	library := engine.NewLibrary("Island", "Island", "Island", "Island")
	start.Players[0].Library = library
	for range players - 1 {
		start.Players = append(start.Players, engine.PlayerStart{Life: 20, Library: library})
	}
	return mustGameAt(t, start)
}

// attackWithBears has player 1 attack the player with their Grizzly Bears.
func attackWithBears(t *testing.T, g *engine.Game, defender model.PlayerID) {
	t.Helper()

	mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: g.Permanents(1)[0], Defender: defender})
}

// castAvenge has player 0 cast Avenge with the four Plains in their main phase of the turn and returns the error of casting it.
func castAvenge(t *testing.T, g *engine.Game, turn int) error {
	t.Helper()

	mustPassTo(t, g, turn, model.StepPrecombatMain)
	return g.CastSpell(0, mustInHand(t, g, "Avenge"), engine.CastChoices{})
}

// TestAvengeCostsLessIfAPlayerAttackedYouDuringTheirLastTurn checks "This spell costs {2} less to cast if a player attacked you during their last turn.".
func TestAvengeCostsLessIfAPlayerAttackedYouDuringTheirLastTurn(t *testing.T) {
	t.Parallel()

	t.Run("they_did", func(t *testing.T) {
		t.Parallel()

		g := avengeGame(t, 2, 4)
		attackWithBears(t, g, 0)

		if err := castAvenge(t, g, 5); err != nil {
			t.Errorf("CastSpell(0, Avenge) with four Plains returned unexpected error: %v", err)
		}
	})
	t.Run("they_attacked_another_player", func(t *testing.T) {
		t.Parallel()

		g := avengeGame(t, 3, 2)
		attackWithBears(t, g, 2)

		if err := castAvenge(t, g, 4); !errors.Is(err, engine.ErrNotEnoughMana) {
			t.Errorf("CastSpell(0, Avenge) with four Plains error = %v, want %v", err, engine.ErrNotEnoughMana)
		}
	})
	t.Run("on_an_earlier_turn_of_theirs", func(t *testing.T) {
		t.Parallel()

		g := avengeGame(t, 2, 4)
		attackWithBears(t, g, 0)

		if err := castAvenge(t, g, 7); !errors.Is(err, engine.ErrNotEnoughMana) {
			t.Errorf("CastSpell(0, Avenge) with four Plains error = %v, want %v", err, engine.ErrNotEnoughMana)
		}
	})
}

// TestAvengeCountsTheLastTurnOfAPlayerWhoLeftUntilTheirNextWouldHaveBegun checks 800.4i: player 1 attacks player 0, then concedes.
func TestAvengeCountsTheLastTurnOfAPlayerWhoLeftUntilTheirNextWouldHaveBegun(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		turn int
		want error
	}{
		"before_it": {turn: 4},
		"after_it":  {turn: 6, want: engine.ErrNotEnoughMana},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := avengeGame(t, 3, 2)
			attackWithBears(t, g, 0)
			if err := g.Concede(1); err != nil {
				t.Fatalf("Concede(1) returned unexpected error: %v", err)
			}

			if err := castAvenge(t, g, tc.turn); !errors.Is(err, tc.want) {
				t.Errorf("CastSpell(0, Avenge) with four Plains error = %v, want %v", err, tc.want)
			}
		})
	}
}

// TestAvengeForgetsTheLastTurnOfAPlayerWhoLeftDuringItAsTheirExtraTurnWouldHaveBegun checks 800.4i: player 1 takes an extra turn after this one with Time Warp, attacks
// player 0, then concedes: that extra turn is their next one, which would have begun before player 0's.
func TestAvengeForgetsTheLastTurnOfAPlayerWhoLeftDuringItAsTheirExtraTurnWouldHaveBegun(t *testing.T) {
	t.Parallel()

	library := engine.NewLibrary("Island", "Island", "Island", "Island")
	g := mustGameAt(t, engine.Start{
		Turn: 2, Active: 1, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Avenge"}, Library: library},
			{Life: 20, Hand: []string{"Time Warp"}, Library: library},
			{Life: 20, Library: library},
		},
		Battlefield: []engine.Permanent{
			{Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"},
			{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
			{Card: "Island", Owner: 1, EnteredUnder: 1}, {Card: "Island", Owner: 1, EnteredUnder: 1}, {Card: "Island", Owner: 1, EnteredUnder: 1},
			{Card: "Island", Owner: 1, EnteredUnder: 1}, {Card: "Island", Owner: 1, EnteredUnder: 1},
		},
	})
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(1)}}}); err != nil {
		t.Fatalf("CastSpell(1, Time Warp) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustPassTo(t, g, 2, model.StepDeclareAttackers)
	attackWithBears(t, g, 0)
	if err := g.Concede(1); err != nil {
		t.Fatalf("Concede(1) returned unexpected error: %v", err)
	}

	if err := castAvenge(t, g, 4); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("CastSpell(0, Avenge) with four Plains error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
}

// TestAvengeGainsOneLifeForEachCreatureItDestroys checks "Destroy all creatures. You gain 1 life for each creature destroyed this way.": Darksteel Myr isn't destroyed.
func TestAvengeGainsOneLifeForEachCreatureItDestroys(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Avenge"}}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"},
			{Card: "Grizzly Bears"}, {Card: "Darksteel Myr"}, {Card: "Hill Giant", Owner: 1, EnteredUnder: 1},
		},
	})

	mustCastAndResolve(t, g, "Avenge")

	if got := mustPlayer(t, g, 0).Life; got != 22 {
		t.Errorf("life of player 0 = %d, want 22", got)
	}
	if got := countNamed(g, 0, "Darksteel Myr"); got != 1 {
		t.Errorf("Darksteel Myr on the battlefield = %d, want 1", got)
	}
}
