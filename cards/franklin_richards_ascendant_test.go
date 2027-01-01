package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const franklin = "Franklin Richards, Ascendant"

// TestFranklinRichardsDiscoversAtCombatAfterANoncreatureSpell checks "At the beginning of combat on your turn, if you've cast a noncreature spell this turn,
// discover 6.".
func TestFranklinRichardsDiscoversAtCombatAfterANoncreatureSpell(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		opt  bool
		want int // Steel Hellkites, of mana value 6, on the battlefield
	}{{true, 1}, {false, 0}} {
		s := mainPhase([]string{"Opt"}, permanentsNamed(franklin, "Island")...)
		// Opt's draw takes the Island; discover passes over Genesis Ultimatum, of mana value 7.
		s.Players[0].Library = engine.NewLibrary("Steel Hellkite", "Genesis Ultimatum", "Forest", "Island")
		g := mustGameChoosingAt(t, surveilingAway{}, s)
		if c.opt {
			mustCastFromHandAndResolve(t, g)
		}

		mustPassTo(t, g, 3, model.StepBeginningOfCombat)
		mustResolveStack(t, g)

		if got := countNamed(g, 0, "Steel Hellkite"); got != c.want {
			t.Errorf("Steel Hellkites with Opt cast %t = %d, want %d", c.opt, got, c.want)
		}
	}
}

// TestFranklinRichardsDiscoversNothingAtAnOpponentsCombat checks "combat on your turn".
func TestFranklinRichardsDiscoversNothingAtAnOpponentsCombat(t *testing.T) {
	t.Parallel()

	g := mustPassToOpponentsCombatAfterOpt(t, permanentsNamed(franklin)...)

	if got := names(g, g.Library(0)); !slices.Equal(got, []string{"Hill Giant"}) {
		t.Errorf("Library(0) = %q, want the Giant still there: no discover", got)
	}
}
