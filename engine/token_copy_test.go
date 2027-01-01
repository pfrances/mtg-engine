package engine_test

// Tokens that are copies of a permanent (707.2, 111.3).

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule111_2_EachPlayerStillInTheGameGetsATokenCopyAtOnce checks 111.2, 603.6a, 800.4b: a copy of a creature that gains life as another enters is created for each
// player: the copies enter at once, so each sees the other enter, and the player who left gets none.
func TestRule111_2_EachPlayerStillInTheGameGetsATokenCopyAtOnce(t *testing.T) {
	t.Parallel()

	creature := model.NewTypeSet(model.CardTypeCreature)
	warden := model.Permanent(model.CopiableValues{
		Name: "Warden", Types: creature, Power: 1, Toughness: 1,
		Abilities: []model.Ability{model.Whenever(model.Enters(model.A(model.ObjectFilter{Types: creature, Another: true})),
			model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }))},
	})
	spread := model.Sorcery(model.CopiableValues{
		Name: "Spread",
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			ctx.CreateTokenCopies(ctx.Permanents(model.ObjectFilter{Types: creature})[0], nil, ctx.Players()...)
		})}},
	})
	decks := make([]engine.Deck, 4)
	for p := range decks {
		decks[p].Library = []string{"Island", "Island", "Island", "Island", "Island"}
	}
	g := mustNewGameFrom(t, engine.Config{}, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutCardOntoBattlefield(g, 0, warden)
	mustConcede(t, g, 3)
	life := g.Life(0)

	if err := g.CastSpell(0, engine.PutCardInHand(g, 0, spread), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0) returned unexpected error: %v", err)
	}
	resolveStack(t, g)

	if got := len(g.Permanents(3)); got != 0 {
		t.Errorf("len(Permanents(3)) = %d, want 0: the player left", got)
	}
	// The Warden sees the three copies enter, and each copy those of the two other players.
	for p, want := range []int{life + 3 + 2, life + 2, life + 2} {
		if got := g.Life(model.PlayerID(p)); got != want {
			t.Errorf("Life(%d) = %d, want %d", p, got, want)
		}
	}
}

// TestRule707_2_ACopyOfATokenDefinedBlackIsBlack checks 111.3, 707.2, 202.2: the colors an effect defines a token with are copiable values of it, so a copy
// of a black token, which has no mana cost, is black.
func TestRule707_2_ACopyOfATokenDefinedBlackIsBlack(t *testing.T) {
	t.Parallel()

	black := model.NewColors(model.ColorBlack)
	created, g := mustCreateWith(t, func(ctx model.Ctx) []model.ObjectID {
		zombie := ctx.CreateTokens(model.CreatureToken(2, 2, black, "Zombie"), 1)
		return ctx.CreateTokenCopies(zombie[0], nil, ctx.You())
	})

	if len(created) != 1 {
		t.Fatalf("copies created = %d, want 1", len(created))
	}
	if got := mustObject(t, g, created[0]); !got.Token || got.Name != "Zombie Token" || got.Colors != black {
		t.Errorf("Object(the copy) = token %t, %q of colors %b, want a black Zombie Token", got.Token, got.Name, got.Colors)
	}
}
