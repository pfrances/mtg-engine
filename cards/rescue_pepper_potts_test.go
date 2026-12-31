package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

const rescue = "Rescue, Pepper Potts"

// TestRescueReturnsAnotherArtifactOrCreatureOfYours checks "Flash", "Flying" and "When Rescue enters, return up to one other target artifact or creature you control
// to its owner's hand. If it was an artifact, put a +1/+1 counter on Rescue.".
func TestRescueReturnsAnotherArtifactOrCreatureOfYours(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		target   string
		counters int
	}{{"Mind Stone", 1}, {"Grizzly Bears", 0}} {
		s := mainPhase([]string{rescue}, permanentsNamed("Island", "Island", "Mind Stone", "Grizzly Bears")...)
		g := mustGameChoosingAt(t, targeting{rescue, "Island", c.target}, s)

		mustCastFromHandAndResolve(t, g)

		if got := names(g, g.Hand(0)); !slices.Equal(got, []string{c.target}) {
			t.Errorf("Hand(0) = %q, want %s", got, c.target)
		}
		got := mustPermanentNamed(t, g, 0, rescue)
		if n := got.Counters.Of(model.CounterKindPlusOnePlusOne); n != c.counters {
			t.Errorf("returning %s: +1/+1 counters = %d, want %d", c.target, n, c.counters)
		}
		if !got.Keywords.Has(model.KeywordFlash) || !got.Keywords.Has(model.KeywordFlying) {
			t.Errorf("keywords = %v, want flash and flying", got.Keywords)
		}
	}
}

// TestRescueReturnsNoneOfAnOpponents checks "you control".
func TestRescueReturnsNoneOfAnOpponents(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, targeting{"Grizzly Bears"}, mainPhase([]string{rescue}, with(theirs("Grizzly Bears"), "Island", "Island")...))

	mustCastFromHandAndResolve(t, g)

	if got := countNamed(g, 1, "Grizzly Bears"); got != 1 {
		t.Error("the opponent's creature was returned")
	}
}

// TestRescueMayReturnNothing checks "up to one".
func TestRescueMayReturnNothing(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{rescue}, permanentsNamed("Island", "Island", "Mind Stone")...)
	g := mustGameChoosingAt(t, targeting{}, s)

	mustCastFromHandAndResolve(t, g)

	if countNamed(g, 0, "Mind Stone") != 1 || handSize(g) != 0 {
		t.Errorf("Hand(0) = %q, want nothing returned", names(g, g.Hand(0)))
	}
}
