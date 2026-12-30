package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestBojukaBogExilesTargetPlayersGraveyard checks "When this land enters, exile target player's graveyard.".
func TestBojukaBogExilesTargetPlayersGraveyard(t *testing.T) {
	t.Parallel()

	s := threePlayers()
	s.Players[0].Hand = []string{"Bojuka Bog"}
	s.Players[2].Graveyard = []string{"Llanowar Elves"}
	s.Players[0].Graveyard = []string{"Hill Giant"}
	s.Players[1].Graveyard = []string{"Grizzly Bears", "Opt"}
	g := mustGameAt(t, s)

	if _, err := g.PlayLand(0, g.Hand(0)[0]); err != nil {
		t.Fatalf("PlayLand(0, Bojuka Bog) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := slices.Sorted(slices.Values(names(g, g.Exile()))); !slices.Equal(got, []string{"Grizzly Bears", "Opt"}) {
		t.Errorf("Exile() = %q, want the opponent's graveyard", got)
	}
	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Hill Giant"}) {
		t.Errorf("Graveyard(0) = %q, want yours kept", got)
	}
	if got := names(g, g.Graveyard(2)); !slices.Equal(got, []string{"Llanowar Elves"}) {
		t.Errorf("Graveyard(2) = %q, want the other opponent's kept", got)
	}
}

// TestBojukaBogAddsBlack checks "{T}: Add {B}.".
func TestBojukaBogAddsBlack(t *testing.T) {
	t.Parallel()

	mustPayTwoBlackWith(t, "Bojuka Bog")
}

// TestBojukaBogCanTargetEitherPlayer checks "target player", not "target opponent".
func TestBojukaBogCanTargetEitherPlayer(t *testing.T) {
	t.Parallel()

	var offered []model.PlayerID
	s := mainPhase([]string{"Bojuka Bog"})
	g := mustGameChoosingAt(t, offeredPlayers{players: &offered}, s)

	if _, err := g.PlayLand(0, g.Hand(0)[0]); err != nil {
		t.Fatalf("PlayLand(0, Bojuka Bog) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if want := []model.PlayerID{0, 1}; !slices.Equal(offered, want) {
		t.Errorf("players offered = %v, want %v", offered, want)
	}
}

// offeredPlayers records the players offered as targets, and chooses as [engine.DefaultChooser] does.
type offeredPlayers struct{ players *[]model.PlayerID }

func (r offeredPlayers) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionTarget {
		for _, o := range c.Options {
			*r.players = append(*r.players, o.Player)
		}
	}
	return engine.DefaultChooser{}.Choose(v, c)
}
