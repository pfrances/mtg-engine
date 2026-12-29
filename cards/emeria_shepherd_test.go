package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// emeriaGame plays the land with Emeria Shepherd on the battlefield, the graveyard of player 0 holding a Marble Diamond, and resolves what it triggers.
func emeriaGame(t *testing.T, land string, declined ...model.Action) *engine.Game {
	t.Helper()

	s := mainPhase([]string{land}, permanentsNamed("Emeria Shepherd")...)
	s.Players[0].Graveyard = []string{"Marble Diamond"}
	g := mustGameChoosingAt(t, decliner{declined: declined}, s)

	mustPlayLandAndResolve(t, g)
	return g
}

// wantDiamond checks where the Marble Diamond is: in player 0's hand, on the battlefield or in their graveyard.
func wantDiamond(t *testing.T, g *engine.Game, hand, battlefield, graveyard int) {
	t.Helper()

	count := func(cards []string) int {
		return len(slices.DeleteFunc(cards, func(n string) bool { return n != "Marble Diamond" }))
	}
	got := [3]int{count(names(g, g.Hand(0))), countNamed(g, 0, "Marble Diamond"), count(names(g, g.Graveyard(0)))}
	if want := [3]int{hand, battlefield, graveyard}; got != want {
		t.Errorf("Marble Diamond in hand, on the battlefield, in the graveyard = %v, want %v", got, want)
	}
}

// TestEmeriaShepherdReturnsACardToYourHandAsALandOfYoursEnters checks "Landfall — Whenever a land you control enters, you may return target nonland
// permanent card from your graveyard to your hand.".
func TestEmeriaShepherdReturnsACardToYourHandAsALandOfYoursEnters(t *testing.T) {
	t.Parallel()

	wantDiamond(t, emeriaGame(t, "Forest"), 1, 0, 0)
}

// TestEmeriaShepherdMayReturnTheCardToTheBattlefieldForAPlains checks "If that land is a Plains, you may return that nonland permanent card to the
// battlefield instead.": you may still take it to your hand, or leave it.
func TestEmeriaShepherdMayReturnTheCardToTheBattlefieldForAPlains(t *testing.T) {
	t.Parallel()

	wantDiamond(t, emeriaGame(t, "Plains"), 0, 1, 0)
	wantDiamond(t, emeriaGame(t, "Plains", model.ActionPutOntoBattlefield), 1, 0, 0)
	wantDiamond(t, emeriaGame(t, "Plains", model.ActionPutOntoBattlefield, model.ActionReturnToHand), 0, 0, 1)
}

// TestEmeriaShepherdMayReturnNothing checks "you may".
func TestEmeriaShepherdMayReturnNothing(t *testing.T) {
	t.Parallel()

	wantDiamond(t, emeriaGame(t, "Forest", model.ActionReturnToHand), 0, 0, 1)
}

// TestEmeriaShepherdDoesNothingAsACreatureEnters checks "a land".
func TestEmeriaShepherdDoesNothingAsACreatureEnters(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Grizzly Bears"}, permanentsNamed("Emeria Shepherd", "Forest", "Forest")...)
	s.Players[0].Graveyard = []string{"Marble Diamond"}
	g := mustGameAt(t, s)

	mustCastAndResolve(t, g, "Grizzly Bears")

	wantDiamond(t, g, 0, 0, 1)
}

// TestEmeriaShepherdReadsAPlainsThatHasLeftAsItLastWas checks "that land is a Plains" of one destroyed before the ability resolves (608.2h).
func TestEmeriaShepherdReadsAPlainsThatHasLeftAsItLastWas(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Plains", "Beast Within"}, permanentsNamed("Emeria Shepherd", "Forest", "Forest", "Forest")...)
	s.Players[0].Graveyard = []string{"Marble Diamond"}
	g := mustGameAt(t, s)
	if _, err := g.PlayLand(0, g.Hand(0)[0]); err != nil {
		t.Fatalf("PlayLand(0, Plains) returned unexpected error: %v", err)
	}

	mustCast(t, g, "Beast Within", model.TargetObject(mustPermanentNamed(t, g, 0, "Plains").ID))
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Plains"); got != 0 {
		t.Fatalf("player 0 controls %d Plains, want it destroyed", got)
	}
	wantDiamond(t, g, 0, 1, 0)
}

// TestEmeriaShepherdDoesNothingForAnOpponentsLand checks "a land you control".
func TestEmeriaShepherdDoesNothingForAnOpponentsLand(t *testing.T) {
	t.Parallel()

	s := opponentsTurn("Plains", nil, "Emeria Shepherd")
	s.Players[0].Graveyard = []string{"Marble Diamond"}
	g := mustGameAt(t, s)

	if _, err := g.PlayLand(1, g.Hand(1)[0]); err != nil {
		t.Fatalf("PlayLand(1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	wantDiamond(t, g, 0, 0, 1)
}

// TestEmeriaShepherdTargetsNonlandPermanentCardsOnly checks "nonland permanent card from your graveyard": neither a land card nor an instant card, nor an opponent's card.
func TestEmeriaShepherdTargetsNonlandPermanentCardsOnly(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Plains"}, permanentsNamed("Emeria Shepherd")...)
	s.Players[0].Graveyard = []string{"Forest", "Opt", "Grizzly Bears", "Marble Diamond"}
	s.Players[1].Graveyard = []string{"Hill Giant"}
	var offered []string
	g := mustGameChoosingAt(t, seeingTargets{&offered}, s)

	mustPlayLandAndResolve(t, g)

	slices.Sort(offered)
	if !slices.Equal(offered, []string{"Grizzly Bears", "Marble Diamond"}) {
		t.Errorf("targets = %q, want Grizzly Bears and Marble Diamond", offered)
	}
}
