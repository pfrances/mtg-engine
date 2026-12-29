package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestInvokeTheDivineDestroysAndGainsFourLife checks "Destroy target artifact or enchantment. You gain 4 life.".
func TestInvokeTheDivineDestroysAndGainsFourLife(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Invoke the Divine"}, with(theirs("Glorious Anthem", "Hill Giant", "Marble Diamond"), "Plains", "Plains", "Plains")...))

	got := targetNames(g, mustInHand(t, g, "Invoke the Divine"))
	slices.Sort(got)
	if want := []string{"Glorious Anthem", "Marble Diamond"}; !slices.Equal(got, want) {
		t.Errorf("targets = %q, want %q", got, want)
	}

	mustCast(t, g, "Invoke the Divine", model.TargetObject(mustPermanentNamed(t, g, 1, "Glorious Anthem").ID))
	mustResolveStack(t, g)

	if got := countNamed(g, 1, "Glorious Anthem"); got != 0 {
		t.Errorf("Glorious Anthem survived")
	}
	if got := mustPlayer(t, g, 0).Life; got != 24 {
		t.Errorf("Player(0).Life = %d, want 24", got)
	}
}
