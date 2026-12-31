package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestShuriDrawsWithThreeArtifactsAndRaisesYourCreaturesWithSix checks "Whenever Shuri attacks, draw a card if you control three or more artifacts.
// Then if you control six or more artifacts, creatures you control get +2/+2 until end of turn.".
func TestShuriDrawsWithThreeArtifactsAndRaisesYourCreaturesWithSix(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		artifacts, hand int
		pt              [2]int
	}{
		{artifacts: 2, pt: [2]int{2, 2}},
		{artifacts: 3, hand: 1, pt: [2]int{2, 2}},
		{artifacts: 5, hand: 1, pt: [2]int{2, 2}},
		{artifacts: 6, hand: 1, pt: [2]int{4, 4}},
	} {
		names := slices.Repeat([]string{"Sol Ring"}, tc.artifacts)
		g := mustGameAt(t, mainPhase(nil, with(theirs("Sol Ring", "Hill Giant"), append([]string{"Shuri, the Black Panther", "Grizzly Bears"}, names...)...)...))

		mustAttackWith(t, g, []string{"Shuri, the Black Panther"}, []model.PlayerID{1})
		mustResolveStack(t, g)

		if got := handSize(g); got != tc.hand {
			t.Errorf("%d artifacts: hand = %d, want %d", tc.artifacts, got, tc.hand)
		}
		if got := powerToughness(t, g, "Grizzly Bears"); got != tc.pt {
			t.Errorf("%d artifacts: Grizzly Bears is %v, want %v", tc.artifacts, got, tc.pt)
		}
		if got := mustPermanentNamed(t, g, 1, "Hill Giant").Power; got != 3 {
			t.Errorf("%d artifacts: the opponent's Hill Giant has power %d, want 3", tc.artifacts, got)
		}
		mustPassTo(t, g, 4, model.StepPrecombatMain)
		if got := powerToughness(t, g, "Grizzly Bears"); got != [2]int{2, 2} {
			t.Errorf("%d artifacts: Grizzly Bears is %v after the turn, want [2 2]", tc.artifacts, got)
		}
	}
}
