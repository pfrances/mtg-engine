package engine_test

// Playing lands through the rules that permit it (116.2a, 305.1): Bolas's Citadel's "play lands and cast spells from the top of your library".

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// landPlays returns the faces of the cards of that name that Actions offers player 0 to play as a land, in order: the normal form is the card itself.
func landPlays(g *engine.Game, name string) []model.Form {
	var faces []model.Form
	for _, a := range g.Actions(0) {
		if a.Kind == engine.ActionKindPlayLand && g.Name(a.Object) == name {
			faces = append(faces, a.Way.Form)
		}
	}
	return faces
}

func wantLandPlays(t *testing.T, g *engine.Game, name string, want ...model.Form) {
	t.Helper()
	if got := landPlays(g, name); !slices.Equal(got, want) {
		t.Errorf("Actions(0) to play %s as a land, by face = %v, want %v", name, got, want)
	}
}

// TestRule116_2a_BolasCitadelLetsYouPlayTheTopOfTheLibraryAsALand checks 116.2a, 305.1, 712.9: Bolas's Citadel: lands are played from the top of the library,
// the top card only.
func TestRule116_2a_BolasCitadelLetsYouPlayTheTopOfTheLibraryAsALand(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOnTopOfLibrary(g, 0, "Forest", "Mountain")
	wantLandPlays(t, g, "Mountain") // no rule yet
	if _, err := g.PlayLand(0, lastIn(g.Library(0))); !errors.Is(err, engine.ErrNoPermissionToPlay) {
		t.Errorf("PlayLand(top of the library) = %v, want %v", err, engine.ErrNoPermissionToPlay)
	}
	engine.PutOntoBattlefield(g, 0, "Bolas's Citadel")
	wantLandPlays(t, g, "Mountain", model.FormNormal)
	wantLandPlays(t, g, "Forest") // not the top card
	top := lastIn(g.Library(0))
	perm, err := g.PlayLand(0, top)
	if err != nil {
		t.Fatalf("PlayLand(Mountain from the library) returned unexpected error: %v", err)
	}
	if got := g.Name(perm); got != "Mountain" {
		t.Errorf("Name of the permanent = %q, want Mountain", got)
	}
	wantLandPlays(t, g, "Forest") // it is the top card now, but the land drop is used
	if _, err := g.PlayLand(0, lastIn(g.Library(0))); !errors.Is(err, engine.ErrLandAlreadyPlayed) {
		t.Errorf("second PlayLand = %v, want %v (305.2)", err, engine.ErrLandAlreadyPlayed)
	}
}

// TestRule601_3_BolasCitadelPermitsOnlyTheTopCardOfTheLibrary checks 601.3: "from the top of your library": a card under the top one can't be cast.
func TestRule601_3_BolasCitadelPermitsOnlyTheTopCardOfTheLibrary(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Bolas's Citadel")
	engine.PutOnTopOfLibrary(g, 0, "Grizzly Bears", "Island")
	bears := g.Library(0)[len(g.Library(0))-2]
	if g.Name(bears) != "Grizzly Bears" {
		t.Fatalf("second card of the library = %s, want Grizzly Bears", g.Name(bears))
	}
	err := g.CastSpell(0, bears, engine.CastChoices{Way: engine.CastWay{From: model.ZoneLibrary, AlternativeCost: model.AlternativeCostKindFromAnotherEffect}})
	if !errors.Is(err, engine.ErrNoPermission) {
		t.Errorf("CastSpell(Grizzly Bears under the top card) = %v, want %v", err, engine.ErrNoPermission)
	}
}

// TestRule611_2a_ExiledCardsMayBePlayedUntilTheEndOfYourNextTurn checks 116.2a, 611.2a: Light Up the Stage: the land is played on player 0's next turn, not on the one after.
func TestRule611_2a_ExiledCardsMayBePlayedUntilTheEndOfYourNextTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOnTopOfLibrary(g, 0, "Mountain", "Forest")
	mustCastID(t, g, 0, engine.PutInHand(g, 0, "Light Up the Stage")[0], engine.CastChoices{}, R, R, R)
	mustResolveStack(t, g)
	wantLandPlays(t, g, "Mountain", model.FormNormal) // this turn
	mustPassUntil(t, g, 5, engine.StepPrecombatMain)
	wantLandPlays(t, g, "Mountain", model.FormNormal) // the next turn
	wantLandPlays(t, g, "Forest", model.FormNormal)
	mustPassUntil(t, g, 9, engine.StepPrecombatMain)
	wantLandPlays(t, g, "Mountain") // the turn after: the effect has ended
	wantLandPlays(t, g, "Forest")
}

// TestRule113_6_DressDownTakesAwayAPermissionToPlayLands checks 116.2a, 604.2: Dress Down: a creature that lets you play lands from the library, without its abilities, doesn't.
func TestRule113_6_DressDownTakesAwayAPermissionToPlayLands(t *testing.T) {
	t.Parallel()

	courser := model.Permanent(model.CopiableValues{
		Name: "Test Courser", Types: model.NewTypeSet(model.CardTypeCreature), Power: 2, Toughness: 2,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.LandPermission{From: model.ZoneLibrary, Lands: model.AnyCard}}}}},
		},
	})
	g := mustNewMDFCGame(t, courser)
	engine.PutOnTopOfLibrary(g, 0, "Mountain")
	engine.PutOntoBattlefield(g, 0, "Test Courser")
	wantLandPlays(t, g, "Mountain", model.FormNormal)
	engine.PutOntoBattlefield(g, 1, "Dress Down")
	wantLandPlays(t, g, "Mountain")
}

// TestRule305_1_APermissionToPlayLandsReadsWhenTheLandIsPlayed checks 116.2a, 305.1: a permission to play lands is asked about whose turn it is, its number, its step
// and whether it is a time to cast a sorcery, here player 1's precombat main phase of turn 2.
func TestRule305_1_APermissionToPlayLandsReadsWhenTheLandIsPlayed(t *testing.T) {
	t.Parallel()

	seasonal := model.Permanent(model.CopiableValues{
		Name: "Test Season", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.LandPermission{
				From: model.ZoneLibrary,
				Lands: func(v model.View, c model.Casting) bool {
					return c.Active == v.You() && c.Turn == 2 && c.Step == model.StepPrecombatMain && c.SorceryTiming
				},
			}}}}},
		},
	})
	g := newPlayerGame(t, 1, nil, seasonal)
	engine.PutOntoBattlefield(g, 1, "Test Season")
	engine.PutOnTopOfLibrary(g, 1, "Mountain")

	top := g.Library(1)[len(g.Library(1))-1]
	if _, err := g.PlayLand(1, top); err != nil {
		t.Errorf("PlayLand(1, the Mountain on top of the library) returned unexpected error: %v", err)
	}
}

// TestRule305_1_ALandIsPlayedFromTheHandOfThePlayerOrTheTopOfTheirLibrary checks 305.1, 400.3, 116.2a: player 0 can't play an Island from player 1's hand ("from their hand"),
// nor, with Bolas's Citadel, an Island of their library that isn't its top card: the permission is for the top card.
func TestRule305_1_ALandIsPlayedFromTheHandOfThePlayerOrTheTopOfTheirLibrary(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	theirs := engine.PutInHand(g, 1, "Island")[0]
	if _, err := g.PlayLand(0, theirs); err == nil {
		t.Error("PlayLand(0, an Island in player 1's hand) returned no error, want one")
	}
	engine.PutOntoBattlefield(g, 0, "Bolas's Citadel")
	engine.PutOnTopOfLibrary(g, 0, "Island", "Grizzly Bears")
	library := g.Library(0)
	if _, err := g.PlayLand(0, library[len(library)-2]); err == nil {
		t.Error("PlayLand(0, the Island below the top of their library) with Bolas's Citadel returned no error, want one")
	}
}

// TestRule116_2a_AnotherPlayersPermissionToPlayLandsIsTheirs checks 116.2a, 109.5: player 1's Bolas's Citadel lets player 1, not player 0, play lands from the top of their library:
// player 0 can't play the Island on top of their own library.
func TestRule116_2a_AnotherPlayersPermissionToPlayLandsIsTheirs(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Bolas's Citadel")
	engine.PutOnTopOfLibrary(g, 0, "Island")
	library := g.Library(0)

	if _, err := g.PlayLand(0, library[len(library)-1]); err == nil {
		t.Error("PlayLand(0, the Island on top of their library) with player 1's Bolas's Citadel returned no error, want one")
	}
}
