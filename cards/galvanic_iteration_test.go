package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// boltsAndIteration is player 0 with the cards in hand and the mana for them.
func boltsAndIteration(hand ...string) engine.Start {
	return mainPhase(hand, append(lands("Mountain", 7), lands("Island", 3)...)...)
}

// TestGalvanicIterationCopiesOnlyTheNextInstantOrSorcery checks "When you next cast an instant or sorcery spell this turn, copy that spell.".
func TestGalvanicIterationCopiesOnlyTheNextInstantOrSorcery(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		casts []string
		life  int
	}{
		{"the next one", []string{"Galvanic Iteration", "Lightning Bolt"}, 14},
		{"not the one after", []string{"Galvanic Iteration", "Lightning Bolt", "Lightning Bolt"}, 11},
		{"after a creature spell", []string{"Galvanic Iteration", "Hill Giant", "Lightning Bolt"}, 14},
		{"after an earlier instant", []string{"Lightning Bolt", "Galvanic Iteration", "Lightning Bolt"}, 11},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, boltsAndIteration(test.casts...))

			for _, name := range test.casts {
				var targets []model.Target
				if name == "Lightning Bolt" {
					targets = []model.Target{model.TargetPlayer(1)}
				}
				mustCast(t, g, name, targets...)
				mustResolveStack(t, g)
			}

			if got := mustPlayer(t, g, 1).Life; got != test.life {
				t.Errorf("Player(1).Life = %d, want %d", got, test.life)
			}
		})
	}
}

// TestGalvanicIterationCopiesNoSpellOfALaterTurn checks "this turn".
func TestGalvanicIterationCopiesNoSpellOfALaterTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, boltsAndIteration("Galvanic Iteration", "Lightning Bolt"))
	mustCastAndResolve(t, g, "Galvanic Iteration")
	mustPassTo(t, g, 5, model.StepPrecombatMain)

	mustCast(t, g, "Lightning Bolt", model.TargetPlayer(1))
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 1).Life; got != 17 {
		t.Errorf("Player(1).Life = %d, want 17", got)
	}
}

// TestGalvanicIterationMayChooseNewTargetsForTheCopy checks "You may choose new targets for the copy.".
func TestGalvanicIterationMayChooseNewTargetsForTheCopy(t *testing.T) {
	t.Parallel()

	s := boltsAndIteration("Galvanic Iteration", "Lightning Bolt")
	s.Battlefield = append(s.Battlefield, opponents("Hill Giant")...)
	g := mustGameChoosingAt(t, targeting{"Hill Giant"}, s)
	mustCastAndResolve(t, g, "Galvanic Iteration")

	mustCast(t, g, "Lightning Bolt", model.TargetPlayer(1))
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 1).Life; got != 17 {
		t.Errorf("Player(1).Life = %d, want 17", got)
	}
	if got := countNamed(g, 1, "Hill Giant"); got != 0 {
		t.Errorf("Hill Giant permanents = %d, want 0", got)
	}
}

// TestGalvanicIterationCastsFromTheGraveyardWithFlashback checks "Flashback {1}{U}{R}".
func TestGalvanicIterationCastsFromTheGraveyardWithFlashback(t *testing.T) {
	t.Parallel()

	s := boltsAndIteration("Lightning Bolt")
	s.Players[0].Graveyard = []string{"Galvanic Iteration"}
	g := mustGameAt(t, s)

	mustCastWithFlashback(t, g, "Galvanic Iteration", engine.CastChoices{})
	mustResolveStack(t, g)
	mustCast(t, g, "Lightning Bolt", model.TargetPlayer(1))
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 1).Life; got != 14 {
		t.Errorf("Player(1).Life = %d, want 14", got)
	}
	if got := names(g, g.Exile()); len(got) != 1 || got[0] != "Galvanic Iteration" {
		t.Errorf("Exile() = %q, want only Galvanic Iteration", got)
	}
}

// TestGalvanicIterationCopiesASorcery checks "instant or sorcery": the copy of Preordain draws a card besides the spell's.
func TestGalvanicIterationCopiesASorcery(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, boltsAndIteration("Galvanic Iteration", "Preordain"))

	mustCastAndResolve(t, g, "Galvanic Iteration")
	mustCastAndResolve(t, g, "Preordain")

	if got := len(g.Hand(0)); got != 2 {
		t.Errorf("len(Hand(0)) = %d, want 2", got)
	}
}
