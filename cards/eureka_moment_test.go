package cards_test

import (
	"testing"
)

// TestEurekaMomentAndLessonsFromLifeDrawThenPutALand checks "Draw two cards. You may put a land card from your hand onto the battlefield." of Eureka Moment
// and "Draw three cards. You may put a land card from your hand onto the battlefield tapped." of Lessons from Life.
func TestEurekaMomentAndLessonsFromLifeDrawThenPutALand(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		spell  string
		drawn  int
		tapped bool
	}{
		{spell: "Eureka Moment", drawn: 2},
		{spell: "Lessons from Life", drawn: 3, tapped: true},
	} {
		t.Run(tc.spell, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase([]string{tc.spell}, permanentsNamed("Forest", "Island", "Swamp", "Swamp")...))

			mustCastFromHandAndResolve(t, g)

			if got := len(g.Hand(0)); got != tc.drawn-1 {
				t.Errorf("len(Hand(0)) = %d, want %d: the cards drawn but the land put", got, tc.drawn-1)
			}
			permanents := g.Permanents(0)
			if len(permanents) != 5 {
				t.Fatalf("Permanents(0) = %q, want a fifth land", names(g, permanents))
			}
			if got := mustObject(t, g, permanents[4]).Tapped; got != tc.tapped {
				t.Errorf("the land put is tapped = %t, want %t", got, tc.tapped)
			}
		})
	}
}
