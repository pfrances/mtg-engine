package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestTeferisProtectionPhasesOutItsControllersPermanentsAndExilesItself checks "All permanents you control phase out" and "Exile Teferi's Protection",
// which leaves the permanents of the other players.
func TestTeferisProtectionPhasesOutItsControllersPermanentsAndExilesItself(t *testing.T) {
	t.Parallel()

	g := mustTeferisProtectionGame(t, 1)

	if got := names(g, g.Permanents(0)); len(got) != 0 {
		t.Errorf("Permanents(0) = %q, want none", got)
	}
	if got := len(g.Permanents(1)); got != 5 {
		t.Errorf("len(Permanents(1)) = %d, want 5", got)
	}
	if got, want := names(g, g.Exile()), []string{"Teferi's Protection"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
}

// TestTeferisProtectionKeepsItsControllersLifeTotalAsItIs checks "your life total can't change": Exsanguinate with X = 2 takes no life from them,
// and its caster gains none (119.10).
func TestTeferisProtectionKeepsItsControllersLifeTotalAsItIs(t *testing.T) {
	t.Parallel()

	g := mustTeferisProtectionGame(t, 1)
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{X: 2}); err != nil {
		t.Fatalf("CastSpell(1, Exsanguinate) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	for _, p := range []model.PlayerID{0, 1} {
		if got := mustPlayer(t, g, p).Life; got != 20 {
			t.Errorf("Player(%d).Life = %d, want 20", p, got)
		}
	}
}

// TestTeferisProtectionLastsUntilItsControllersNextTurn checks "Until your next turn": cast during player 0's turn, player 1's Hope Charm
// can't target player 0 during the turn of player 1 that follows, and can once player 0's next turn has begun.
func TestTeferisProtectionLastsUntilItsControllersNextTurn(t *testing.T) {
	t.Parallel()

	g := mustTeferisProtectionGame(t, 0)
	charm := g.Hand(1)[1]
	mayTargetPlayer0 := func() bool {
		return slices.ContainsFunc(g.CastOptions(1, charm, engine.CastChoices{}).Modes, func(m choices.ModeOption) bool {
			return m.Mode == 1 && slices.ContainsFunc(m.Targets[0].Candidates, func(c model.Target) bool { return c == model.TargetPlayer(0) })
		})
	}
	mustPassRoundsUntil(t, g, 1)
	if mayTargetPlayer0() {
		t.Errorf("Hope Charm may target player 0 during player 1's turn, want it not to")
	}
	mustPassRoundsUntil(t, g, 0)
	if !mayTargetPlayer0() {
		t.Errorf("Hope Charm may not target player 0 during their turn %d, want it to", g.Turn())
	}
	if got := len(g.Permanents(0)); got != 3 {
		t.Errorf("len(Permanents(0)) = %d, want 3: they phased in (502.1)", got)
	}
}

// mustTeferisProtectionGame is a game in which player 0, in the active player's main phase, has cast Teferi's Protection with their three Plains, and it has resolved.
// Player 1 holds Exsanguinate and Hope Charm, with the lands to cast either.
func mustTeferisProtectionGame(t *testing.T, active model.PlayerID) *engine.Game {
	t.Helper()

	s := engine.Start{
		Turn: 2, Active: active, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Teferi's Protection"}, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Hand: []string{"Exsanguinate", "Hope Charm"}, Library: engine.NewLibrary("Island", "Island")},
		},
		Battlefield: []engine.Permanent{{Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}},
	}
	for _, name := range []string{"Swamp", "Swamp", "Swamp", "Swamp", "Plains"} {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name, Owner: 1, EnteredUnder: 1})
	}
	g := mustGameAt(t, s)
	if active != 0 {
		mustPass(t, g, 1)
	}
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Teferi's Protection) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	return g
}

// mustPassRoundsUntil passes rounds until player p's turn.
func mustPassRoundsUntil(t *testing.T, g *engine.Game, p model.PlayerID) {
	t.Helper()

	for range 30 {
		if g.ActivePlayer() == p {
			return
		}
		passRound(t, g)
	}
	t.Fatalf("the turn of player %d didn't begin", p)
}
