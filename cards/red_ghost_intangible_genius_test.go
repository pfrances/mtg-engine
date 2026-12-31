package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const redGhost = "Red Ghost, Intangible Genius"

// TestRedGhostWardsOffAnOpponentsSpell checks "Ward {2}".
func TestRedGhostWardsOffAnOpponentsSpell(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Lightning Bolt", []string{"Mountain"}, redGhost))
	target := mustPermanentNamed(t, g, 0, redGhost).ID

	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(target)}}}); err != nil {
		t.Fatalf("CastSpell(1, Lightning Bolt) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := countNamed(g, 0, redGhost); got != 1 {
		t.Error("Red Ghost was destroyed by a Bolt nothing more was paid for")
	}
}

// TestRedGhostCantBeBlocked checks "Red Ghost can't be blocked.".
func TestRedGhostCantBeBlocked(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(theirs("Grizzly Bears"), redGhost)...))
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	attacker := mustPermanentNamed(t, g, 0, redGhost).ID
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
	mustPassTo(t, g, 3, model.StepDeclareBlockers)

	if err := g.DeclareBlockers(1, []model.Block{{Blocker: mustPermanentNamed(t, g, 1, "Grizzly Bears").ID, Attacker: attacker}}); err == nil {
		t.Error("DeclareBlockers() returned no error")
	}
}

// TestRedGhostCreatesAnApeAsYouDrawYourSecondCard checks "Whenever you draw your second card each turn, create a 3/3 red Ape Villain creature token with haste.".
func TestRedGhostCreatesAnApeAsYouDrawYourSecondCard(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Careful Study"}, with(lands("Island", 1), redGhost)...))

	mustCast(t, g, "Careful Study")
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Ape Token"); got != 1 {
		t.Fatalf("Apes = %d, want 1", got)
	}
	ape := mustPermanentNamed(t, g, 0, "Ape Token")
	if ape.Power != 3 || ape.Toughness != 3 || !ape.Keywords.Has(model.KeywordHaste) || !ape.Subtypes.Has("Villain") || !ape.Colors.Has(model.ColorRed) {
		t.Errorf("token = %d/%d %v %v, want a 3/3 red Ape Villain with haste", ape.Power, ape.Toughness, ape.Subtypes, ape.Keywords)
	}
}

// TestRedGhostIgnoresAnOpponentsSecondDraw checks "you draw your second card".
func TestRedGhostIgnoresAnOpponentsSecondDraw(t *testing.T) {
	t.Parallel()

	s := opponentsTurn("Careful Study", []string{"Island"}, redGhost)
	s.Players[1].Library = engine.NewLibrary("Forest", "Forest")
	g := mustGameAt(t, s)

	mustOpponentCastAndResolve(t, g)

	if got := countNamed(g, 0, "Ape Token"); got != 0 {
		t.Errorf("Apes = %d, want 0", got)
	}
}
