package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestDesparkExilesAPermanentWithManaValueFourOrGreater checks "Exile target permanent with mana value 4 or greater.": anyone's, of any type, and none of 3 or less.
func TestDesparkExilesAPermanentWithManaValueFourOrGreater(t *testing.T) {
	t.Parallel()

	battlefield := append(permanentsNamed("Plains", "Swamp", "Serra Angel"), opponents("Hill Giant", "Glorious Anthem", "Sol Ring", "Panharmonicon")...)
	g := mustGameAt(t, mainPhase([]string{"Despark"}, battlefield...))

	got := targetNames(g, g.Hand(0)[0])
	slices.Sort(got)
	if want := []string{"Hill Giant", "Panharmonicon", "Serra Angel"}; !slices.Equal(got, want) {
		t.Errorf("Despark can target %q, want %q", got, want)
	}

	mustCast(t, g, "Despark", model.TargetObject(mustPermanentNamed(t, g, 1, "Hill Giant").ID))
	mustResolveStack(t, g)

	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Hill Giant"}) {
		t.Errorf("Exile() = %q, want Hill Giant", got)
	}
}
