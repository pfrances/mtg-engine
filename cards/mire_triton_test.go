package cards_test

import (
	"slices"
	"testing"
)

// TestMireTritonMillsTwoAndGainsTwoLifeAsItEnters checks "When this creature enters, mill two cards and you gain 2 life.".
func TestMireTritonMillsTwoAndGainsTwoLifeAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Mire Triton"}, swamps(2)...))

	mustCastAndResolve(t, g, "Mire Triton")

	if got := names(g, g.Graveyard(0)); !slices.Equal(slices.Sorted(slices.Values(got)), []string{"Forest", "Island"}) {
		t.Errorf("Graveyard(0) = %q, want the two cards on top of the library", got)
	}
	if got := names(g, g.Graveyard(1)); len(got) != 0 {
		t.Errorf("Graveyard(1) = %q, want the opponent to mill nothing", got)
	}
	if got, want := lifeOfEach(g), []int{22, 20}; !slices.Equal(got, want) {
		t.Errorf("life = %v, want %v", got, want)
	}
}
