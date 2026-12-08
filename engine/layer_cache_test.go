package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// testHumility is "Creatures lose all abilities", as Dress Down has, on a permanent that stays.
var testHumility = model.Permanent(model.CopiableValues{ //nolint:gochecknoglobals // a read-only fixture
	Name: "Test Humility", Types: model.NewTypeSet(model.CardTypeEnchantment),
	Statics: model.Statics{Layered: []model.LayeredEffect{{
		Objects: func(_ model.View, o model.Object) bool {
			return o.Zone == model.ZoneBattlefield && o.Types.Has(model.CardTypeCreature)
		},
		Mods: []model.Mod{model.LoseAll{}},
	}}},
})

// TestRule613_1_CharacteristicsFollowEachChangeUnderAStaticAbility checks that, while a permanent has a static ability that applies in a layer,
// the characteristics of an object read after a change to the game are those the layers make of the game as it now is (613.1, 611.3a),
// for every kind of change the layers read: whatever the engine keeps of what it computed before the change, it doesn't read it after.
func TestRule613_1_CharacteristicsFollowEachChangeUnderAStaticAbility(t *testing.T) {
	t.Parallel()

	t.Run("counters_put_on_a_permanent", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 1, "Dress Down")
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		wantPT(t, g, bears, 2, 2)
		engine.PutCounters(g, bears, engine.CounterKindPlusOnePlusOne, 1)
		wantPT(t, g, bears, 3, 3) // 613.4c
	})

	t.Run("a_permanent_entering", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 1, "Dress Down")
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		wantKeyword(t, g, bears, engine.KeywordFlying, false, "Grizzly Bears")
		angel := engine.PutOntoBattlefield(g, 0, "Serra Angel")
		wantKeyword(t, g, angel, engine.KeywordFlying, false, "a Serra Angel entering under Dress Down")
	})

	t.Run("the_source_leaving", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		humility := engine.PutCardOntoBattlefield(g, 1, testHumility)
		angel := engine.PutOntoBattlefield(g, 0, "Serra Angel")
		wantKeyword(t, g, angel, engine.KeywordFlying, false, "a Serra Angel under Test Humility")
		engine.ExilePermanent(g, humility)
		wantKeyword(t, g, angel, engine.KeywordFlying, true, "a Serra Angel once Test Humility is exiled")
	})

	t.Run("an_effect_created_then_ended", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutCardOntoBattlefield(g, 1, testHumility)
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		wantKeyword(t, g, bears, engine.KeywordFlying, false, "Grizzly Bears")
		engine.GiveUntilEndOfTurn(g, bears, model.NewKeywordSet(engine.KeywordFlying)) // a later timestamp than Test Humility's (613.7)
		wantKeyword(t, g, bears, engine.KeywordFlying, true, "Grizzly Bears given flying")
		mustPassUntil(t, g, 2, engine.StepUpkeep)
		wantKeyword(t, g, bears, engine.KeywordFlying, false, "Grizzly Bears once the effect ended (514.2)")
	})

	t.Run("a_permanent_tapped", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutCardOntoBattlefield(g, 1, model.Permanent(model.CopiableValues{
			Name: "Test Updraft", Types: model.NewTypeSet(model.CardTypeEnchantment),
			// "Tapped creatures have flying."
			Statics: model.Statics{Layered: []model.LayeredEffect{{
				Objects: func(_ model.View, o model.Object) bool {
					return o.Zone == model.ZoneBattlefield && o.Types.Has(model.CardTypeCreature) && o.Tapped
				},
				Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(engine.KeywordFlying)}},
			}}},
		}))
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		wantKeyword(t, g, bears, engine.KeywordFlying, false, "untapped Grizzly Bears")
		engine.Tap(g, bears)
		wantKeyword(t, g, bears, engine.KeywordFlying, true, "tapped Grizzly Bears")
	})

	t.Run("a_player_leaving_the_game", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutCardOntoBattlefield(g, 0, model.Permanent(model.CopiableValues{
			Name: "Test Crowd", Types: model.NewTypeSet(model.CardTypeEnchantment),
			// "As long as you have three or more opponents, creatures you control have flying."
			Statics: model.Statics{Layered: []model.LayeredEffect{{
				Objects: func(v model.View, o model.Object) bool {
					return o.Zone == model.ZoneBattlefield && o.Controller == v.You() && o.Types.Has(model.CardTypeCreature) && len(v.Opponents()) >= 3
				},
				Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(engine.KeywordFlying)}},
			}}},
		}))
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		wantKeyword(t, g, bears, engine.KeywordFlying, true, "Grizzly Bears with three opponents")
		engine.SetLife(g, 3, 0)
		engine.PerformStateBasedActions(g) // 704.5a
		wantKeyword(t, g, bears, engine.KeywordFlying, false, "Grizzly Bears with two opponents")
	})

	t.Run("the_turn_passing", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutCardOntoBattlefield(g, 0, model.Permanent(model.CopiableValues{
			Name: "Test Tailwind", Types: model.NewTypeSet(model.CardTypeEnchantment),
			// "As long as it's your turn, creatures you control have flying."
			Statics: model.Statics{Layered: []model.LayeredEffect{{
				Objects: func(v model.View, o model.Object) bool {
					return o.Zone == model.ZoneBattlefield && o.Controller == v.You() && o.Types.Has(model.CardTypeCreature) && v.Players()[0] == v.You()
				},
				Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(engine.KeywordFlying)}},
			}}},
		}))
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		wantKeyword(t, g, bears, engine.KeywordFlying, true, "Grizzly Bears on its controller's turn")
		mustPassUntil(t, g, 2, engine.StepUpkeep)
		wantKeyword(t, g, bears, engine.KeywordFlying, false, "Grizzly Bears on the next player's turn")
	})

	t.Run("a_prototyped_permanent_entering_as_a_creature_entering_triggers", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Teferi, Mage of Zhalfir")
		engine.PutOntoBattlefield(g, 0, "Metastatic Evangel") // its trigger reads the creature entering as it enters (603.10)
		card := engine.PutInHand(g, 0, "Phyrexian Fleshgorger")[0]
		mustCastID(t, g, 0, card, engine.CastChoices{Way: engine.CastWay{Form: "prototype"}}, engine.ColorBlack, engine.ColorBlack, engine.ColorBlack)
		passAll(g)
		perm := lastIn(g.Permanents(0))
		wantPT(t, g, perm, 3, 3) // 719.3b
	})
}

func wantPT(t *testing.T, g *engine.Game, id engine.ObjectID, power, toughness int) {
	t.Helper()
	if gotP, gotT := g.Power(id), g.Toughness(id); gotP != power || gotT != toughness {
		t.Errorf("%s is %d/%d, want %d/%d", g.Name(id), gotP, gotT, power, toughness)
	}
}
