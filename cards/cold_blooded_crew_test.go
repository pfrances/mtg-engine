package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestColdBloodedCrewPutsTwoCountersAsItEnters checks "When this creature enters, put two +1/+1 counters on target creature.": the Crew is the only one.
func TestColdBloodedCrewPutsTwoCountersAsItEnters(t *testing.T) {
	t.Parallel()

	s := searchStart("Cold-Blooded Crew")
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Forest"}, engine.Permanent{Card: "Forest"}, engine.Permanent{Card: "Forest"})
	g := mustGameAt(t, s)

	mustCastFromHandAndResolve(t, g)

	if got := mustPermanentNamed(t, g, 0, "Cold-Blooded Crew").Counters.Of(model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("Cold-Blooded Crew has %d +1/+1 counters, want 2", got)
	}
}

// TestColdBloodedCrewIsBlockedOnlyByPower3OrMore checks "This creature can't be blocked by creatures with power 2 or less.".
func TestColdBloodedCrewIsBlockedOnlyByPower3OrMore(t *testing.T) {
	t.Parallel()

	g, attacking, defending := mustAttackedGame(t, []string{"Cold-Blooded Crew"}, []string{"Grizzly Bears", "Hill Giant"})

	if err := g.DeclareBlockers(1, []engine.Block{{Blocker: defending[0], Attacker: attacking[0]}}); !errors.Is(err, engine.ErrCantBlock) {
		t.Errorf("DeclareBlockers(1, Grizzly Bears) returned error %v, want %v", err, engine.ErrCantBlock)
	}
	mustDeclareBlockers(t, g, engine.Block{Blocker: defending[1], Attacker: attacking[0]})
}

// TestColdBloodedCrewBasicLandcycles checks "Basic landcycling {2}".
func TestColdBloodedCrewBasicLandcycles(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, searchStart("Cold-Blooded Crew", "Command Tower", "Island"))
	crew := g.Hand(0)[0]

	if err := g.ActivateAbility(0, crew, 2, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Cold-Blooded Crew) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Hand(0)), []string{"Island"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}
