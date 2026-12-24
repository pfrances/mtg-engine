package cards_test

import (
	"slices"
	"testing"
)

// TestChaDIchInvestigatorCreatesAKlingonWarriorAsItEnters checks "When this creature enters, create a 2/1 red Klingon Warrior creature token with haste.".
func TestChaDIchInvestigatorCreatesAKlingonWarriorAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Cha'DIch Investigator", []string{"Swamp", "Swamp", "Swamp", "Swamp", "Swamp"}))

	mustCastFromHandAndResolve(t, g)

	want := []string{"Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Cha'DIch Investigator", "Klingon Warrior Token"}
	if got := names(g, g.Permanents(0)); !slices.Equal(got, want) {
		t.Errorf("Permanents(0) = %q, want %q", got, want)
	}
}
