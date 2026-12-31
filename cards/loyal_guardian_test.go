package cards_test

import (
	"testing"

	"mtg-engine/model"
)

// TestLoyalGuardianCountersYourCreaturesAsCombatBegins checks "Lieutenant — At the beginning of combat on your turn, if you control your commander, put a
// +1/+1 counter on each creature you control.": nothing without your commander or on an opponent's turn, and
// nothing on an opponent's creature.
func TestLoyalGuardianCountersYourCreaturesAsCombatBegins(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		permanents []string
		active     model.PlayerID
		want       int
	}{
		"with your commander":    {permanents: []string{"Loyal Guardian", "Grizzly Bears", "Tobias Andrion"}, want: 1},
		"without your commander": {permanents: []string{"Loyal Guardian", "Grizzly Bears"}},
		"on an opponent's turn":  {permanents: []string{"Loyal Guardian", "Grizzly Bears", "Tobias Andrion"}, active: 1},
	} {
		s := marshalStart("Tobias Andrion", "Lyra Dawnbringer", with(theirs("Hill Giant"), c.permanents...)...)
		s.Active = c.active
		g := mustGameOfFormatAt(t, model.FormatCommander, nil, s)

		mustPassTo(t, g, 3, model.StepBeginningOfCombat)
		mustResolveStack(t, g)

		for _, creature := range []string{"Loyal Guardian", "Grizzly Bears"} {
			if got := mustPermanentNamed(t, g, 0, creature).Counters.Of(model.CounterKindPlusOnePlusOne); got != c.want {
				t.Errorf("%s: %s has %d counters, want %d", name, creature, got, c.want)
			}
		}
		if got := mustPermanentNamed(t, g, 1, "Hill Giant").Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
			t.Errorf("%s: the opponent's Hill Giant has %d counters, want 0", name, got)
		}
	}
}

// TestLoyalGuardianDoesNothingIfYourCommanderLeaves checks that "if you control your commander" is checked again as the ability resolves (603.4).
func TestLoyalGuardianDoesNothingIfYourCommanderLeaves(t *testing.T) {
	t.Parallel()

	s := marshalStart("Tobias Andrion", "Lyra Dawnbringer", permanentsNamed("Loyal Guardian", "Tobias Andrion", "Plains")...)
	s.Players[0].Hand = []string{"Swords to Plowshares"}
	g := mustGameOfFormatAt(t, model.FormatCommander, nil, s)
	mustPassTo(t, g, 3, model.StepBeginningOfCombat)

	mustCast(t, g, "Swords to Plowshares", model.TargetObject(mustPermanentNamed(t, g, 0, "Tobias Andrion").ID))
	mustResolveStack(t, g)

	if got := mustPermanentNamed(t, g, 0, "Loyal Guardian").Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("Loyal Guardian has %d counters, want 0", got)
	}
}
