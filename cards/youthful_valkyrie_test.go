package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func wantValkyrieCounters(t *testing.T, g *engine.Game, want int) {
	t.Helper()

	if got := mustPermanentNamed(t, g, 0, "Youthful Valkyrie").Counters.Of(model.CounterKindPlusOnePlusOne); got != want {
		t.Errorf("Youthful Valkyrie has %d +1/+1 counters, want %d", got, want)
	}
}

// TestYouthfulValkyrieGrowsWithAnotherAngelOfYours checks "Whenever another Angel you control enters, put a +1/+1 counter on this creature.".
func TestYouthfulValkyrieGrowsWithAnotherAngelOfYours(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Segovian Angel"}, permanentsNamed("Youthful Valkyrie", "Plains")...))

	mustCastAndResolve(t, g, "Segovian Angel")

	wantValkyrieCounters(t, g, 1)
}

// TestYouthfulValkyrieDoesNotGrowAsItEnters checks "another".
func TestYouthfulValkyrieDoesNotGrowAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Youthful Valkyrie"}, permanentsNamed("Plains", "Plains")...))

	mustCastAndResolve(t, g, "Youthful Valkyrie")

	wantValkyrieCounters(t, g, 0)
}

// TestYouthfulValkyrieDoesNotGrowWithAnOpponentsAngelNorAnotherCreature checks "you control" and "Angel".
func TestYouthfulValkyrieDoesNotGrowWithAnOpponentsAngelNorAnotherCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Segovian Angel", []string{"Plains"}, "Youthful Valkyrie"))
	mustOpponentCastAndResolve(t, g)
	wantValkyrieCounters(t, g, 0)

	g = mustGameAt(t, mainPhase([]string{"Grizzly Bears"}, permanentsNamed("Youthful Valkyrie", "Forest", "Forest")...))
	mustCastAndResolve(t, g, "Grizzly Bears")
	wantValkyrieCounters(t, g, 0)
}
