package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestArastaMakesASpiderAsAnOpponentCastsAnInstantOrSorcery checks "Whenever an opponent casts an instant or sorcery spell": your own makes none.
func TestArastaMakesASpiderAsAnOpponentCastsAnInstantOrSorcery(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		arasta []engine.Permanent
		player int
		want   int
	}{
		"an opponent's": {opponents("Arasta of the Endless Web"), 1, 1},
		"yours":         {permanentsNamed("Arasta of the Endless Web"), 0, 0},
	} {
		g := mustGameAt(t, mainPhase([]string{"Opt"}, append(c.arasta, engine.Permanent{Card: "Island"})...))

		mustCastFromHandAndResolve(t, g)

		if got := len(g.Permanents(model.PlayerID(c.player))) - len(c.arasta) - (1 - c.player); got != c.want {
			t.Errorf("%s: Spiders = %d, want %d", name, got, c.want)
		}
	}
}
