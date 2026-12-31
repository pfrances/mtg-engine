package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestReconnaissanceMissionDrawsForEachCreatureHittingAPlayer checks "Whenever a creature you control deals combat damage to a player, you may draw a card.".
func TestReconnaissanceMissionDrawsForEachCreatureHittingAPlayer(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		chooser engine.Chooser
		want    int
	}{"drawing": {engine.DefaultChooser{}, 2}, "declining": {decliningToDraw{}, 0}} {
		g := mustGameChoosingAt(t, c.chooser, mainPhase(nil, permanentsNamed("Reconnaissance Mission", "Grizzly Bears", "Hill Giant")...))

		mustAttackWith(t, g, []string{"Grizzly Bears", "Hill Giant"}, []model.PlayerID{1, 1})

		if got := handSize(g); got != c.want {
			t.Errorf("%s: cards in hand = %d, want %d", name, got, c.want)
		}
	}
}

// TestReconnaissanceMissionSeesNoCreatureOfAnOpponents checks "you control".
func TestReconnaissanceMissionSeesNoCreatureOfAnOpponents(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, with(theirs("Grizzly Bears"), "Reconnaissance Mission")...)
	s.Active = 1
	g := mustGameAt(t, s)

	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: mustPermanentNamed(t, g, 1, "Grizzly Bears").ID, Defender: 0})
	mustPassTo(t, g, 3, model.StepPostcombatMain)

	if got := [2]int{lifeOfEach(g)[0], handSize(g)}; got != [2]int{18, 0} {
		t.Errorf("your life and cards in hand = %v, want [18 0]", got)
	}
}

// TestReconnaissanceMissionCycles checks "Cycling {2}".
func TestReconnaissanceMissionCycles(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Reconnaissance Mission"}, lands("Island", 2)...))

	if err := g.ActivateAbility(0, g.Hand(0)[0], 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, cycling) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := [2]int{handSize(g), len(g.Graveyard(0))}; got != [2]int{1, 1} {
		t.Errorf("cards in hand and in the graveyard = %v, want [1 1]", got)
	}
}
