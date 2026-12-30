package cards_test

import "testing"

// TestOrnithopterOfParadiseAddsAnyColor checks "{T}: Add one mana of any color.": it pays Opt's {U} and Llanowar Elves' {G}.
func TestOrnithopterOfParadiseAddsAnyColor(t *testing.T) {
	t.Parallel()

	for _, card := range []string{"Opt", "Llanowar Elves"} {
		g := mustGameAt(t, mainPhase([]string{card}, permanentsNamed("Ornithopter of Paradise")...))

		mustCastAndResolve(t, g, card)

		if !mustPermanentNamed(t, g, 0, "Ornithopter of Paradise").Tapped {
			t.Errorf("%s was cast without tapping Ornithopter of Paradise", card)
		}
	}
}
