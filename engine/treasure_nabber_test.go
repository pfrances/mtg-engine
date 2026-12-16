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

// TestRule611_2a_TreasureNabberTriggeredOnAnOpponentsTurnEndsAtTheEndOfItsControllersNextTurn checks 611.2a: "your next turn" is the next turn of the Nabber's controller,
// who isn't the active player when it triggers, so they keep the artifact through the turns of the others before it.
func TestRule611_2a_TreasureNabberTriggeredOnAnOpponentsTurnEndsAtTheEndOfItsControllersNextTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Treasure Nabber")
	ring := engine.PutOntoBattlefield(g, 1, "Sol Ring")
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	mustTapForMana(t, g, 1, ring)
	passAll(g)

	if !controls(g, 0, ring) {
		t.Fatalf("Permanents(0) = %q, want Sol Ring player 0's", permanentNames(g, 0))
	}
	mustPassUntil(t, g, 4, engine.StepEnd)
	if !controls(g, 0, ring) {
		t.Errorf("Permanents(0) = %q, want Sol Ring still theirs at the end of turn 4: their next turn is the fifth", permanentNames(g, 0))
	}
	mustPassUntil(t, g, 5, engine.StepEnd)
	if !controls(g, 0, ring) {
		t.Errorf("Permanents(0) = %q, want Sol Ring still theirs during their next turn", permanentNames(g, 0))
	}
	mustPassUntil(t, g, 6, engine.StepUpkeep)
	if !controls(g, 1, ring) {
		t.Errorf("Permanents(1) = %q, want Sol Ring back with player 1 once their next turn ended", permanentNames(g, 1))
	}
}

// TestRule605_1a_TreasureNabberTriggersForAnArtifactLandTappedForMana checks 605.1a, 603.2: a land that is also an artifact is an artifact an opponent taps for mana.
func TestRule605_1a_TreasureNabberTriggersForAnArtifactLandTappedForMana(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Treasure Nabber")
	seat := engine.PutOntoBattlefield(g, 1, "Seat of the Synod")
	g.PassPriority()
	mustTapForMana(t, g, 1, seat)
	passAll(g)

	if !controls(g, 0, seat) {
		t.Errorf("Permanents(0) = %q, Permanents(1) = %q, want Seat of the Synod player 0's", permanentNames(g, 0), permanentNames(g, 1))
	}
	if got := g.ManaInPool(1, engine.ColorBlue); got != 1 {
		t.Errorf("blue mana in player 1's pool = %d, want 1", got)
	}
}

// TestRule611_2a_TreasureNabberTriggeredRightBeforeItsControllersTurnEndsWithThatTurn checks 611.2a: triggered on the turn before its controller's, "until the end of your next turn"
// is the end of the turn that follows at once.
func TestRule611_2a_TreasureNabberTriggeredRightBeforeItsControllersTurnEndsWithThatTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Treasure Nabber")
	ring := engine.PutOntoBattlefield(g, 0, "Sol Ring")
	mustTapForMana(t, g, 0, ring)
	passAll(g)
	if !controls(g, 1, ring) {
		t.Fatalf("Permanents(1) = %q, want Sol Ring player 1's", permanentNames(g, 1))
	}

	mustPassUntil(t, g, 3, engine.StepUpkeep)

	if !controls(g, 0, ring) {
		t.Errorf("Permanents(0) = %q, want Sol Ring back with player 0 once player 1's next turn, the one that followed, ended", permanentNames(g, 0))
	}
}

// TestRule106_12a_AnArtifactThatAddsNoManaIsNotTappedForMana checks 106.12a, 903.4f: Arcane Signet, tapped by a player without a commander, adds nothing, so Treasure Nabber doesn't trigger.
func TestRule106_12a_AnArtifactThatAddsNoManaIsNotTappedForMana(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Treasure Nabber")
	signet := engine.PutOntoBattlefield(g, 1, "Arcane Signet")
	g.PassPriority()
	mustTapForMana(t, g, 1, signet)

	if tapped, _ := g.IsTapped(signet); !tapped {
		t.Errorf("IsTapped(Arcane Signet) = false, want true: its ability was activated")
	}
	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %q, want none: no mana was produced", names(g, got))
	}
}
