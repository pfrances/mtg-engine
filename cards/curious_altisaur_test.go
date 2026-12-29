package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCuriousAltisaurDrawsAsYourDinosaurDealsCombatDamageToAPlayer checks "Whenever a Dinosaur you control deals combat damage to a player, draw a card.".
func TestCuriousAltisaurDrawsAsYourDinosaurDealsCombatDamageToAPlayer(t *testing.T) {
	t.Parallel()

	for card, want := range map[string]int{"Gigantosaurus": 1, "Hill Giant": 0} {
		g := mustGameAt(t, mainPhase(nil, permanentsNamed(card, "Curious Altisaur")...))
		mustAttackWithFirstAndResolve(t, g)

		mustPassTo(t, g, 3, model.StepEndOfCombat)
		mustResolveStack(t, g)

		if got := handSize(g); got != want {
			t.Errorf("hand after %s hit = %d cards, want %d", card, got, want)
		}
	}
}

// TestCuriousAltisaurDrawsNothingForAnOpponentsDinosaur checks "a Dinosaur you control".
func TestCuriousAltisaurDrawsNothingForAnOpponentsDinosaur(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, with(opponents("Gigantosaurus"), "Curious Altisaur")...)
	s.Active = 1
	g := mustGameAt(t, s)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	if err := g.DeclareAttackers(1, []engine.Attack{{Attacker: g.Permanents(1)[0], Defender: 0}}); err != nil {
		t.Fatalf("DeclareAttackers(1, Gigantosaurus) returned unexpected error: %v", err)
	}

	mustPassTo(t, g, 3, model.StepEndOfCombat)
	mustResolveStack(t, g)

	if got := handSize(g); got != 0 {
		t.Errorf("hand = %d cards, want 0", got)
	}
}
