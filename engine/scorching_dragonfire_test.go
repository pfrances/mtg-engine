package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// scorch has player 0 cast Scorching Dragonfire at the permanent and lets it resolve.
func scorch(t *testing.T, g *engine.Game, target model.ObjectID) {
	t.Helper()

	mustCastWith(t, g, 0, "Scorching Dragonfire", engine.CastChoices{Targets: oneEach(model.TargetObject(target))}, model.ColorColorless, R)
	resolveStack(t, g)
}

// castDelugeForFour has player p cast Toxic Deluge with X = 4 and lets it resolve.
func castDelugeForFour(t *testing.T, g *engine.Game, p model.PlayerID) {
	t.Helper()

	mustCastWith(t, g, p, "Toxic Deluge", engine.CastChoices{X: 4}, model.ColorColorless, model.ColorColorless, B)
	resolveStack(t, g)
}

// TestRule614_1a_ScorchingDragonfireExilesItsTargetIfItWouldDieThisTurn checks 614.1a, 704.5g, 700.4: player 0's Scorching Dragonfire deals 3 damage to player 1's Hill Giant (3/3),
// which is destroyed for lethal damage, and so goes to exile instead of the graveyard.
func TestRule614_1a_ScorchingDragonfireExilesItsTargetIfItWouldDieThisTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")

	scorch(t, g, giant)

	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Hill Giant"}) {
		t.Errorf("Exile() = %q, want the Hill Giant exiled", got)
	}
	if got := names(g, g.Graveyard(1)); len(got) != 0 {
		t.Errorf("Graveyard(1) = %q, want it empty: the Hill Giant was exiled instead", got)
	}
}

// TestRule700_4_ScorchingDragonfireExilesItsTargetHoweverItDiesThisTurnAndNoOtherCreature checks 700.4, 704.5f, 614.1a: a creature that would die this turn for any reason is exiled,
// not just for lethal damage (the rulings of Scorching Dragonfire), and only the target is. Player 0's Dragonfire leaves player 1's Giant Spider (2/4) with 3 damage; player 0's Toxic Deluge
// with X = 4 then gives it toughness 0, so it goes to exile, while player 1's Grizzly Bears, which the Dragonfire didn't name, go to the graveyard.
func TestRule700_4_ScorchingDragonfireExilesItsTargetHoweverItDiesThisTurnAndNoOtherCreature(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	spider := engine.PutOntoBattlefield(g, 1, "Giant Spider")
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	scorch(t, g, spider)
	if !controls(g, 1, spider) {
		t.Fatalf("Permanents(1) = %q, want the Giant Spider to survive 3 damage", permanentNames(g, 1))
	}

	castDelugeForFour(t, g, 0)

	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Giant Spider"}) {
		t.Errorf("Exile() = %q, want the Giant Spider alone exiled", got)
	}
	if got := names(g, g.Graveyard(1)); !slices.Equal(got, []string{"Grizzly Bears"}) {
		t.Errorf("Graveyard(1) = %q, want the Grizzly Bears in it", got)
	}
}

// TestRule704_5i_ScorchingDragonfireExilesAPlaneswalkerItLeavesWithNoLoyalty checks 704.5i, 120.3c, 700.4, 614.1a: player 0's Dragonfire removes the three loyalty counters of
// player 1's Liliana, the Last Hope, which a state-based action puts into the graveyard; that is dying, so she goes to exile instead.
func TestRule704_5i_ScorchingDragonfireExilesAPlaneswalkerItLeavesWithNoLoyalty(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	walker := putWalker(g, 1, "Liliana, the Last Hope", 3)

	scorch(t, g, walker)

	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Liliana, the Last Hope"}) {
		t.Errorf("Exile() = %q, want Liliana exiled", got)
	}
	if got := names(g, g.Graveyard(1)); len(got) != 0 {
		t.Errorf("Graveyard(1) = %q, want it empty", got)
	}
}

// TestRule514_2_ScorchingDragonfiresReplacementEndsInTheCleanupStep checks 514.2, 611.2a: on turn 1 player 0's Dragonfire leaves player 1's Giant Spider alive, and on turn 2, in player 1's upkeep
// once players 1 and 2 have passed (117.3d), player 0's Dismember kills it: it goes to the graveyard, as the replacement lasted this turn only.
func TestRule514_2_ScorchingDragonfiresReplacementEndsInTheCleanupStep(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	spider := engine.PutOntoBattlefield(g, 1, "Giant Spider")
	scorch(t, g, spider)
	mustPassUntil(t, g, 2, model.StepUpkeep)
	mustPassToPlayer(t, g, 0)

	mustCastWith(t, g, 0, "Dismember", engine.CastChoices{Targets: oneEach(model.TargetObject(spider))}, model.ColorColorless, B, B)
	resolveStack(t, g)

	if got := names(g, g.Graveyard(1)); !slices.Equal(got, []string{"Giant Spider"}) {
		t.Errorf("Graveyard(1) = %q, want the Giant Spider: the replacement ended in turn 1's cleanup step", got)
	}
	if got := names(g, g.Exile()); len(got) != 0 {
		t.Errorf("Exile() = %q, want it empty", got)
	}
}

// TestRule400_7_ScorchingDragonfireDoesntExileItsTargetOnceItHasLeftAndReturned checks 400.7, 614.1a: player 0's Dragonfire targets their own Giant Spider, Teferi, Time Raveler's −3
// returns it to hand, which isn't dying (700.4), so the replacement doesn't apply to that move, and player 0 casts it again; it is a new object, so Toxic Deluge with X = 4 puts it into the graveyard.
func TestRule400_7_ScorchingDragonfireDoesntExileItsTargetOnceItHasLeftAndReturned(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	spider := engine.PutOntoBattlefield(g, 0, "Giant Spider")
	walker := putWalker(g, 0, teferi, 4)
	scorch(t, g, spider)
	if err := g.ActivateAbility(0, walker, teferiMinusThree, engine.CastChoices{Targets: oneEach(model.TargetObject(spider))}); err != nil {
		t.Fatalf("ActivateAbility(0, Teferi, -3) returned unexpected error: %v", err)
	}
	resolveStack(t, g)
	i := slices.IndexFunc(g.Hand(0), func(id model.ObjectID) bool { return g.Name(id) == "Giant Spider" })
	if i < 0 {
		t.Errorf("Hand(0) = %q, want the Giant Spider returned to its owner's hand: leaving the battlefield for a hand isn't dying (700.4), so the replacement doesn't apply", names(g, g.Hand(0)))
		return
	}
	mustCastID(t, g, 0, g.Hand(0)[i], engine.CastChoices{}, model.ColorColorless, model.ColorColorless, model.ColorColorless, G)
	resolveStack(t, g)

	castDelugeForFour(t, g, 0)

	if got := names(g, g.Graveyard(0)); !slices.Contains(got, "Giant Spider") {
		t.Errorf("Graveyard(0) = %q, want the new Giant Spider in it", got)
	}
	if got := names(g, g.Exile()); len(got) != 0 {
		t.Errorf("Exile() = %q, want it empty: the replacement was about the Spider that left", got)
	}
}
