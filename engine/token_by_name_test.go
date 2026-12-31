package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/internal/testcards"
	"mtg-engine/model"
)

// TestRule111_11_ATokenCreatedByNameHasTheCharacteristicsOfTheCard checks 111.11, 111.1, 111.2, 903.4, 108.2b: each of two tokens created by the name of
// Grizzly Bears, with no other characteristic defined, has the card's, its mana cost included, and, as it is no card, no color identity. The player who
// creates them owns and controls them.
func TestRule111_11_ATokenCreatedByNameHasTheCharacteristicsOfTheCard(t *testing.T) {
	t.Parallel()

	card := mustFixture(t, "Grizzly Bears")

	created, g := mustCreateWith(t, func(ctx model.Ctx) []model.ObjectID { return ctx.CreateTokensByName(card, 2) })

	if len(created) != 2 {
		t.Fatalf("tokens created = %d, want 2", len(created))
	}
	want := model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorGreen: 1}}
	for _, id := range created {
		o := mustObject(t, g, id)
		if !o.Token || o.Name != "Grizzly Bears" || o.ManaCost != want || o.Power != 2 || o.Toughness != 2 || !o.Subtypes.Has("Bear") {
			t.Errorf("Object(the token) = token %t, %q %v %d/%d %v, want a Grizzly Bears token as the card", o.Token, o.Name, o.ManaCost, o.Power, o.Toughness, o.Subtypes)
		}
		if o.Owner != 0 || o.Controller != 0 {
			t.Errorf("the token's owner and controller are %d and %d, want player 0, who created it", o.Owner, o.Controller)
		}
		if got := engine.ColorIdentityOfObject(g, o.ID); got != 0 {
			t.Errorf("color identity of the token = %b, want none", got)
		}
	}
}

// TestRule111_5_NoTokenIsCreatedOfAnInstantOrSorceryCard checks 111.5, 110.4: an instant or sorcery card can't be a permanent, so no token is created of Opt
// or Careful Study, by name ([model.Ctx.CreateTokensByName]) or as the definition of a token, which the game keeps as its fault ([engine.Game.Fault]).
func TestRule111_5_NoTokenIsCreatedOfAnInstantOrSorceryCard(t *testing.T) {
	t.Parallel()

	byName := func(ctx model.Ctx, card *model.OracleCard) []model.ObjectID { return ctx.CreateTokensByName(card, 1) }
	defined := func(ctx model.Ctx, card *model.OracleCard) []model.ObjectID { return ctx.CreateTokens(card, 1) }
	for name, tc := range map[string]struct {
		card   string
		create func(model.Ctx, *model.OracleCard) []model.ObjectID
	}{
		"an instant by name":  {card: "Opt", create: byName},
		"a sorcery by name":   {card: "Careful Study", create: byName},
		"an instant, defined": {card: "Opt", create: defined},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			card := mustFixture(t, tc.card)
			created, g := mustCreateWith(t, func(ctx model.Ctx) []model.ObjectID { return tc.create(ctx, card) })

			if len(created) != 0 || len(g.Permanents(0)) != 0 || g.Fault() == nil {
				t.Errorf("created %v, Permanents(0) %v and Fault() = %v, want no token and a fault", created, g.Permanents(0), g.Fault())
			}
		})
	}
}

// TestFaultOfATokenByTheNameOfACardThatCantBeChecked checks #607 for a token created by name: of a permanent card the engine can't play ([model.OracleCard.Check]),
// here one with an empty subtype, no token is created and the game keeps it as its fault ([engine.Game.Fault]).
func TestFaultOfATokenByTheNameOfACardThatCantBeChecked(t *testing.T) {
	t.Parallel()

	wrong := model.Permanent(model.CopiableValues{
		Name: "Test Wrong Creature", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(""), Power: 1, Toughness: 1,
	})

	created, g := mustCreateWith(t, func(ctx model.Ctx) []model.ObjectID { return ctx.CreateTokensByName(wrong, 1) })

	if len(created) != 0 || len(g.Permanents(0)) != 0 || g.Fault() == nil {
		t.Errorf("created %v, Permanents(0) %v and Fault() = %v, want no token and a fault", created, g.Permanents(0), g.Fault())
	}
}

// mustCreateWith has player 0 cast a sorcery of the test that creates tokens as create says, and returns what was created, and the game.
func mustCreateWith(t *testing.T, create func(model.Ctx) []model.ObjectID) ([]model.ObjectID, *engine.Game) {
	t.Helper()

	var created []model.ObjectID
	maker := model.Sorcery(model.CopiableValues{Name: testTokenMaker, Abilities: []model.Ability{
		model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { created = create(ctx) })},
	}})
	start := startInMainPhase()
	start.Players[0].Hand = []string{testTokenMaker}
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, maker)}, start)

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, %s) returned unexpected error: %v", testTokenMaker, err)
	}
	mustResolveStack(t, g)
	return created, g
}

// mustFixture returns the card of the fixtures of that name.
func mustFixture(t *testing.T, name string) *model.OracleCard {
	t.Helper()

	cards := testcards.All()
	i := slices.IndexFunc(cards, func(c *model.OracleCard) bool { return c.Front().Name == name })
	if i < 0 {
		t.Fatalf("testcards.All() holds no %s", name)
	}
	return cards[i]
}
