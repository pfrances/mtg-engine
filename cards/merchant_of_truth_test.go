package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestMerchantOfTruthInvestigatesAndItsCluesHaveExalted checks "Whenever a nontoken creature you control dies, investigate." and "Clues you control have exalted.":
// each death makes a Clue, and each Clue gives +1/+1 to the creature that attacks alone.
func TestMerchantOfTruthInvestigatesAndItsCluesHaveExalted(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Fateful Absence", "Fateful Absence"}}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Merchant of Truth"}, {Card: "Grizzly Bears"}, {Card: "Hill Giant"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"},
		},
	})
	merchant := g.Permanents(0)[0]

	mustCastAt(t, g, mustPermanentNamed(t, g, 0, "Grizzly Bears").ID)
	mustCastAt(t, g, mustPermanentNamed(t, g, 0, "Hill Giant").ID)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: merchant, Defender: 1})
	mustResolveStack(t, g)

	// Two Clues from the Merchant's deaths and two from Fateful Absence, whose controller investigates.
	if clues, power := countNamed(g, 0, "Clue Token"), mustObject(t, g, merchant).Power; clues != 4 || power != 6 {
		t.Errorf("Clue Tokens = %d, Object(Merchant of Truth).Power = %d, want 4 and 6", clues, power)
	}
}

// TestMerchantOfTruthDoesntInvestigateForATokenOrAnOpponentsCreature checks "a nontoken creature you control".
func TestMerchantOfTruthDoesntInvestigateForATokenOrAnOpponentsCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Fateful Absence"}}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Merchant of Truth"}, {Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}, {Card: "Plains"}, {Card: "Plains"},
		},
	})

	mustCastAt(t, g, mustPermanentNamed(t, g, 1, "Grizzly Bears").ID)

	if got := countNamed(g, 0, "Clue Token"); got != 0 {
		t.Errorf("player 0's Clue Tokens = %d, want 0", got)
	}
}

// TestMerchantOfTruthDoesntGiveAnOpponentsCluesExalted checks "Clues you control": player 1 gets a Clue from Fateful Absence, and their Hill Giant attacks alone.
func TestMerchantOfTruthDoesntGiveAnOpponentsCluesExalted(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Fateful Absence"}}, {Life: 20, Library: engine.NewLibrary("Island")}},
		Battlefield: []engine.Permanent{
			{Card: "Merchant of Truth"}, {Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}, {Card: "Hill Giant", Owner: 1, EnteredUnder: 1},
			{Card: "Plains"}, {Card: "Plains"},
		},
	})
	giant := mustPermanentNamed(t, g, 1, "Hill Giant").ID
	mustCastAt(t, g, mustPermanentNamed(t, g, 1, "Grizzly Bears").ID)
	mustPassTo(t, g, 4, model.StepDeclareAttackers)

	if err := g.DeclareAttackers(1, []model.Attack{{Attacker: giant, Defender: 0}}); err != nil {
		t.Fatalf("DeclareAttackers(1, Hill Giant) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if clues, power := countNamed(g, 1, "Clue Token"), mustObject(t, g, giant).Power; clues != 1 || power != 3 {
		t.Errorf("player 1's Clue Tokens = %d, Object(Hill Giant).Power = %d, want 1 and 3", clues, power)
	}
}
