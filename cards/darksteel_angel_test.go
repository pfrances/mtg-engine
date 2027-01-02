package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestDarksteelAngelKeepsMinusCountersOffYourCreatures checks "Creatures you control can't have -1/-1 counters put on them.": the counter is a cost, which can't be paid.
func TestDarksteelAngelKeepsMinusCountersOffYourCreatures(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Darksteel Angel", "Devoted Druid")...))

	err := g.ActivateAbility(0, mustPermanentNamed(t, g, 0, "Devoted Druid").ID, 1, engine.CastChoices{})

	if err == nil {
		t.Errorf("ActivateAbility(0, Devoted Druid) returned no error, want the -1/-1 counter refused")
	}
}

// TestDarksteelAngelLetsAnOpponentsCreaturesHaveMinusCounters checks "you control".
func TestDarksteelAngelLetsAnOpponentsCreaturesHaveMinusCounters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, engine.Permanent{Card: "Darksteel Angel"}, engine.Permanent{Card: "Devoted Druid", Owner: 1, EnteredUnder: 1}))
	druid := mustPermanentNamed(t, g, 1, "Devoted Druid").ID
	mustPass(t, g, 0)

	if err := g.ActivateAbility(1, druid, 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(1, Devoted Druid) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPermanent(t, g, druid).Counters.Of(model.CounterKindMinusOneMinusOne); got != 1 {
		t.Errorf("Devoted Druid has %d -1/-1 counters, want 1", got)
	}
}

// TestDarksteelAngelKeepsYouInTheGame checks "You can't lose the game".
func TestDarksteelAngelKeepsYouInTheGame(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Darksteel Angel")...)
	s.Players[0].Life = 0
	g := mustGameAt(t, s)

	if mustPlayer(t, g, 0).Lost {
		t.Errorf("Player(0).Lost = true, want false")
	}
}
