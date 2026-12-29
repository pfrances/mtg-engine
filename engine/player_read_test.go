package engine_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestPlayerReadsTheLifeCountersAndManaPoolOfThePlayerAsked checks Game.Player (#265): player 1 has 13 life (119.1), 3 poison counters (122.1f) and a red mana (106.4);
// player 0, who has 40 life (903.7), has neither.
func TestPlayerReadsTheLifeCountersAndManaPoolOfThePlayerAsked(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.SetLife(g, 1, 13)
	engine.GivePoisonCounters(g, 1, 3)
	engine.AddMana(g, 1, model.ColorRed)

	var red model.Mana
	red[model.ColorRed] = 1
	for p, want := range []engine.Player{
		{ID: 0, Life: 40},
		{ID: 1, Life: 13, Counters: model.CountersOf(model.CounterKindPoison, 3), ManaPool: red},
	} {
		if diff := cmp.Diff(want, mustPlayer(t, g, model.PlayerID(p)), objectValues()); diff != "" {
			t.Errorf("Player(%d) mismatch (-want +got):\n%s", p, diff)
		}
	}
}

// TestPlayerAndObjectAreNotFollowedOnceRead checks Game.Player and Game.Object (#248, #265): Birds of Paradise read untapped and their controller read with an empty mana pool
// stay so once the Birds are tapped for mana, which only a new read shows.
func TestPlayerAndObjectAreNotFollowedOnceRead(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	birds := engine.PutOntoBattlefield(g, 0, "Birds of Paradise")
	player, object := mustPlayer(t, g, 0), mustObject(t, g, birds)

	if err := g.TapForMana(0, birds, engine.ManaChoice{Color: model.ColorGreen}); err != nil {
		t.Fatalf("TapForMana(0, Birds of Paradise, green) returned unexpected error: %v", err)
	}

	if player.ManaPool != (model.Mana{}) || object.Tapped {
		t.Errorf("read before the mana ability: pool %v, tapped %t, want the empty pool and the untapped Birds of the read", player.ManaPool, object.Tapped)
	}
	if now, birdsNow := mustPlayer(t, g, 0), mustObject(t, g, birds); now.ManaPool[model.ColorGreen] != 1 || !birdsNow.Tapped {
		t.Errorf("read after the mana ability: pool %v, tapped %t, want a green mana and the tapped Birds", now.ManaPool, birdsNow.Tapped)
	}
}

// TestPlayerReadsAPlayerWhoHasLeftTheGameAsLost checks Game.Player (#265): player 1, who concedes (104.3a), is still a player of the game, who has lost it.
func TestPlayerReadsAPlayerWhoHasLeftTheGameAsLost(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	if err := g.Concede(1); err != nil {
		t.Fatalf("Concede(1) returned unexpected error: %v", err)
	}

	if got := mustPlayer(t, g, 1); !got.Lost || got.ID != 1 {
		t.Errorf("Player(1) once they conceded: ID %d, lost %t, want player 1, who has lost", got.ID, got.Lost)
	}
	if mustPlayer(t, g, 0).Lost {
		t.Error("Player(0).Lost = true, want false: player 0 is still in the game")
	}
}

// TestPlayerReadsNoPlayerForAnIDNoPlayerHas checks Game.Player (#265) on IDs on both sides of the four players'.
func TestPlayerReadsNoPlayerForAnIDNoPlayerHas(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)

	for _, p := range []model.PlayerID{-1, 4} {
		if got, ok := g.Player(p); ok || got.ID != 0 || got.Life != 0 {
			t.Errorf("Player(%d) = %+v, %t, want the zero Player, false", p, got, ok)
		}
	}
}

// mustPlayer returns what Game.Player reads of the player, who is one of the game.
func mustPlayer(t *testing.T, g *engine.Game, p model.PlayerID) engine.Player {
	t.Helper()

	got, ok := g.Player(p)
	if !ok {
		t.Fatalf("Player(%d) = false, want a player of the game", p)
	}
	return got
}
