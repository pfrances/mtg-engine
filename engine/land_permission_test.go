package engine_test

// Playing lands through the rules that permit it (116.2a, 305.1): Bolas's Citadel's "play lands and cast spells from the top of your library".

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
)

// landPlays returns the faces of the cards of that name that Actions offers player 0 to play as a land, in order: "" is the card itself.
func landPlays(g *engine.Game, name string) []string {
	var faces []string
	for _, a := range g.Actions(0) {
		if a.Kind == engine.ActionPlayLand && g.Name(a.Object) == name {
			faces = append(faces, a.Face)
		}
	}
	return faces
}

func wantLandPlays(t *testing.T, g *engine.Game, name string, want ...string) {
	t.Helper()
	if got := landPlays(g, name); !slices.Equal(got, want) {
		t.Errorf("Actions(0) to play %s as a land, by face = %q, want %q", name, got, want)
	}
}

// TestRule116_2a_BolasCitadelLetsYouPlayTheTopOfTheLibraryAsALand checks 116.2a, 305.1, 712.9: Bolas's Citadel: lands are played from the top of the library,
// the top card only.
func TestRule116_2a_BolasCitadelLetsYouPlayTheTopOfTheLibraryAsALand(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOnTopOfLibrary(g, 0, "Forest", "Mountain")
	wantLandPlays(t, g, "Mountain") // no rule yet
	if _, err := g.PlayLand(0, lastIn(engine.Library(g, 0))); !errors.Is(err, engine.ErrNoPermissionToPlay) {
		t.Errorf("PlayLand(top of the library) = %v, want %v", err, engine.ErrNoPermissionToPlay)
	}
	engine.PutOntoBattlefield(g, 0, "Bolas's Citadel")
	wantLandPlays(t, g, "Mountain", "")
	wantLandPlays(t, g, "Forest") // not the top card
	top := lastIn(engine.Library(g, 0))
	perm, err := g.PlayLand(0, top)
	if err != nil {
		t.Fatalf("PlayLand(Mountain from the library) returned unexpected error: %v", err)
	}
	if got := g.Name(perm); got != "Mountain" {
		t.Errorf("Name of the permanent = %q, want Mountain", got)
	}
	wantLandPlays(t, g, "Forest") // it is the top card now, but the land drop is used
	if _, err := g.PlayLand(0, lastIn(engine.Library(g, 0))); !errors.Is(err, engine.ErrLandAlreadyPlayed) {
		t.Errorf("second PlayLand = %v, want %v (305.2)", err, engine.ErrLandAlreadyPlayed)
	}
}

