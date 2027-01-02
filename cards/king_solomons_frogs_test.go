package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestKingSolomonsFrogsExilesWhenItsControllerCastIt checks "When King Solomon's Frogs enters, if you cast it, for each opponent, exile up to one target permanent that
// player controls with mana value 3 or greater. For each permanent exiled this way, its controller draws a card." (603.4, 400.7d): one put onto the battlefield
// without being cast does nothing, and so does the token a copy of the spell becomes, which wasn't cast either (707.10, 707.10f).
func TestKingSolomonsFrogsExilesWhenItsControllerCastIt(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		hand      string
		permanent string
		gone      int
		drawn     int
	}{
		{name: "cast", hand: "King Solomon's Frogs", permanent: "Plains", gone: 1, drawn: 1},
		{name: "cast and copied", hand: "King Solomon's Frogs", permanent: "Cosmic Crucible", gone: 1, drawn: 1},
		{name: "returned from graveyard", hand: "Open the Vaults", permanent: "Plains"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase([]string{tc.hand}, append(lands("Plains", 6), permanentsNamed(tc.permanent)...)...)
			s.Players[0].Graveyard = []string{"King Solomon's Frogs"}
			s.Players[1].Library = engine.NewLibrary("Island", "Island")
			s.Battlefield = append(s.Battlefield, opponents("Grizzly Bears", "Serra Angel", "Hill Giant")...)
			g := mustGameChoosingAt(t, allTargets{}, s)

			mustCastAndResolve(t, g, tc.hand)

			if got := countNamed(g, 0, "King Solomon's Frogs"); got != 1 {
				t.Fatalf("King Solomon's Frogs on the battlefield = %d, want 1", got)
			}
			if gone := 3 - len(g.Permanents(1)); gone != tc.gone {
				t.Errorf("the opponent's permanents exiled = %d, want %d", gone, tc.gone)
			}
			if got := len(g.Hand(1)); got != tc.drawn {
				t.Errorf("cards in the opponent's hand = %d, want %d", got, tc.drawn)
			}
		})
	}
}

// TestKingSolomonsFrogsExilesAPermanentOfEachOpponent checks "for each opponent, exile up to one target permanent that player controls with mana value 3 or greater.
// For each permanent exiled this way, its controller draws a card.": one of each opponent's, none of its controller's own, and none of mana value 2.
func TestKingSolomonsFrogsExilesAPermanentOfEachOpponent(t *testing.T) {
	t.Parallel()

	s := threePlayers(append(lands("Plains", 8), permanentsNamed("Hill Giant")...)...)
	for _, p := range []model.PlayerID{1, 2} {
		for _, card := range []string{"Grizzly Bears", "Serra Angel"} {
			s.Battlefield = append(s.Battlefield, engine.Permanent{Card: card, Owner: p, EnteredUnder: p})
		}
	}
	s.Players[0].Hand = []string{"King Solomon's Frogs"}
	g := mustGameChoosingAt(t, allTargets{}, s)

	mustCastAndResolve(t, g, "King Solomon's Frogs")

	for _, p := range []model.PlayerID{1, 2} {
		if got, want := names(g, g.Permanents(p)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
			t.Errorf("Permanents(%d) = %q, want %q", p, got, want)
		}
	}
	if got, want := [3]int{len(g.Hand(0)), len(g.Hand(1)), len(g.Hand(2))}, [3]int{0, 1, 1}; got != want {
		t.Errorf("cards in the players' hands = %v, want %v", got, want)
	}
	if got := countNamed(g, 0, "Hill Giant"); got != 1 {
		t.Errorf("its controller's Hill Giant on the battlefield = %d, want 1", got)
	}
}

// TestKingSolomonsFrogsMakesItsControllerTheMonarch checks "{3}, {T}, Exile King Solomon's Frogs: You become the monarch.".
func TestKingSolomonsFrogsMakesItsControllerTheMonarch(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(lands("Plains", 3), permanentsNamed("King Solomon's Frogs")...)...))

	mustActivateAndResolve(t, g, "King Solomon's Frogs", 1)

	if p, ok := g.Monarch(); !ok || p != model.PlayerID(0) {
		t.Errorf("Monarch() = %d, %t, want 0, true", p, ok)
	}
	if got := countNamed(g, 0, "King Solomon's Frogs"); got != 0 {
		t.Errorf("King Solomon's Frogs on the battlefield = %d, want none: its cost exiled it", got)
	}
}
