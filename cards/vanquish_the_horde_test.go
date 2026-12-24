package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestVanquishTheHordeCostsLessForEachCreatureAndDestroysThemAll checks "This spell costs {1} less to cast for each creature on the battlefield." and
// "Destroy all creatures.": with three creatures on each side it costs {W}{W}.
func TestVanquishTheHordeCostsLessForEachCreatureAndDestroysThemAll(t *testing.T) {
	t.Parallel()

	s := spellStart("Vanquish the Horde", []string{"Plains", "Plains"},
		engine.Permanent{Card: "Grizzly Bears"}, engine.Permanent{Card: "Grizzly Bears"}, engine.Permanent{Card: "Grizzly Bears"})
	s.Battlefield = append(s.Battlefield, opponents("Hill Giant", "Hill Giant", "Hill Giant")...)
	g := mustGameAt(t, s)

	mustCastFromHandAndResolve(t, g)

	if got := len(g.Permanents(0)); got != 2 {
		t.Errorf("Permanents(0) = %q, want the two Plains", names(g, g.Permanents(0)))
	}
	if got := g.Permanents(1); len(got) != 0 {
		t.Errorf("Permanents(1) = %q, want none", names(g, got))
	}
}

// TestVanquishTheHordeCostsItsManaCostForEachCreatureItLacks checks that with five creatures it costs {1}{W}{W}, which two Plains can't pay.
func TestVanquishTheHordeCostsItsManaCostForEachCreatureItLacks(t *testing.T) {
	t.Parallel()

	s := spellStart("Vanquish the Horde", []string{"Plains", "Plains"})
	s.Battlefield = append(s.Battlefield, opponents("Hill Giant", "Hill Giant", "Hill Giant", "Hill Giant", "Hill Giant")...)
	g := mustGameAt(t, s)

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err == nil {
		t.Error("CastSpell(0, Vanquish the Horde) succeeded, want it too expensive")
	}
}
