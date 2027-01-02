package cards_test

import (
	"slices"
	"strconv"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// hellkiteAt is player 0's main phase in a game of three, player 0 with Steel Hellkite, four Plains and Grizzly Bears, player 1 with Grizzly Bears, Hill Giant
// and an Island, player 2 with Grizzly Bears.
func hellkiteAt(t *testing.T) *engine.Game {
	t.Helper()

	of := func(p model.PlayerID, card string) engine.Permanent {
		return engine.Permanent{Card: card, Owner: p, EnteredUnder: p}
	}
	players := make([]engine.PlayerStart, 3)
	for i := range players {
		players[i] = engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Island", "Island")}
	}
	return mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain, Players: players,
		Battlefield: append(permanentsNamed("Steel Hellkite", "Plains", "Plains", "Plains", "Plains", "Grizzly Bears"),
			of(1, "Grizzly Bears"), of(1, "Hill Giant"), of(1, "Island"), of(2, "Grizzly Bears")),
	})
}

// mustDestroyWithHellkite has player 0 activate "{X}: Destroy each nonland permanent with mana value X ..." with the value of X, and it resolve.
func mustDestroyWithHellkite(t *testing.T, g *engine.Game, x int) {
	t.Helper()

	mustActivate(t, g, "Steel Hellkite", 1, engine.CastChoices{X: x})
	mustResolveStack(t, g)
}

// TestSteelHellkiteDestroysWhatThePlayerItDealtCombatDamageControls checks "{X}: Destroy each nonland permanent with mana value X whose controller was dealt combat damage
// by this creature this turn.": neither its controller's, nor another opponent's, nor a land, nor a permanent of another mana value.
func TestSteelHellkiteDestroysWhatThePlayerItDealtCombatDamageControls(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		x    int
		want []string
	}{
		{x: 2, want: []string{"Grizzly Bears"}},
		{x: 4, want: []string{"Hill Giant"}},
		{x: 0},
	} {
		t.Run(strconv.Itoa(tc.x), func(t *testing.T) {
			t.Parallel()

			g := hellkiteAt(t)
			mustAttackWithFirstAndResolve(t, g)
			mustPassTo(t, g, 3, model.StepPostcombatMain)

			mustDestroyWithHellkite(t, g, tc.x)

			if got := names(g, g.Graveyard(1)); !slices.Equal(got, tc.want) {
				t.Errorf("Graveyard(1) = %v, want %v", got, tc.want)
			}
			if got := slices.Concat(g.Graveyard(0), g.Graveyard(2)); len(got) != 0 {
				t.Errorf("the graveyards of players 0 and 2 = %v, want them empty", names(g, got))
			}
		})
	}
}

// TestSteelHellkiteForgetsTheCombatDamageOfAnEarlierTurn checks "this turn": neither before it has dealt damage nor on the next turn does it destroy anything.
func TestSteelHellkiteForgetsTheCombatDamageOfAnEarlierTurn(t *testing.T) {
	t.Parallel()

	for _, attacked := range []bool{false, true} {
		g := hellkiteAt(t)
		if attacked {
			mustAttackWithFirstAndResolve(t, g)
			mustPassTo(t, g, 4, model.StepUpkeep)
			mustPass(t, g, 1)
			mustPass(t, g, 2)
		}

		mustDestroyWithHellkite(t, g, 2)

		if got := g.Graveyard(1); len(got) != 0 {
			t.Errorf("Graveyard(1) = %v after attacking %t, want it empty", names(g, got), attacked)
		}
	}
}

// TestSteelHellkiteActivatesItsDestructionOnceATurnAndPumpsAsOften checks "{2}: This creature gets +1/+0 until end of turn." and "Activate only once each turn.".
func TestSteelHellkiteActivatesItsDestructionOnceATurnAndPumpsAsOften(t *testing.T) {
	t.Parallel()

	g := hellkiteAt(t)
	for range 2 {
		mustActivate(t, g, "Steel Hellkite", 0, engine.CastChoices{})
		mustResolveStack(t, g)
	}
	mustDestroyWithHellkite(t, g, 0)

	if got := mustPermanentNamed(t, g, 0, "Steel Hellkite").Power; got != 7 {
		t.Errorf("Steel Hellkite has %d power, want 7", got)
	}
	if err := g.ActivateAbility(0, mustPermanentNamed(t, g, 0, "Steel Hellkite").ID, 1, engine.CastChoices{}); err == nil {
		t.Error("ActivateAbility(Steel Hellkite) a second time = nil error, want one")
	}
}

// TestSteelHellkiteCountsCombatDamageAlone checks "dealt combat damage by this creature": the damage Chandra's Ignition has it deal is none.
func TestSteelHellkiteCountsCombatDamageAlone(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Chandra's Ignition"}}, {Life: 20}},
		Battlefield: append(permanentsNamed("Steel Hellkite", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain"),
			engine.Permanent{Card: "Marble Diamond", Owner: 1, EnteredUnder: 1}),
	})
	hellkite := mustPermanentNamed(t, g, 0, "Steel Hellkite").ID
	if err := g.CastSpell(0, mustInHand(t, g, "Chandra's Ignition"), engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(hellkite)}}}); err != nil {
		t.Fatalf("CastSpell(0, Chandra's Ignition) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	if player, _ := g.Player(1); player.Life != 15 {
		t.Fatalf("Life of player 1 = %d, want 15", player.Life)
	}

	mustDestroyWithHellkite(t, g, 2)

	mustPermanentNamed(t, g, 1, "Marble Diamond")
}
