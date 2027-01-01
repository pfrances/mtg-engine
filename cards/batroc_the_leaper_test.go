package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestBatrocTheLeaperDealsHisPowerToUpToOneTargetForEachTimeHeWasKicked checks "Multikicker {2}", "enters with a +1/+1 counter on him for each time he was
// kicked" and "deals damage equal to his power to each of up to X targets".
func TestBatrocTheLeaperDealsHisPowerToUpToOneTargetForEachTimeHeWasKicked(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		times   int
		chooser engine.Chooser
		power   int
		left    []string // of the opponent's permanents
	}{
		{"not kicked", 0, targeting{"Hill Giant", "Grizzly Bears"}, 2, []string{"Hill Giant", "Grizzly Bears"}},
		{"kicked once", 1, targeting{"Hill Giant", "Grizzly Bears"}, 3, []string{"Grizzly Bears"}},
		{"kicked twice", 2, targeting{"Hill Giant", "Grizzly Bears"}, 4, nil},
		{"fewer targets than times kicked", 2, targeting{"Hill Giant"}, 4, []string{"Grizzly Bears"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase([]string{"Batroc the Leaper"}, append(lands("Mountain", 6), opponents("Hill Giant", "Grizzly Bears")...)...)
			g := mustGameChoosingAt(t, test.chooser, s)

			if err := g.CastSpell(0, mustInHand(t, g, "Batroc the Leaper"), engine.CastChoices{Times: []int{test.times}}); err != nil {
				t.Fatalf("CastSpell(0, Batroc the Leaper) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := mustPermanentNamed(t, g, 0, "Batroc the Leaper").Power; got != test.power {
				t.Errorf("Batroc the Leaper power = %d, want %d", got, test.power)
			}
			if got := names(g, g.Permanents(1)); !slices.Equal(got, test.left) {
				t.Errorf("Permanents(1) = %q, want %q", got, test.left)
			}
		})
	}
}

// TestBatrocTheLeaperDamagesAPlayer checks that the targets are any targets.
func TestBatrocTheLeaperDamagesAPlayer(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, atOpponent{}, mainPhase([]string{"Batroc the Leaper"}, lands("Mountain", 4)...))

	if err := g.CastSpell(0, mustInHand(t, g, "Batroc the Leaper"), engine.CastChoices{Times: []int{1}}); err != nil {
		t.Fatalf("CastSpell(0, Batroc the Leaper) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 1).Life; got != 17 {
		t.Errorf("Player(1).Life = %d, want 17", got)
	}
}
