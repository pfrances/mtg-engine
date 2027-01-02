package engine_test

// Flashback (702.34), on Think Twice, a card of these tests.

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

const thinkTwice = "Think Twice"

// TestRule702_34a_FlashbackCastsTheCardFromYourGraveyardForItsCost checks 702.34a, 601.2f: from its owner's graveyard only, for the flashback cost.
func TestRule702_34a_FlashbackCastsTheCardFromYourGraveyardForItsCost(t *testing.T) {
	t.Parallel()

	g := mustFlashbackGame(t)
	engine.PutInHand(g, 0, thinkTwice)
	fromHand := castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(1, U)}
	engine.PutInGraveyard(g, 1, thinkTwice)
	wantOffers(t, g, thinkTwice, fromHand) // not their graveyard (400.1)

	engine.PutInGraveyard(g, 0, thinkTwice)
	wantOffers(t, g, thinkTwice, fromHand, castOffer{Way: flashbackWay(), Via: thinkTwice, Cost: manaCost(2, U)})
}

// TestRule702_34a_ASpellCastWithFlashbackIsExiledAsItResolves checks 702.34a, 608.2n: it does what it says, then goes to exile rather than the graveyard.
func TestRule702_34a_ASpellCastWithFlashbackIsExiledAsItResolves(t *testing.T) {
	t.Parallel()

	g := mustFlashbackGame(t)
	mustFlashBack(t, g)
	hand := len(g.Hand(0))
	mustResolveStack(t, g)

	if got := len(g.Hand(0)); got != hand+1 {
		t.Errorf("cards in hand = %d, want %d: it drew one", got, hand+1)
	}
	if got, want := names(g, g.Exile()), []string{thinkTwice}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
	if got := g.Graveyard(0); len(got) != 0 {
		t.Errorf("Graveyard(0) = %q, want it empty", names(g, got))
	}
}

// TestRule702_34a_ASpellCastWithoutFlashbackGoesToTheGraveyard checks 702.34a: only the flashback cost paid has it exiled.
func TestRule702_34a_ASpellCastWithoutFlashbackGoesToTheGraveyard(t *testing.T) {
	t.Parallel()

	g := mustFlashbackGame(t)
	mustCastID(t, g, 0, engine.PutInHand(g, 0, thinkTwice)[0], engine.CastChoices{}, U, U)
	mustResolveStack(t, g)

	if got, want := names(g, g.Graveyard(0)), []string{thinkTwice}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
	if got := g.Exile(); len(got) != 0 {
		t.Errorf("Exile() = %q, want it empty", names(g, got))
	}
}

// TestRule702_34a_ASpellCastWithFlashbackIsExiledHoweverItLeavesTheStack checks 702.34a, 701.6a, 614.1a: countered, or returned to its owner's hand.
func TestRule702_34a_ASpellCastWithFlashbackIsExiledHoweverItLeavesTheStack(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		spell string
		mana  []model.Color
	}{
		{name: "countered", spell: "Counterspell", mana: []model.Color{U, U}},
		{name: "returned_to_hand", spell: "Reprieve", mana: []model.Color{W, W}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustFlashbackGame(t)
			spell := mustFlashBack(t, g)
			mustCastID(t, g, 0, engine.PutInHand(g, 0, tc.spell)[0], engine.CastChoices{Targets: oneEach(model.TargetObject(spell))}, tc.mana...)
			passAll(t, g)

			if got, want := names(g, g.Exile()), []string{thinkTwice}; !slices.Equal(got, want) {
				t.Errorf("Exile() = %q, want %q", got, want)
			}
			if len(g.Stack()) != 0 {
				t.Errorf("Stack() = %q, want it empty", names(g, g.Stack()))
			}
		})
	}
}

// flashbackCard is Think Twice: "Draw a card. Flashback {2}{U}".
func flashbackCard() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: thinkTwice, ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlue: 1}},
		Types:     model.NewTypeSet(model.CardTypeInstant),
		Own:       model.CastRules{Permissions: []model.CastPermission{model.Flashback(model.Cost{Mana: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlue: 1}}})}},
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })}},
	})
}

// counterspell is Counterspell.
func counterspell() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Counterspell", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 2}},
		Types: model.NewTypeSet(model.CardTypeInstant),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetSpell(model.ObjectFilter{}), func(ctx model.Ctx, spells []model.ObjectID) {
			ctx.Counter(spells...)
		})}},
	})
}

// reprieve is Reprieve: "Return target spell to its owner's hand. Draw a card.".
func reprieve() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Reprieve", ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorWhite: 1}},
		Types: model.NewTypeSet(model.CardTypeInstant),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetSpell(model.ObjectFilter{}), func(ctx model.Ctx, spells []model.ObjectID) {
			ctx.ReturnToHand(spells...)
			ctx.Draw(1, ctx.You())
		})}},
	})
}

// mustFlashbackGame is a game in player 0's main phase whose catalog has the cards above.
func mustFlashbackGame(t *testing.T) *engine.Game {
	t.Helper()

	cfg, decks := testConfig(t, flashbackCard(), counterspell(), reprieve())
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	return g
}

// flashbackWay is casting a card from the graveyard for its flashback cost.
func flashbackWay() spellcast.Way {
	return spellcast.Way{From: model.ZoneGraveyard, AlternativeCost: model.AlternativeCostKindFlashback}
}

// mustFlashBack puts Think Twice into player 0's graveyard and casts it for its flashback cost, and returns the spell.
func mustFlashBack(t *testing.T, g *engine.Game) model.ObjectID {
	t.Helper()

	engine.PutInGraveyard(g, 0, thinkTwice)
	mustCastID(t, g, 0, lastIn(g.Graveyard(0)), engine.CastChoices{Way: flashbackWay()}, U, U, U)
	return lastIn(g.Stack())
}
