package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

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
		engine.PutCounters(g, bears, model.CounterKindPlusOnePlusOne, 1)
		wantPT(t, g, bears, 3, 3) // 613.4c
	})

	t.Run("a_permanent_entering", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 1, "Dress Down")
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		wantKeyword(t, g, bears, model.KeywordFlying, false, "Grizzly Bears")
		angel := engine.PutOntoBattlefield(g, 0, "Serra Angel")
		wantKeyword(t, g, angel, model.KeywordFlying, false, "a Serra Angel entering under Dress Down")
	})

	t.Run("the_source_leaving", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		humility := engine.PutOntoBattlefield(g, 1, "Humility")
		angel := engine.PutOntoBattlefield(g, 0, "Serra Angel")
		wantKeyword(t, g, angel, model.KeywordFlying, false, "a Serra Angel under Humility")
		engine.ExilePermanent(g, humility)
		wantKeyword(t, g, angel, model.KeywordFlying, true, "a Serra Angel once Humility is exiled")
	})

	t.Run("an_effect_created_then_ended", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 1, "Humility")
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		wantKeyword(t, g, bears, model.KeywordFlying, false, "Grizzly Bears")
		engine.GiveUntilEndOfTurn(g, bears, model.NewKeywordSet(model.KeywordFlying)) // a later timestamp than Humility's (613.7)
		wantKeyword(t, g, bears, model.KeywordFlying, true, "Grizzly Bears given flying")
		mustPassUntil(t, g, 2, model.StepUpkeep)
		wantKeyword(t, g, bears, model.KeywordFlying, false, "Grizzly Bears once the effect ended (514.2)")
	})

	t.Run("a_permanent_tapped", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Adept Watershaper") // "Other tapped creatures you control have indestructible."
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		wantKeyword(t, g, bears, model.KeywordIndestructible, false, "untapped Grizzly Bears")
		engine.Tap(g, bears)
		wantKeyword(t, g, bears, model.KeywordIndestructible, true, "tapped Grizzly Bears")
	})

	t.Run("a_permanent_tapped_by_a_spell_and_untapped_by_the_untap_step", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Adept Watershaper")
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		mustCastWith(t, g, 0, "Frost Breath", engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}}, model.ColorBlue, model.ColorColorless, model.ColorColorless)
		resolveStack(t, g)
		wantKeyword(t, g, bears, model.KeywordIndestructible, true, "Grizzly Bears tapped by Frost Breath (701.26a)")
		mustPassUntil(t, g, 9, model.StepUpkeep) // Frost Breath kept them tapped through their controller's untap step in turn 5
		wantKeyword(t, g, bears, model.KeywordIndestructible, false, "Grizzly Bears untapped by the untap step (502.3)")
	})

	t.Run("a_permanent_tapped_and_destroyed_by_one_resolution", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Adept Watershaper")
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		// No card of the catalog taps a creature and then destroys it: nothing else is told to the layers between the two.
		mustCastTestSpell(t, g, model.On(aCreature(), func(ctx model.Ctx, targets []model.ObjectID) {
			ctx.Tap(targets...)
			ctx.Destroy(targets...)
		}), bears)
		resolveStack(t, g)
		if !controls(g, 0, bears) {
			t.Errorf("Grizzly Bears was destroyed once tapped, want indestructible (701.26a, 702.12b)")
		}
	})

	t.Run("a_creature_tapped_by_attacking", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Adept Watershaper")
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		mustReachDeclareAttackers(t, g)
		mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
		wantKeyword(t, g, bears, model.KeywordIndestructible, true, "Grizzly Bears tapped to attack (508.1f)")
	})

	t.Run("a_player_leaving_the_game", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutCardOntoBattlefield(g, 0, model.Permanent(model.CopiableValues{
			Name: "Test Crowd", Types: model.NewTypeSet(model.CardTypeEnchantment),
			// "As long as you have three or more opponents, creatures you control have flying."
			Abilities: []model.Ability{
				model.Static{Effect: model.Continuous{
					Objects: model.Matching{Filter: model.ObjectFilter{
						Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You(),
						Where: func(v model.View, _ model.Object) bool { return len(v.Opponents()) >= 3 },
					}},
					Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordFlying)}},
				}},
			},
		}))
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		wantKeyword(t, g, bears, model.KeywordFlying, true, "Grizzly Bears with three opponents")
		engine.SetLife(g, 3, 0)
		engine.PerformStateBasedActions(g) // 704.5a
		wantKeyword(t, g, bears, model.KeywordFlying, false, "Grizzly Bears with two opponents")
	})

	t.Run("the_turn_passing", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Bedrock Tortoise") // "During your turn, creatures you control have hexproof."
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		wantKeyword(t, g, bears, model.KeywordHexproof, true, "Grizzly Bears on its controller's turn")
		mustPassUntil(t, g, 2, model.StepUpkeep)
		wantKeyword(t, g, bears, model.KeywordHexproof, false, "Grizzly Bears on the next player's turn")
	})

	t.Run("a_prototyped_permanent_entering_as_a_creature_entering_triggers", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Teferi, Mage of Zhalfir")
		engine.PutOntoBattlefield(g, 0, "Metastatic Evangel") // its trigger reads the creature entering as it enters (603.10)
		card := engine.PutInHand(g, 0, "Phyrexian Fleshgorger")[0]
		mustCastID(t, g, 0, card, engine.CastChoices{Way: spellcast.Way{Form: model.FormPrototyped}}, model.ColorBlack, model.ColorBlack, model.ColorBlack)
		passAll(t, g)
		permanent := lastIn(g.Permanents(0))
		wantPT(t, g, permanent, 3, 3) // 719.3b
	})
}

func wantPT(t *testing.T, g *engine.Game, id model.ObjectID, power, toughness int) {
	t.Helper()
	if gotP, gotT := g.Power(id), g.Toughness(id); gotP != power || gotT != toughness {
		t.Errorf("%s is %d/%d, want %d/%d", g.Name(id), gotP, gotT, power, toughness)
	}
}
