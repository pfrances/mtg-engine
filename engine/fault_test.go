package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// faultingPlayers answers illegally the choices of player 0, and leaves player 1's for later.
type faultingPlayers struct{}

func (faultingPlayers) Choose(_ engine.PlayerView, c choices.Choice) (chosen []int, now bool) {
	return []int{-1}, c.Player == 0
}

// TestFaultOutlivesAnAnswerAndAClone checks that a game keeps its first fault ([engine.Game.Fault], #607) as it does its acts again for an answer, though the illegal one isn't asked for again,
// and that a clone has it: each player, with nine Forests, is asked at cleanup to discard down to seven (514.1), player 0 answering illegally and player 1 later.
func TestFaultOutlivesAnAnswerAndAClone(t *testing.T) {
	t.Parallel()

	forests := []string{"Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest"}
	cfg := engine.Config{Format: model.FormatNoCommander, Catalog: mustCatalog(t), Chooser: faultingPlayers{}}
	cfg.Checks = testChecks(t, cfg)
	g, err := engine.NewGameAt(cfg, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: forests, Library: forests}, {Life: 20, Hand: forests, Library: forests}},
	})
	if err != nil {
		t.Fatalf("NewGameAt() returned unexpected error: %v", err)
	}
	passUntilAChoice := func() {
		for q, ok := g.Question(); ok && q.Kind == engine.QuestionKindPriority && g.Turn() < 6; q, ok = g.Question() {
			g.PassPriority()
		}
	}
	passUntilAChoice() // player 1's, on turn 4
	fault := g.Fault()
	if !errors.Is(fault, engine.ErrIllegalChoice) {
		t.Fatalf("Fault() = %v, want %v", fault, engine.ErrIllegalChoice)
	}
	if got := g.Clone().Fault(); !errors.Is(got, fault) {
		t.Errorf("Fault() of a clone = %v, want %v", got, fault)
	}

	if err := g.Answer([]int{0, 1, 2}); err != nil {
		t.Fatalf("Answer(three Forests) returned unexpected error: %v", err)
	}
	if got := g.Fault(); !errors.Is(got, fault) {
		t.Errorf("Fault() once the choice is answered = %v, want %v", got, fault)
	}
	passUntilAChoice() // player 0 answers illegally again on turn 5
	if got := g.Fault(); !errors.Is(got, fault) || g.Turn() != 6 {
		t.Errorf("Fault() on turn %d, after a second illegal answer, = %v, want the first, %v, on turn 6", g.Turn(), got, fault)
	}
}
