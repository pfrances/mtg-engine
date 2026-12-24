package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestRuinousUltimatumDestroysTheNonlandPermanentsOfOpponents checks "Destroy all nonland permanents your opponents control.".
func TestRuinousUltimatumDestroysTheNonlandPermanentsOfOpponents(t *testing.T) {
	t.Parallel()

	s := spellStart("Ruinous Ultimatum", []string{"Mountain", "Mountain", "Plains", "Plains", "Plains", "Swamp", "Swamp"}, engine.Permanent{Card: "Hill Giant"})
	s.Battlefield = append(s.Battlefield, opponents("Island", "Grizzly Bears", "Talisman of Progress")...)
	g := mustGameAt(t, s)

	mustCastFromHandAndResolve(t, g)

	if got, want := names(g, g.Permanents(1)), []string{"Island"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(1) = %q, want %q", got, want)
	}
	if got := mustPermanentNamed(t, g, 0, "Hill Giant"); got.Name != "Hill Giant" {
		t.Errorf("player 0's Hill Giant = %q, want it kept", got.Name)
	}
}
