package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestMeteorGolemDestroysANonlandPermanentOfAnOpponent checks "When this creature enters, destroy target nonland permanent an opponent controls.".
func TestMeteorGolemDestroysANonlandPermanentOfAnOpponent(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		theirs    []string
		destroyed int
	}{
		{theirs: []string{"Island", "Hill Giant"}, destroyed: 1},
		{theirs: []string{"Island"}, destroyed: 0},
	} {
		permanents := append(permanentsNamed("Sol Ring", "Forest", "Forest", "Forest", "Forest", "Forest"), opponents(test.theirs...)...)
		g := mustGameChoosingAt(t, targeting{"Sol Ring", "Island", "Hill Giant"}, mainPhase([]string{"Meteor Golem"}, permanents...))

		if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
			t.Fatalf("CastSpell(0, Meteor Golem) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)

		if got := len(g.Graveyard(1)); got != test.destroyed {
			t.Errorf("against %q: %d cards destroyed, want %d", test.theirs, got, test.destroyed)
		}
		if got := countNamed(g, 0, "Sol Ring"); got != 1 {
			t.Errorf("against %q: its controller's Sol Ring destroyed", test.theirs)
		}
		if got := countNamed(g, 1, "Island"); got != 1 {
			t.Errorf("against %q: the opponent's land destroyed", test.theirs)
		}
	}
}
