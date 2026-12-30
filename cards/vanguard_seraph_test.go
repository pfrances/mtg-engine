package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// surveilCounter counts the cards it is asked to surveil, and makes every choice as [engine.DefaultChooser] does.
type surveilCounter struct {
	engine.DefaultChooser

	asked *int
}

func (s surveilCounter) Choose(v engine.PlayerView, c choices.Choice) (chosen []int, now bool) {
	if c.Purpose.Action == model.ActionSurveil {
		*s.asked++
	}
	return s.DefaultChooser.Choose(v, c)
}

// TestVanguardSeraphSurveilsForTheFirstLifeGainOfEachTurn checks "Whenever you gain life for the first time each turn, surveil 1.": not for the second gain, and again
// the next turn.
func TestVanguardSeraphSurveilsForTheFirstLifeGainOfEachTurn(t *testing.T) {
	t.Parallel()

	asked := 0
	g := mustGameChoosingAt(t, surveilCounter{asked: &asked}, mainPhase([]string{"Grizzly Bears", "Grizzly Bears", "Grizzly Bears"}, with(forests(6), "Vanguard Seraph", "Dazzling Angel")...))

	mustCastAndResolve(t, g, "Grizzly Bears")
	mustCastAndResolve(t, g, "Grizzly Bears")

	if got := asked; got != 1 {
		t.Fatalf("surveils after two gains = %d, want 1", got)
	}
	mustPassTo(t, g, 5, model.StepPrecombatMain)
	mustCastAndResolve(t, g, "Grizzly Bears")

	if got := asked; got != 2 {
		t.Errorf("surveils after a gain the next turn = %d, want 2", got)
	}
}

// TestVanguardSeraphCountsAGainFromBeforeItEntered checks "for the first time each turn": the turn's first gain was before it was there.
func TestVanguardSeraphCountsAGainFromBeforeItEntered(t *testing.T) {
	t.Parallel()

	asked := 0
	g := mustGameChoosingAt(t, surveilCounter{asked: &asked}, mainPhase([]string{"Grizzly Bears", "Vanguard Seraph", "Grizzly Bears"},
		with(forests(6), "Dazzling Angel", "Plains", "Plains")...))
	mustCastAndResolve(t, g, "Grizzly Bears")
	mustCastAndResolve(t, g, "Vanguard Seraph")

	mustCastAndResolve(t, g, "Grizzly Bears")

	if got := asked; got != 0 {
		t.Errorf("surveils = %d, want none: the second gain of the turn", got)
	}
}

// TestVanguardSeraphSurveilsOnceForTwoGainsAtOnce checks two lifelink sources dealing damage at the same time: separate life gain events (702.15e), of which
// one is the first.
func TestVanguardSeraphSurveilsOnceForTwoGainsAtOnce(t *testing.T) {
	t.Parallel()

	asked := 0
	g := mustGameChoosingAt(t, surveilCounter{asked: &asked}, mainPhase(nil, permanentsNamed("Vanguard Seraph", "Vampire Nighthawk", "Vampire Nighthawk")...))
	attackers := g.Permanents(0)[1:]

	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attackers[0], Defender: 1}, model.Attack{Attacker: attackers[1], Defender: 1})
	mustPassTo(t, g, 3, model.StepPostcombatMain)

	if got := mustPlayer(t, g, 0).Life; got != 24 {
		t.Fatalf("life = %d, want 24 from two lifelinks", got)
	}
	if asked != 1 {
		t.Errorf("surveils = %d, want 1", asked)
	}
}
