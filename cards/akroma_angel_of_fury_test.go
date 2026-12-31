package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// TestAkromaAngelOfFuryCastFaceDown checks "Morph {3}{R}{R}{R}": Akroma is cast as a 2/2 face-down creature for {3}.
func TestAkromaAngelOfFuryCastFaceDown(t *testing.T) {
	t.Parallel()

	_, hidden := mustCastAkromaFaceDown(t)

	if !hidden.FaceDown || hidden.Power != 2 || hidden.Toughness != 2 || hidden.Colors != 0 || hidden.Keywords != 0 || hidden.Supertypes != 0 {
		t.Fatalf("Object(%d) = %+v, want a face-down 2/2 with nothing of Akroma's", hidden.ID, hidden)
	}
}

// TestAkromaAngelOfFuryTurnedFaceUpForHerMorphCost checks "Morph {3}{R}{R}{R}": Akroma, face down, is turned face up by paying it.
func TestAkromaAngelOfFuryTurnedFaceUpForHerMorphCost(t *testing.T) {
	t.Parallel()

	g, hidden := mustCastAkromaFaceDown(t)

	if err := g.Perform(0, engine.Action{Kind: engine.ActionKindTurnFaceUp, Object: hidden.ID, ByMorph: true}); err != nil {
		t.Fatalf("Perform(0, turn face up %d) returned unexpected error: %v", hidden.ID, err)
	}

	got := mustPermanent(t, g, hidden.ID)
	if got.FaceDown || got.Name != "Akroma, Angel of Fury" || got.Power != 6 || got.Toughness != 6 || !got.Keywords.Has(model.KeywordFlying) {
		t.Errorf("Object(%d) = %+v, want Akroma face up", got.ID, got)
	}
}

// TestAkromaAngelOfFuryGetsPlusOnePlusZeroForRed checks "{R}: Akroma gets +1/+0 until end of turn.".
func TestAkromaAngelOfFuryGetsPlusOnePlusZeroForRed(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, threePlayers(permanentsNamed("Akroma, Angel of Fury", "Mountain")...))
	akroma := mustPermanentNamed(t, g, 0, "Akroma, Angel of Fury")

	mustActivateAndResolve(t, g, "Akroma, Angel of Fury", 2)

	if got := mustPermanent(t, g, akroma.ID); got.Power != 7 || got.Toughness != 6 {
		t.Errorf("Object(%d) is a %d/%d, want 7/6", got.ID, got.Power, got.Toughness)
	}
}

// mustCastAkromaFaceDown has player 0, with nine Mountains, cast Akroma face down and let her resolve, and returns the game and the permanent.
func mustCastAkromaFaceDown(t *testing.T) (*engine.Game, engine.Object) {
	t.Helper()

	s := threePlayers(permanentsNamed("Mountain", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain", "Mountain")...)
	s.Players[0].Hand = []string{"Akroma, Angel of Fury"}
	g := mustGameAt(t, s)

	id := mustInHand(t, g, "Akroma, Angel of Fury")
	if err := g.CastSpell(0, id, engine.CastChoices{Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindMorph}}); err != nil {
		t.Fatalf("CastSpell(0, Akroma, morph) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	return g, mustPermanentNamed(t, g, 0, "")
}
