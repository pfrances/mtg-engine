package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const testTokenMaker = "Test Token Maker"

// tokenMaker is a test sorcery that creates the tokens, n of them at once, and records what it sees of them as it goes on.
func tokenMaker(token *model.OracleCard, n int, created *[]model.Object) *model.OracleCard {
	return model.Sorcery(model.CopiableValues{Name: testTokenMaker,
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				*created = nil // an act may be done again to be checked (Checks.Replay)
				for _, id := range ctx.CreateTokens(token, n) {
					*created = append(*created, ctx.Object(id))
				}
			})},
		},
	})
}

func testToken(name string, abilities ...model.Ability) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: name, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1, Abilities: abilities,
	})
}

// TestRule903_4_ATokenHasNoColorIdentityOfItsOwn checks 903.4, 108.2b: a color identity is a card's, and a token is no card, so a green token with "{T}: Add {G}." has none.
func TestRule903_4_ATokenHasNoColorIdentityOfItsOwn(t *testing.T) {
	t.Parallel()

	const oracle = "{T}: Add {G}."
	elf := model.Permanent(model.CopiableValues{
		Name: "Test Elf", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1, ColorIndicator: model.NewColors(model.ColorGreen), Oracle: oracle,
		Abilities: []model.Ability{model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindFixed, Mana: model.Mana{model.ColorGreen: 1}}},
	})
	var created []model.Object
	cfg, decks := testConfig(t, tokenMaker(elf, 1, &created))
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)

	mustCastWith(t, g, 0, testTokenMaker, engine.CastChoices{})
	mustResolveStack(t, g)

	if len(created) != 1 {
		t.Fatalf("tokens created = %d, want 1", len(created))
	}
	if got := engine.ColorIdentityOfObject(g, created[0].ID); got != 0 {
		t.Errorf("color identity of the token = %b, want none", got)
	}
}

// TestRule111_2_ATokenEntersTheBattlefieldUnderItsCreatorsControl checks 111.1, 111.2, 110.1: the tokens a spell creates are permanents on the battlefield,
// owned and controlled by the player who creates them, with the characteristics the effect defines (111.3).
func TestRule111_2_ATokenEntersTheBattlefieldUnderItsCreatorsControl(t *testing.T) {
	t.Parallel()

	var created []model.Object
	cfg, decks := testConfig(t, tokenMaker(testToken("Test Token"), 2, &created))
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)

	mustCastWith(t, g, 0, testTokenMaker, engine.CastChoices{})
	passAll(g)

	if got, want := permanentNames(g, 0), []string{"Test Token", "Test Token"}; !slices.Equal(got, want) {
		t.Fatalf("Permanents(0) = %q, want %q", got, want)
	}
	if len(created) != 2 {
		t.Fatalf("tokens created = %d, want 2", len(created))
	}
	for _, o := range created {
		if !o.Token || o.Kind != model.ObjectKindPermanent || o.Zone != model.ZoneBattlefield || o.Owner != 0 || o.Controller != 0 || o.Power != 1 || o.Toughness != 1 || o.Tapped {
			t.Errorf("token = %+v, want an untapped 1/1 token permanent player 0 owns and controls", o)
		}
	}
}

// TestRule111_2_TheTokensAnotherPlayerCreatesAreTheirs checks 111.2, 903.3: the token a spell of player 1 creates is owned and controlled by player 1,
// and is no commander, which only a card is.
func TestRule111_2_TheTokensAnotherPlayerCreatesAreTheirs(t *testing.T) {
	t.Parallel()

	var created []model.Object
	cfg, decks := testConfig(t, tokenMaker(testToken("Test Token"), 1, &created))
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 2, model.StepPrecombatMain)

	mustCastWith(t, g, 1, testTokenMaker, engine.CastChoices{})
	mustResolveStack(t, g)

	if len(created) != 1 || created[0].Owner != 1 || created[0].Controller != 1 || created[0].Commander {
		t.Errorf("tokens created = %+v, want one player 1 owns and controls, and no commander", created)
	}
}

// TestRule614_6_ATokenPutElsewhereInsteadOfEnteringIsCreatedThere checks 614.6, 111.7: a token that a replacement effect puts into exile or a graveyard instead of
// letting onto the battlefield is created there, where abilities see it enter before it ceases to exist. It is no permanent, so the effect creating it is given none.
func TestRule614_6_ATokenPutElsewhereInsteadOfEnteringIsCreatedThere(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		to   model.Zone
	}{
		{name: "exile", to: model.ZoneExile},
		{name: "graveyard", to: model.ZoneGraveyard},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			turnedAway := model.Permanent(model.CopiableValues{
				Name: "Test Turned Away", Types: model.NewTypeSet(model.CardTypeEnchantment),
				Abilities: []model.Ability{
					model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
						Text: "If a token would enter the battlefield, put it elsewhere instead.",
						Applies: func(_ model.View, m model.ProposedZoneChange) bool {
							return m.From == 0 && m.To == model.ZoneBattlefield
						},
						Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
							m.To = tc.to
							return m
						},
					}}}}},
				},
			})
			var created []model.Object
			var seen model.Object
			watcher := testCreature("Test Watcher", model.WheneverThat(model.Each(func(v model.View, e model.EnteredZone) bool {
				return e.To == tc.to && v.Object(e.Object).Token
			}), model.DoThat(func(ctx model.Ctx, e model.EnteredZone) {
				seen = ctx.Object(e.Object)
				ctx.GainLife(2, ctx.You())
			})))
			cfg, decks := testConfig(t, tokenMaker(testToken("Test Token"), 1, &created), turnedAway, watcher)
			g := mustNewGameFrom(t, cfg, decks)
			mustPassUntil(t, g, 1, model.StepPrecombatMain)
			engine.PutOntoBattlefield(g, 0, "Test Turned Away")
			engine.PutOntoBattlefield(g, 0, "Test Watcher")
			life := g.Life(0)

			mustCastWith(t, g, 0, testTokenMaker, engine.CastChoices{})
			passAll(g) // the spell
			passAll(g) // the watcher's trigger

			if got := permanentNames(g, 0); len(created) != 0 || slices.Contains(got, "Test Token") {
				t.Errorf("CreateTokens returned %d and Permanents(0) = %q, want no token permanent", len(created), got)
			}
			if got := g.Life(0) - life; got != 2 {
				t.Errorf("life gained = %d, want 2 from the trigger on the token entering that zone", got)
			}
			if !seen.Token || seen.Zone != tc.to || seen.Name != "Test Token" || seen.Owner != 0 {
				t.Errorf("the watcher saw %+v, want player 0's token where it was put", seen)
			}
			if got := names(g, slices.Concat(g.Exile(), g.Graveyard(0))); slices.Contains(got, "Test Token") {
				t.Errorf("exile and graveyard = %q, want the token to have ceased to exist", got)
			}
		})
	}
}

// TestRule614_16_ATokenEntersThroughTheReplacementsOfItsEntering checks 614.16, 614.1c, 614.12: a token with "This enters tapped", and one entering under a static
// replacement of a permanent that has every creature enter tapped, enters tapped, and what triggers on it entering sees it tapped (603.6a).
func TestRule614_16_ATokenEntersThroughTheReplacementsOfItsEntering(t *testing.T) {
	t.Parallel()

	const slowing = "Test Slowing Field"
	field := model.Permanent(model.CopiableValues{
		Name: slowing, Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text: "Creatures enter tapped.",
				Applies: func(v model.View, m model.ProposedZoneChange) bool {
					return m.To == model.ZoneBattlefield && !m.Tapped && v.Object(m.Object).Types.Has(model.CardTypeCreature)
				},
				Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.Tapped = true
					return m
				},
			}}}}},
		},
	})
	for _, tc := range []struct {
		name  string
		token *model.OracleCard
		field bool
	}{
		{name: "its own", token: testToken("Tapped Token", model.EntersTapped())},
		{name: "a permanent's", token: testToken("Test Token"), field: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var created []model.Object
			seen := map[model.ObjectID]model.Object{} // an act may be done again to be checked (Checks.Replay)
			watcher := testCreature("Test Watcher", model.WheneverThat(model.Enters(model.A(model.ObjectFilter{Token: true})), model.DoThat(func(ctx model.Ctx, entered model.List[model.EnteredZone]) {
				e, _ := entered.First()
				seen[e.Object] = ctx.Object(e.Object)
			})))
			cfg, decks := testConfig(t, tokenMaker(tc.token, 1, &created), field, watcher)
			g := mustNewGameFrom(t, cfg, decks)
			mustPassUntil(t, g, 1, model.StepPrecombatMain)
			engine.PutOntoBattlefield(g, 0, "Test Watcher")
			if tc.field {
				engine.PutOntoBattlefield(g, 1, slowing)
			}

			mustCastWith(t, g, 0, testTokenMaker, engine.CastChoices{})
			passAll(g)
			passAll(g) // the watcher's trigger

			if len(created) != 1 || !created[0].Tapped {
				t.Errorf("tokens created = %+v, want one tapped", created)
			}
			if len(created) == 1 {
				if o, ok := seen[created[0].ID]; !ok || len(seen) != 1 || !o.Token || !o.Tapped {
					t.Errorf("tokens the watcher saw enter = %+v, want the one created, a tapped token", seen)
				}
			}
		})
	}
}

// TestRule704_5d_ATokenOutsideTheBattlefieldCeasesToExist checks 704.5d, 111.7, 603.10a: a token put into a graveyard from the battlefield is there only until
// state-based actions are next checked, and what triggers on it dying does, as it saw it die.
func TestRule704_5d_ATokenOutsideTheBattlefieldCeasesToExist(t *testing.T) {
	t.Parallel()

	var created []model.Object
	mourner := testCreature("Test Mourner", model.WheneverThat(model.Dies(model.A(model.ObjectFilter{Token: true})), model.DoThat(func(ctx model.Ctx, _ model.List[model.LeftZone]) {
		ctx.GainLife(1, ctx.You())
	})))
	cfg, decks := testConfig(t, tokenMaker(testToken("Test Token"), 1, &created), mourner)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, "Test Mourner")
	mustCastWith(t, g, 0, testTokenMaker, engine.CastChoices{})
	passAll(g)
	token := created[0].ID
	life := g.Life(0)

	engine.PutIntoGraveyard(g, token)

	if got := names(g, g.Graveyard(0)); !slices.Contains(got, "Test Token") {
		t.Fatalf("Graveyard(0) = %q, want the token until state-based actions are checked", got)
	}
	passAll(g) // state-based actions, then the trigger goes on the stack
	if got := names(g, g.Graveyard(0)); slices.Contains(got, "Test Token") {
		t.Errorf("Graveyard(0) = %q, want no token left", got)
	}
	passAll(g)
	if got := g.Life(0) - life; got != 1 {
		t.Errorf("life gained = %d, want 1 from the trigger on the token dying", got)
	}
}

// TestRule111_8_ATokenThatLeftTheBattlefieldCantMoveAgain checks 111.8: a token in a graveyard that would be returned to its owner's hand stays in the graveyard.
func TestRule111_8_ATokenThatLeftTheBattlefieldCantMoveAgain(t *testing.T) {
	t.Parallel()

	var created []model.Object
	cfg, decks := testConfig(t, tokenMaker(testToken("Test Token"), 1, &created))
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	mustCastWith(t, g, 0, testTokenMaker, engine.CastChoices{})
	passAll(g)
	engine.PutIntoGraveyard(g, created[0].ID)
	token := lastIn(g.Graveyard(0))

	engine.ReturnToHand(g, token)

	if got := g.Graveyard(0); lastIn(got) != token {
		t.Errorf("Graveyard(0) = %q, want the token still there", names(g, got))
	}
	if got := names(g, g.Hand(0)); slices.Contains(got, "Test Token") {
		t.Errorf("Hand(0) = %q, want no token", got)
	}
}

// TestRule603_10a_ATokenSeesACreatureDieAsItCeasesToExist checks 603.10a, 704.3, 704.5d: a token in the graveyard with "Whenever a creature dies", functioning there,
// ceases to exist in the same event as Grizzly Bears dies, and its ability, which looks back, triggers.
func TestRule603_10a_ATokenSeesACreatureDieAsItCeasesToExist(t *testing.T) {
	t.Parallel()

	mourner := testCreature("Mourner", model.Whenever(model.Dies(model.A(model.ObjectFilter{})), gainLife(1)).FunctioningIn(model.ZoneGraveyard))
	g := mustNewTestGameInMainPhase(t, mourner)
	token := engine.PutTokenCopyOntoBattlefield(g, 0, "Mourner")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutIntoGraveyard(g, token)
	engine.PutCounters(g, bears, model.CounterKindMinusOneMinusOne, 2)

	engine.PerformStateBasedActions(g)
	g.PassPriority()

	if got := names(g, g.Stack()); !slices.Equal(got, []string{"Mourner"}) {
		t.Errorf("Stack() = %v, want the ability of Mourner", got)
	}
}

// TestRule608_2e_EachPlayersTokensAreCreatedAtOnce checks 608.2e, 603.6a, 800.4b: the tokens each player creates enter at once, so a creature that
// gains life as another creature enters sees every one of them, and the player who left creates none.
func TestRule608_2e_EachPlayersTokensAreCreatedAtOnce(t *testing.T) {
	t.Parallel()

	creature := model.NewTypeSet(model.CardTypeCreature)
	warden := model.Permanent(model.CopiableValues{
		Name: "Warden", Types: creature, Power: 1, Toughness: 1,
		Abilities: []model.Ability{model.Whenever(model.Enters(model.A(model.ObjectFilter{Types: creature, Another: true})),
			model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }))},
	})
	var created []model.ObjectID
	spread := model.Sorcery(model.CopiableValues{
		Name: "Spread",
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			created = ctx.CreateTokensForEach(warden, 1, 0, 3, 1, 2)
		})}},
	})
	decks := make([]engine.Deck, 4)
	for p := range decks {
		decks[p].Library = []string{"Island", "Island", "Island", "Island", "Island"}
	}
	g := mustNewGameFrom(t, engine.Config{}, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	mustConcede(t, g, 3)
	life := g.Life(0)

	if err := g.CastSpell(0, engine.PutCardInHand(g, 0, spread), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0) returned unexpected error: %v", err)
	}
	resolveStack(t, g)

	if got := len(g.Permanents(3)); got != 0 {
		t.Errorf("len(Permanents(3)) = %d, want 0: the player left", got)
	}
	if len(created) != 3 || created[1]-created[0] != created[2]-created[1] {
		t.Errorf("CreateTokensForEach = %v, want three tokens with nothing made for the player who left between them", created)
	}
	// Each of the three tokens sees the two others enter.
	for p := range model.PlayerID(3) {
		if got, want := g.Life(p), life+2; got != want {
			t.Errorf("Life(%d) = %d, want %d", p, got, want)
		}
	}
}

// TestRule401_5_TheCardUnderATokenIsTheTopCardRevealed checks 401.5, 108.2b: with Garruk's Horde in play, a player goes on seeing the card under a token put on top of the library.
func TestRule401_5_TheCardUnderATokenIsTheTopCardRevealed(t *testing.T) {
	t.Parallel()

	var shown []string
	ask := instant("Put Then Ask", model.On(anyPermanent(), func(ctx model.Ctx, permanents []model.ObjectID) {
		ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionTop}, permanents...)
		ctx.May(1, model.Purpose{Action: model.ActionShuffle})
	}))
	chooser := picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionShuffle {
			shown = nil // an act may be done again to be checked (Checks.Replay)
			for _, id := range v.Library(0) {
				shown = append(shown, v.Name(id))
			}
		}
		return nil
	}}
	start := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Grizzly Bears", Token: true}, engine.Permanent{Card: "Garruk's Horde"})
	start.Players[0] = engine.PlayerStart{Life: 20, Hand: []string{"Put Then Ask"}, Library: engine.NewLibrary("Mountain", "Forest")}
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, ask), Chooser: chooser}, start)

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: oneEach(model.TargetObject(g.Permanents(0)[0]))}); err != nil {
		t.Fatalf("CastSpell(Put Then Ask) returned unexpected error: %v", err)
	}
	resolveStack(t, g)

	if len(shown) < 2 || shown[1] != "Forest" {
		t.Errorf("the library of player 0 as player 1 sees it, bottom first = %q, want Forest second", shown)
	}
}

// oblation is Oblation: the owner of target nonland permanent shuffles it into their library, then draws two cards.
func oblation() *model.OracleCard {
	nonland := model.ObjectFilter{ExcludedTypes: model.NewTypeSet(model.CardTypeLand)}
	return instant("Oblation", model.On(model.TargetPermanent(nonland), func(ctx model.Ctx, permanents []model.ObjectID) {
		for _, id := range permanents {
			owner := ctx.Object(id).Owner
			ctx.PutIntoLibrary(model.LibraryPlacement{}, id)
			ctx.Shuffle(owner)
			ctx.Draw(2, owner)
		}
	}))
}

// resolveOnOwnToken has player 0, whose library is the one given, cast the spell on a Grizzly Bears token of theirs and resolve it.
func resolveOnOwnToken(t *testing.T, cfg engine.Config, spell string, library ...string) *engine.Game {
	t.Helper()

	start := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Grizzly Bears", Token: true})
	start.Players[0] = engine.PlayerStart{Life: 20, Hand: []string{spell}, Library: engine.NewLibrary(library...)}
	g := mustStartAt(t, cfg, start)
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: oneEach(model.TargetObject(g.Permanents(0)[0]))}); err != nil {
		t.Fatalf("CastSpell(%s) returned unexpected error: %v", spell, err)
	}
	resolveStack(t, g)
	return g
}

// TestRule121_1_ADrawPassesOverATokenInTheLibrary checks that the token Oblation shuffles in, in the library until state-based actions are performed (704.5d),
// is no card there (108.2b), wherever the shuffle puts it: the two cards drawn are the library's.
func TestRule121_1_ADrawPassesOverATokenInTheLibrary(t *testing.T) {
	t.Parallel()

	for seed := range uint64(8) {
		g := resolveOnOwnToken(t, engine.Config{Catalog: mustCatalog(t, oblation()), Seed: seed}, "Oblation", "Forest", "Mountain")

		if got := names(g, g.Hand(0)); !slices.Contains(got, "Forest") || !slices.Contains(got, "Mountain") {
			t.Errorf("seed %d: Hand(0) = %q, want Forest and Mountain", seed, got)
		}
	}
}

// TestRule121_4_ADrawFromALibraryWithATokenAloneFindsNoCard checks 121.4, 704.5b: with the token alone in the library, the player draws from a library with no cards in it.
func TestRule121_4_ADrawFromALibraryWithATokenAloneFindsNoCard(t *testing.T) {
	t.Parallel()

	g := resolveOnOwnToken(t, engine.Config{Catalog: mustCatalog(t, oblation())}, "Oblation")

	if !g.HasLost(0) {
		t.Error("player 0 is still in the game, want them to have lost for drawing with no card in their library")
	}
}

// TestRule701_20a_ATokenInTheLibraryIsNoCardRevealedUntilOneIsSought has Oblation's draws replaced by revealing until a nonland card: the token shuffled in, a nonland
// object, is no card (108.2b), wherever the shuffle puts it, so Opt is the card found.
func TestRule701_20a_ATokenInTheLibraryIsNoCardRevealedUntilOneIsSought(t *testing.T) {
	t.Parallel()

	revealing := model.Permanent(model.CopiableValues{
		Name: "Test Revealing Draw", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedDraw]{
			Text:    "If you would draw a card, instead reveal cards from the top of your library until you reveal a nonland card and put that card into your hand.",
			Applies: func(v model.View, e model.ProposedDraw) bool { return e.Player == v.You() },
			Modify: func(_ model.Replacing, e model.ProposedDraw) model.ProposedDraw {
				e.Instead = &model.RevealUntil{Card: model.ObjectFilter{ExcludedTypes: model.NewTypeSet(model.CardTypeLand)}}
				return e
			},
		}}}}}},
	})
	for seed := range uint64(8) {
		start := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Grizzly Bears", Token: true}, engine.Permanent{Card: "Test Revealing Draw"})
		start.Players[0] = engine.PlayerStart{Life: 20, Hand: []string{"Oblation"}, Library: engine.NewLibrary("Opt")}
		g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, oblation(), revealing), Seed: seed}, start)

		if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: oneEach(model.TargetObject(g.Permanents(0)[0]))}); err != nil {
			t.Fatalf("CastSpell(Oblation) returned unexpected error: %v", err)
		}
		resolveStack(t, g)

		if got := names(g, g.Hand(0)); !slices.Equal(got, []string{"Opt"}) {
			t.Errorf("seed %d: Hand(0) = %q, want Opt", seed, got)
		}
	}
}

// TestRule701_23a_ASearchFindsNoTokenInTheLibrary checks 701.23a, 108.2b: a search of a library looks for a card, which the token put there is not.
func TestRule701_23a_ASearchFindsNoTokenInTheLibrary(t *testing.T) {
	t.Parallel()

	var offered []string
	search := instant("Put Then Search", model.On(anyPermanent(), func(ctx model.Ctx, permanents []model.ObjectID) {
		ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionTop}, permanents...)
		ctx.Search(ctx.You(), 1, model.ObjectFilter{})
	}))
	chooser := picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionSearch {
			offered = nil // an act may be done again to be checked (Checks.Replay)
			for _, o := range c.Options {
				offered = append(offered, v.Name(o.Object))
			}
		}
		return nil
	}}

	resolveOnOwnToken(t, engine.Config{Catalog: mustCatalog(t, search), Chooser: chooser}, "Put Then Search", "Forest", "Mountain")

	if !slices.Equal(offered, []string{"Forest", "Mountain"}) {
		t.Errorf("the cards offered = %q, want Forest and Mountain alone", offered)
	}
}
