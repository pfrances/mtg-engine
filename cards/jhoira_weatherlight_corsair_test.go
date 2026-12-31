package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestJhoiraWeatherlightCorsairTakesTheFirstHistoricPermanentOfAnOpponent checks "target opponent reveals cards from the top of their library until they reveal a
// historic permanent card. You put that card onto the battlefield under your control and lose life equal to that permanent's mana value. That player puts the rest of
// the revealed cards on the bottom of their library in a random order.".
func TestJhoiraWeatherlightCorsairTakesTheFirstHistoricPermanentOfAnOpponent(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, jhoiraStart("Forest", "Sol Ring", "Island", "Grizzly Bears"))

	mustCastAndResolve(t, g, "Jhoira, Weatherlight Corsair")

	if got := countNamed(g, 0, "Sol Ring"); got != 1 {
		t.Errorf("player 0 controls %q, want the Sol Ring", names(g, g.Permanents(0)))
	}
	if got := mustPlayer(t, g, 0).Life; got != 19 {
		t.Errorf("Player(0).Life = %d, want 19", got)
	}
	library := names(g, g.Library(1))
	if len(library) != 3 || library[2] != "Forest" || !slices.Contains(library[:2], "Island") || !slices.Contains(library[:2], "Grizzly Bears") {
		t.Errorf("Library(1) = %q from the bottom, want the two cards revealed under the Forest", library)
	}
}

// TestJhoiraWeatherlightCorsairLosesNoLifeWithoutAHistoricCard checks a library with no historic card: nothing is put onto the battlefield.
func TestJhoiraWeatherlightCorsairLosesNoLifeWithoutAHistoricCard(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, jhoiraStart("Forest", "Grizzly Bears"))

	mustCastAndResolve(t, g, "Jhoira, Weatherlight Corsair")

	if got := mustPlayer(t, g, 0).Life; got != 20 || len(g.Permanents(0)) != 7 || len(g.Library(1)) != 2 {
		t.Errorf("Player(0).Life, permanents, len(Library(1)) = %d, %q, %d, want 20, the Swamps and Jhoira, 2", got, names(g, g.Permanents(0)), len(g.Library(1)))
	}
}

// TestJhoiraWeatherlightCorsairTakesAHistoricPermanentAsItAttacks checks "Whenever Jhoira enters or attacks".
func TestJhoiraWeatherlightCorsairTakesAHistoricPermanentAsItAttacks(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Jhoira, Weatherlight Corsair")...)
	s.Players[1].Library = engine.NewLibrary("Forest", "Sol Ring", "Grizzly Bears")
	g := mustGameAt(t, s)

	mustAttackWithFirstAndResolve(t, g)

	if got := countNamed(g, 0, "Sol Ring"); got != 1 || mustPlayer(t, g, 0).Life != 19 {
		t.Errorf("player 0 controls %q at %d life, want the Sol Ring at 19", names(g, g.Permanents(0)), mustPlayer(t, g, 0).Life)
	}
}

// jhoiraStart has player 0 hold Jhoira with the mana to cast it, against a library of player 1, from the bottom up.
func jhoiraStart(library ...string) engine.Start {
	s := mainPhase([]string{"Jhoira, Weatherlight Corsair"}, lands("Swamp", 6)...)
	s.Players[1].Library = engine.NewLibrary(library...)
	return s
}
