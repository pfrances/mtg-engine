package cards_test

import "testing"

// TestSilverMyrAddsBlue checks "{T}: Add {U}.": it pays Opt alone.
func TestSilverMyrAddsBlue(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Opt"}, permanentsNamed("Silver Myr")...))

	if got := mustCastAndCount(t, g); got != 1 {
		t.Errorf("hand after Opt = %d cards, want the one drawn", got)
	}
}
