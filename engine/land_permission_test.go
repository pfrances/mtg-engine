package engine_test

// Playing lands through the rules that permit it (116.2a, 305.1): Bolas's Citadel's "play lands and cast spells from the top of your library".

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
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
	permanent, err := g.PlayLand(0, top)
	if err != nil {
		t.Fatalf("PlayLand(Mountain from the library) returned unexpected error: %v", err)
	}
	if got := g.Name(permanent); got != "Mountain" {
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
	err := g.CastSpell(0, bears, engine.CastChoices{Way: spellcast.Way{From: model.ZoneLibrary, AlternativeCost: model.AlternativeCostKindFromAnotherEffect}})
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
	mustPassUntil(t, g, 5, model.StepPrecombatMain)
	wantLandPlays(t, g, "Mountain", model.FormNormal) // the next turn
	wantLandPlays(t, g, "Forest", model.FormNormal)
	mustPassUntil(t, g, 9, model.StepPrecombatMain)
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
	g := mustNewModalDoubleFacedGame(t, courser)
	engine.PutOnTopOfLibrary(g, 0, "Mountain")
	engine.PutOntoBattlefield(g, 0, "Test Courser")
	wantLandPlays(t, g, "Mountain", model.FormNormal)
	engine.PutOntoBattlefield(g, 1, "Dress Down")
	wantLandPlays(t, g, "Mountain")
}

// TestRule712_9_APermissionForOneLandFaceIsNotOneForTheOther checks 116.2a, 712.9: a permission to play lands is asked about the face played,
// so one for the back face of a modal double-faced card with two land faces doesn't let its front face be played.
func TestRule712_9_APermissionForOneLandFaceIsNotOneForTheOther(t *testing.T) {
	t.Parallel()

	land := func(name string) *model.OracleCard {
		return model.Permanent(model.CopiableValues{Name: name, Types: model.NewTypeSet(model.CardTypeLand)})
	}
	pathway := model.ModalDoubleFaced(land("Test Front"), land("Test Back"))
	backOnly := model.Permanent(model.CopiableValues{
		Name: "Test Cartographer", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.LandPermission{
				From:  model.ZoneLibrary,
				Lands: func(_ model.View, c model.Casting) bool { return c.Spell.Name == "Test Back" },
			}}}}},
		},
	})
	g := newPlayerGame(t, 0, nil, pathway, backOnly)
	engine.PutOntoBattlefield(g, 0, "Test Cartographer")
	engine.PutOnTopOfLibrary(g, 0, "Test Front")
	top := g.Library(0)[len(g.Library(0))-1]

	if _, err := g.PlayLandAs(0, top, model.FormNormal); !errors.Is(err, engine.ErrNoPermissionToPlay) {
		t.Errorf("PlayLandAs(0, the card on top of the library, model.FormNormal) = %v, want %v", err, engine.ErrNoPermissionToPlay)
	}
	if _, err := g.PlayLandAs(0, top, model.FormBackFace); err != nil {
		t.Errorf("PlayLandAs(0, the card on top of the library, model.FormBackFace) returned unexpected error: %v", err)
	}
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

// TestRule716_3d_TheLandOfAnAdventureIsPlayedFromExile checks 716.3d, 305.2, 305.3: player 0's Reactor Raid resolves and is exiled, and for as long as Midgar, City of Mako, its land,
// remains exiled they may play it, at most one land a turn and only on their own turn, and never as an Adventure. Nobody else may.
func TestRule716_3d_TheLandOfAnAdventureIsPlayedFromExile(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustPlayIsland(t, g)
	midgar := mustExileAfterReactorRaid(t, g, 0, engine.PutInHand(g, 0, "Midgar, City of Mako")[0])

	wantLandPlays(t, g, "Midgar, City of Mako") // the Island was this turn's land
	if _, err := g.PlayLand(0, midgar); !errors.Is(err, engine.ErrLandAlreadyPlayed) {
		t.Errorf("PlayLand(0, Midgar) after an Island = %v, want %v (305.2)", err, engine.ErrLandAlreadyPlayed)
	}

	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	if _, err := g.PlayLand(1, midgar); !errors.Is(err, engine.ErrNoPermissionToPlay) {
		t.Errorf("PlayLand(1, player 0's Midgar) = %v, want %v", err, engine.ErrNoPermissionToPlay)
	}
	priorityToPlayer0(t, g)
	wantLandPlays(t, g, "Midgar, City of Mako")
	if _, err := g.PlayLand(0, midgar); !errors.Is(err, engine.ErrCantPlayLandNow) {
		t.Errorf("PlayLand(0, Midgar) on player 1's turn = %v, want %v (305.3)", err, engine.ErrCantPlayLandNow)
	}
	mustPassToPlayer(t, g, 1) // the rounds of passes below start with the active player

	mustPassUntil(t, g, 5, model.StepPrecombatMain) // player 0's next turn
	wantLandPlays(t, g, "Midgar, City of Mako", model.FormNormal)
	wantOffers(t, g, "Midgar, City of Mako") // neither as the Adventure nor, as it is a land, as a spell (305.9)
	engine.AddMana(g, 0, model.ColorBlack)
	engine.AddMana(g, 0, model.ColorBlack)
	engine.AddMana(g, 0, model.ColorBlack)
	if err := g.CastSpell(0, midgar, engine.CastChoices{Way: spellcast.Way{Form: model.FormAdventure}}); !errors.Is(err, engine.ErrNoPermission) {
		t.Errorf("CastSpell(Reactor Raid from exile) = %v, want %v", err, engine.ErrNoPermission)
	}
	if _, err := g.PlayLandAs(0, midgar, model.FormAdventure); !errors.Is(err, engine.ErrNotALand) {
		t.Errorf("PlayLandAs(Midgar, as the Adventure) = %v, want %v", err, engine.ErrNotALand)
	}

	land, err := g.PlayLand(0, midgar)
	if err != nil {
		t.Fatalf("PlayLand(0, Midgar from exile) returned unexpected error: %v", err)
	}
	if got := g.Name(land); got != "Midgar, City of Mako" || !controls(g, 0, land) {
		t.Errorf("the permanent is %q, controlled by player 0 = %t, want Midgar, City of Mako under their control", got, controls(g, 0, land))
	}
	wantTapped(t, g, land, true, "as Midgar enters")
}

// TestRule716_3d_ALandExiledAgainIsNoLongerTheOneOfTheAdventure checks 716.3d, 400.7: Midgar, City of Mako, played from exile and exiled again, is a new object, which didn't remain exiled:
// player 0 may not play it.
func TestRule716_3d_ALandExiledAgainIsNoLongerTheOneOfTheAdventure(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	midgar := mustExileAfterReactorRaid(t, g, 0, engine.PutInHand(g, 0, "Midgar, City of Mako")[0])
	land, err := g.PlayLand(0, midgar)
	if err != nil {
		t.Fatalf("PlayLand(0, Midgar from exile) returned unexpected error: %v", err)
	}
	engine.ExilePermanent(g, land)
	mustPassUntil(t, g, 5, model.StepPrecombatMain)

	wantLandPlays(t, g, "Midgar, City of Mako")
	if _, err := g.PlayLand(0, lastIn(g.Exile())); !errors.Is(err, engine.ErrNoPermissionToPlay) {
		t.Errorf("PlayLand(0, Midgar exiled from the battlefield) = %v, want %v", err, engine.ErrNoPermissionToPlay)
	}
}

// TestRule716_3d_TheControllerOfAnAdventurePlaysItsLandWhoeverOwnsIt checks 716.3d: player 0 casts Reactor Raid with Grenzo, Havoc Raiser from a card player 1 owns:
// player 0, who controlled the Adventure, may play its land from exile, and player 1, its owner, may not.
func TestRule716_3d_TheControllerOfAnAdventurePlaysItsLandWhoeverOwnsIt(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	grenzo := engine.PutOntoBattlefield(g, 0, "Grenzo, Havoc Raiser")
	engine.PutOnTopOfLibrary(g, 1, "Midgar, City of Mako")
	attackWithGrenzo(t, g, grenzo, 1) // player 1 controls no creature to goad: the other mode
	if got, want := names(g, g.Exile()), []string{"Midgar, City of Mako"}; !slices.Equal(got, want) {
		t.Fatalf("Exile() = %q, want %q", got, want)
	}
	mustPassUntil(t, g, 1, model.StepPostcombatMain)
	wantLandPlays(t, g, "Midgar, City of Mako") // Grenzo's permission is to cast it
	midgar := mustExileAfterReactorRaid(t, g, 0, g.Exile()[0])

	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	if _, err := g.PlayLand(1, midgar); !errors.Is(err, engine.ErrNoPermissionToPlay) {
		t.Errorf("PlayLand(1, their own Midgar) = %v, want %v", err, engine.ErrNoPermissionToPlay)
	}
	mustPassUntil(t, g, 5, model.StepPrecombatMain)
	wantLandPlays(t, g, "Midgar, City of Mako", model.FormNormal)
	land, err := g.PlayLand(0, midgar)
	if err != nil {
		t.Fatalf("PlayLand(0, player 1's Midgar) returned unexpected error: %v", err)
	}
	if !controls(g, 0, land) {
		t.Error("player 0 doesn't control the Midgar they played, want them to")
	}
}

// mustExileAfterReactorRaid has the player cast Midgar, City of Mako from where it is as its Adventure, Reactor Raid, which resolves, and returns the card it is in exile.
func mustExileAfterReactorRaid(t *testing.T, g *engine.Game, p model.PlayerID, midgar model.ObjectID) model.ObjectID {
	t.Helper()

	b := model.ColorBlack
	mustCastID(t, g, p, midgar, engine.CastChoices{Way: spellcast.Way{Form: model.FormAdventure}}, b, b, b)
	if got := g.Name(lastIn(g.Stack())); got != "Reactor Raid" {
		t.Fatalf("on the stack: %q, want Reactor Raid", got)
	}
	mustResolveStack(t, g)
	if got, want := names(g, g.Exile()), []string{"Midgar, City of Mako"}; !slices.Equal(got, want) {
		t.Fatalf("Exile() = %q, want %q", got, want)
	}
	return g.Exile()[0]
}
