package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTeferisReproachPhasesOutTheOpponentsNonlandPermanentsAndKeepsTheirLifeTotal checks "All nonland permanents they control phase out",
// "their life total can't change", "they gain protection from everything" and "Exile Teferi's Reproach".
func TestTeferisReproachPhasesOutTheOpponentsNonlandPermanentsAndKeepsTheirLifeTotal(t *testing.T) {
	t.Parallel()

	g := mustTeferisReproachGame(t, 0)

	if got, want := names(g, g.Permanents(1)), []string{"Mountain"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(1) = %q, want %q", got, want)
	}
	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Teferi's Reproach"}) {
		t.Errorf("Exile() = %q, want the Reproach", got)
	}
	bolt := mustInHand(t, g, "Lightning Bolt")
	if err := g.CastSpell(0, bolt, engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(1)}}}); err == nil {
		t.Errorf("CastSpell(0, Lightning Bolt at player 1) returned no error, want them protected")
	}
	mustCastAndResolve(t, g, "Exsanguinate")
	for _, p := range []model.PlayerID{0, 1} {
		if got := mustPlayer(t, g, p).Life; got != 20 {
			t.Errorf("Player(%d).Life = %d, want 20", p, got)
		}
	}
}

// TestTeferisReproachLastsUntilThatPlayersNextTurn checks "Until that player's next turn": cast during the turn of player 0, it ends as the turn of player 1
// begins (611.2a), though player 0's next turn is still to come; cast during the turn of player 1, it lasts through player 0's.
func TestTeferisReproachLastsUntilThatPlayersNextTurn(t *testing.T) {
	t.Parallel()

	boltsPlayer1 := func(g *engine.Game) error {
		return g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(1)}}})
	}
	t.Run("cast_in_the_casters_turn", func(t *testing.T) {
		t.Parallel()

		g := mustTeferisReproachGame(t, 0)
		mustPassRoundsUntil(t, g, 1)
		mustPass(t, g, 1) // player 1 passes, and player 0 has priority
		if err := boltsPlayer1(g); err != nil {
			t.Errorf("CastSpell(0, Lightning Bolt at player 1) in player 1's turn returned unexpected error: %v", err)
		}
	})
	t.Run("cast_in_the_targets_turn", func(t *testing.T) {
		t.Parallel()

		g := mustTeferisReproachGame(t, 1)
		mustPassRoundsUntil(t, g, 0)
		if err := boltsPlayer1(g); err == nil {
			t.Errorf("CastSpell(0, Lightning Bolt at player 1) in player 0's turn returned no error, want them protected until their own next turn")
		}
		mustPassRoundsUntil(t, g, 1)
		mustPass(t, g, 1)
		if err := boltsPlayer1(g); err != nil {
			t.Errorf("CastSpell(0, Lightning Bolt at player 1) in player 1's next turn returned unexpected error: %v", err)
		}
	})
}

// mustTeferisReproachGame is a game in which player 0, with priority in the main phase of the active player, has cast Teferi's Reproach at player 1,
// who has a Grizzly Bears and a Mountain, and it has resolved. Player 0 then holds Lightning Bolt and Exsanguinate, with the lands to cast either.
func mustTeferisReproachGame(t *testing.T, active model.PlayerID) *engine.Game {
	t.Helper()

	s := engine.Start{
		Turn: 2, Active: active, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Teferi's Reproach", "Lightning Bolt", "Exsanguinate"}, Library: engine.NewLibrary("Island", "Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island", "Island", "Island")},
		},
		Battlefield: []engine.Permanent{
			{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}, {Card: "Mountain", Owner: 1, EnteredUnder: 1},
			{Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Mountain"}, {Card: "Swamp"}, {Card: "Swamp"},
		},
	}
	g := mustGameAt(t, s)
	if active != 0 {
		mustPass(t, g, 1)
	}
	mustCast(t, g, "Teferi's Reproach", model.TargetPlayer(1))
	mustResolveStack(t, g)
	return g
}
