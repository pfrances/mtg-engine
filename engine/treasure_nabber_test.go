package engine_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestRule611_2a_TreasureNabberGainsControlOfAnArtifactAnOpponentTapsForManaUntilTheEndOfItsControllersNextTurn checks 603.2, 611.2a, 605.3b: the artifact's mana goes to the opponent
// who tapped it, and its controller then has it until the end of their next turn, when it goes back to its owner.
func TestRule611_2a_TreasureNabberGainsControlOfAnArtifactAnOpponentTapsForManaUntilTheEndOfItsControllersNextTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Treasure Nabber")
	ring := engine.PutOntoBattlefield(g, 1, "Sol Ring")
	g.PassPriority()
	mustTapForMana(t, g, 1, ring)
	passAll(g)

	if !controls(g, 0, ring) {
		t.Fatalf("Permanents(0) = %q, Permanents(1) = %q, want Sol Ring player 0's", permanentNames(g, 0), permanentNames(g, 1))
	}
	if got := g.ManaInPool(1, engine.ColorColorless); got != 2 {
		t.Errorf("colorless mana in player 1's pool = %d, want 2: the mana is theirs", got)
	}
	mustPassUntil(t, g, 5, engine.StepEnd)
	if !controls(g, 0, ring) {
		t.Errorf("Permanents(0) = %q, want Sol Ring still theirs during their next turn", permanentNames(g, 0))
	}
	mustPassUntil(t, g, 6, engine.StepUpkeep)
	if !controls(g, 1, ring) || controls(g, 0, ring) {
		t.Errorf("Permanents(1) = %q, Permanents(0) = %q, want Sol Ring back with player 1 once their next turn ended", permanentNames(g, 1), permanentNames(g, 0))
	}
}

// TestRule603_2_TreasureNabberTriggersOnlyForAnOpponentTappingAnArtifact checks 603.2: tapping a land, or its own controller tapping an artifact, doesn't trigger it.
func TestRule603_2_TreasureNabberTriggersOnlyForAnOpponentTappingAnArtifact(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Treasure Nabber")
	ring := engine.PutOntoBattlefield(g, 0, "Sol Ring")
	island := engine.PutOntoBattlefield(g, 1, "Island")
	mustTapForMana(t, g, 0, ring)
	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %q after its controller tapped Sol Ring, want none", names(g, got))
	}
	g.PassPriority()
	mustTapForMana(t, g, 1, island)
	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %q after an opponent tapped an Island, want none", names(g, got))
	}
}
