package engine_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule305_2_ExplorationAllowsOneMoreLandOnEachOfItsControllersTurns checks 305.2, 305.2a, 613.11: under Exploration, "You may play an additional land on each of your turns",
// its controller plays two lands in a turn and is refused a third, then plays two again on their next turn.
func TestRule305_2_ExplorationAllowsOneMoreLandOnEachOfItsControllersTurns(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Exploration")

	for turn := 1; turn <= 5; turn += 4 {
		mustPassUntil(t, g, turn, model.StepPrecombatMain)
		if err := playLands(g, 0, 2); err != nil {
			t.Fatalf("playLands(0, 2) returned unexpected error: %v", err)
		}
		if offered, err := tryOneMoreLand(g, 0); offered || !errors.Is(err, engine.ErrLandAlreadyPlayed) {
			t.Errorf("one more Forest for player 0: offered %t, PlayLand error %v, want not offered, %v", offered, err, engine.ErrLandAlreadyPlayed)
		}
	}
}

// TestRule305_2a_TheNumberOfLandsAPlayerCanPlayAddsUpEveryEffect checks 305.2, 305.2a: each effect about the player adds to the one land they can normally play,
// and one of another player's permanent is not about them ("you", 109.5).
func TestRule305_2a_TheNumberOfLandsAPlayerCanPlayAddsUpEveryEffect(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		controller model.PlayerID
		permanents []string
		want       int
	}{
		{name: "two_Explorations", permanents: []string{"Exploration", "Exploration"}, want: 3},
		{name: "Azusa", permanents: []string{"Azusa, Lost but Seeking"}, want: 3},
		{name: "Azusa_and_Exploration", permanents: []string{"Azusa, Lost but Seeking", "Exploration"}, want: 4},
		{name: "of_an_opponent", controller: 1, permanents: []string{"Azusa, Lost but Seeking", "Exploration"}, want: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			for _, name := range tc.permanents {
				engine.PutOntoBattlefield(g, tc.controller, name)
			}

			if err := playLands(g, 0, tc.want); err != nil {
				t.Fatalf("playLands(0, %d) returned unexpected error: %v", tc.want, err)
			}
			if offered, err := tryOneMoreLand(g, 0); offered || !errors.Is(err, engine.ErrLandAlreadyPlayed) {
				t.Errorf("one more Forest for player 0: offered %t, PlayLand error %v, want not offered, %v", offered, err, engine.ErrLandAlreadyPlayed)
			}
		})
	}
}

// TestRule305_2a_LandsAlreadyPlayedThisTurnCountAgainstALaterEffect checks 305.2a: the number compared is of the lands already played this turn,
// those played before Azusa, Lost but Seeking entered included, so she then allows two more, not three.
func TestRule305_2a_LandsAlreadyPlayedThisTurnCountAgainstALaterEffect(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	if err := playLands(g, 0, 1); err != nil {
		t.Fatalf("playLands(0, 1) returned unexpected error: %v", err)
	}
	engine.PutOntoBattlefield(g, 0, "Azusa, Lost but Seeking")

	if err := playLands(g, 0, 2); err != nil {
		t.Fatalf("playLands(0, 2) returned unexpected error: %v", err)
	}
	if offered, err := tryOneMoreLand(g, 0); offered || !errors.Is(err, engine.ErrLandAlreadyPlayed) {
		t.Errorf("one more Forest for player 0: offered %t, PlayLand error %v, want not offered, %v", offered, err, engine.ErrLandAlreadyPlayed)
	}
}

// TestRule305_2b_NoMoreLandsOnceTheEffectIsGone checks 305.2b, 613.1f: after two lands under Azusa, Lost but Seeking, Turn to Frog takes her abilities away
// and the number falls to one, below the two already played.
func TestRule305_2b_NoMoreLandsOnceTheEffectIsGone(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	azusa := engine.PutOntoBattlefield(g, 0, "Azusa, Lost but Seeking")
	if err := playLands(g, 0, 2); err != nil {
		t.Fatalf("playLands(0, 2) returned unexpected error: %v", err)
	}
	mustCastWith(t, g, 0, "Turn to Frog", engine.CastChoices{Targets: oneEach(model.TargetObject(azusa))}, model.ColorBlue, model.ColorBlue)
	passAll(t, g)

	if offered, err := tryOneMoreLand(g, 0); offered || !errors.Is(err, engine.ErrLandAlreadyPlayed) {
		t.Errorf("one more Forest for player 0: offered %t, PlayLand error %v, want not offered, %v", offered, err, engine.ErrLandAlreadyPlayed)
	}
}

// TestRule613_11_TheAdditionalLandIsOfWhoeverControlsAzusa checks 305.2, 613.11, 109.5: the "you" of Azusa, Lost but Seeking is her controller, whom Control Magic makes another player:
// her new controller plays three lands on their turn, and her owner, on theirs, one.
func TestRule613_11_TheAdditionalLandIsOfWhoeverControlsAzusa(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	azusa := engine.PutOntoBattlefield(g, 1, "Azusa, Lost but Seeking")
	mustCastWith(t, g, 0, "Control Magic", engine.CastChoices{Targets: oneEach(model.TargetObject(azusa))}, model.ColorBlue, model.ColorBlue, model.ColorBlue, model.ColorBlue)
	passAll(t, g)

	if err := playLands(g, 0, 3); err != nil {
		t.Fatalf("playLands(0, 3) returned unexpected error: %v", err)
	}
	if offered, err := tryOneMoreLand(g, 0); offered || !errors.Is(err, engine.ErrLandAlreadyPlayed) {
		t.Errorf("one more Forest for player 0: offered %t, PlayLand error %v, want not offered, %v", offered, err, engine.ErrLandAlreadyPlayed)
	}
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	if err := playLands(g, 1, 1); err != nil {
		t.Fatalf("playLands(1, 1) returned unexpected error: %v", err)
	}
	if offered, err := tryOneMoreLand(g, 1); offered || !errors.Is(err, engine.ErrLandAlreadyPlayed) {
		t.Errorf("one more Forest for player 1: offered %t, PlayLand error %v, want not offered, %v", offered, err, engine.ErrLandAlreadyPlayed)
	}
}

// TestRule611_2_ExploreAllowsOneMoreLandUntilTheTurnEnds checks 305.2, 611.2a, 611.2c: each Explore that resolves, "You may play an additional land this turn", adds one land
// for the turn, after the one already played too, and none of it is left on its controller's next turn.
func TestRule611_2_ExploreAllowsOneMoreLandUntilTheTurnEnds(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	if err := playLands(g, 0, 1); err != nil {
		t.Fatalf("playLands(0, 1) returned unexpected error: %v", err)
	}
	if offered, err := tryOneMoreLand(g, 0); offered || !errors.Is(err, engine.ErrLandAlreadyPlayed) {
		t.Errorf("one more Forest for player 0: offered %t, PlayLand error %v, want not offered, %v", offered, err, engine.ErrLandAlreadyPlayed)
	}
	for range 2 {
		mustCastWithManaInPool(t, g, 0, "Explore", model.ColorGreen, model.ColorGreen)
		passAll(t, g)
	}

	if err := playLands(g, 0, 2); err != nil {
		t.Fatalf("playLands(0, 2) returned unexpected error: %v", err)
	}
	if offered, err := tryOneMoreLand(g, 0); offered || !errors.Is(err, engine.ErrLandAlreadyPlayed) {
		t.Errorf("one more Forest for player 0: offered %t, PlayLand error %v, want not offered, %v", offered, err, engine.ErrLandAlreadyPlayed)
	}
	mustPassUntil(t, g, 5, model.StepPrecombatMain)
	if err := playLands(g, 0, 1); err != nil {
		t.Fatalf("playLands(0, 1) returned unexpected error: %v", err)
	}
	if offered, err := tryOneMoreLand(g, 0); offered || !errors.Is(err, engine.ErrLandAlreadyPlayed) {
		t.Errorf("one more Forest for player 0: offered %t, PlayLand error %v, want not offered, %v", offered, err, engine.ErrLandAlreadyPlayed)
	}
}

// playLands puts n Forests in the player's hand and has them play them, each offered by [engine.Game.Actions] before it is played (116.2a):
// it returns why the first one that wasn't offered, or was refused, wasn't played.
func playLands(g *engine.Game, p model.PlayerID, n int) error {
	for i, id := range engine.PutInHand(g, p, slices.Repeat([]string{"Forest"}, n)...) {
		if !offersToPlay(g, p, id) {
			return fmt.Errorf("Actions(%d) doesn't offer to play Forest number %d of %d", p, i+1, n)
		}
		if _, err := g.PlayLand(p, id); err != nil {
			return fmt.Errorf("PlayLand(%d, Forest) number %d of %d: %w", p, i+1, n, err)
		}
	}
	return nil
}

// tryOneMoreLand puts a Forest in the player's hand and has them try to play it: it returns whether [engine.Game.Actions] offered it, and what playing it returned.
func tryOneMoreLand(g *engine.Game, p model.PlayerID) (offered bool, err error) {
	id := engine.PutInHand(g, p, "Forest")[0]
	offered = offersToPlay(g, p, id)
	_, err = g.PlayLand(p, id)
	return offered, err
}

// offersToPlay reports whether the player is offered to play the card as a land.
func offersToPlay(g *engine.Game, p model.PlayerID, id model.ObjectID) bool {
	return slices.ContainsFunc(g.Actions(p), func(a engine.Action) bool { return a.Kind == engine.ActionKindPlayLand && a.Object == id })
}
