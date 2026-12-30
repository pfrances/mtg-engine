package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestBedrockTortoiseGivesNoHexproofInATurnWhosePlayerLeft checks "During your turn, creatures you control have hexproof." in the turn of a player who left
// the game during it, which continues without an active player (800.4j): it is not the next player's turn.
func TestBedrockTortoiseGivesNoHexproofInATurnWhosePlayerLeft(t *testing.T) {
	t.Parallel()

	s := threePlayers(opponents("Bedrock Tortoise")...)
	g := mustGameAt(t, s)
	if err := g.Concede(0); err != nil {
		t.Fatalf("Concede(0) returned unexpected error: %v", err)
	}

	if mustPermanentNamed(t, g, 1, "Bedrock Tortoise").Keywords.Has(model.KeywordHexproof) {
		t.Error("Bedrock Tortoise has hexproof in the turn of player 0, who left, want none")
	}
}
