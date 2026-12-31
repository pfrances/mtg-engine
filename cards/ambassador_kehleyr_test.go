package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestAmbassadorKEhleyrGetsACounterForEachNonlandCardRevealed checks "At the beginning of combat on your turn, each player reveals the top card of their library,
// then draws a card. For each nonland card revealed this way, put a +1/+1 counter on Ambassador K'Ehleyr.": the counters are for the cards revealed, not those below.
func TestAmbassadorKEhleyrGetsACounterForEachNonlandCardRevealed(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		libraries [2][]string
		want      int
	}{
		{name: "no_nonland", libraries: [2][]string{{"Opt", "Forest"}, {"Opt", "Island"}}},
		{name: "one_nonland", libraries: [2][]string{{"Opt", "Forest"}, {"Island", "Opt"}}, want: 1},
		{name: "two_nonlands", libraries: [2][]string{{"Forest", "Opt"}, {"Island", "Grizzly Bears"}}, want: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{
					{Life: 20, Library: engine.NewLibrary(tc.libraries[0]...)},
					{Life: 20, Library: engine.NewLibrary(tc.libraries[1]...)},
				},
				Battlefield: []engine.Permanent{{Card: "Ambassador K'Ehleyr"}},
			})

			mustPassTo(t, g, 3, model.StepBeginningOfCombat)
			mustResolveStack(t, g)

			if got := mustObject(t, g, g.Permanents(0)[0]).Counters.Of(model.CounterKindPlusOnePlusOne); got != tc.want {
				t.Errorf("+1/+1 counters on Ambassador K'Ehleyr = %d, want %d", got, tc.want)
			}
			for p, library := range tc.libraries {
				if got := names(g, g.Hand(model.PlayerID(p))); !slices.Equal(got, library[1:]) {
					t.Errorf("Hand(%d) = %q, want %q", p, got, library[1:])
				}
			}
		})
	}
}
