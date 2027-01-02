package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestWallOfOmensDrawsACardAsItEntersAndCantAttack(t *testing.T) {
	t.Parallel()

	s := searchStart("Wall of Omens", "Island", "Forest")
	s.Battlefield = []engine.Permanent{{Card: "Plains"}, {Card: "Plains"}}
	g := mustGameAt(t, s)
	mustCastFromHandAndResolve(t, g)

	if got, want := names(g, g.Hand(0)), []string{"Forest"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) after Wall of Omens entered = %q, want %q", got, want)
	}
	wall := g.Permanents(0)[len(g.Permanents(0))-1]
	for g.Turn() < 5 || g.Step() != model.StepPrecombatMain {
		passRound(t, g)
	}
	passRound(t, g) // precombat main
	passRound(t, g) // beginning of combat
	if q, _ := g.Question(); q.Kind != engine.QuestionKindPriority || g.CanAttack(wall) {
		t.Errorf("Question() = %+v and CanAttack(Wall of Omens) = %t, want a question of priority and false", q, g.CanAttack(wall))
	}
}
