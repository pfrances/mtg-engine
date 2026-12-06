package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// flyers is a filter for the creatures with flying.
var flyers = model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Keywords: model.NewKeywordSet(engine.KeywordFlying)} //nolint:gochecknoglobals // a read-only fixture

// TestRule611_3a_StaticEffectAffectsWhatItsTextIndicatesBeforeItApplies checks that a static ability's effect affects the objects its text indicates
// as the layers have made them before it applies, all of them, even though applying it to some changes what its text would indicate (611.3a).
func TestRule611_3a_StaticEffectAffectsWhatItsTextIndicatesBeforeItApplies(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	angels := []engine.ObjectID{engine.PutOntoBattlefield(g, 0, "Serra Angel"), engine.PutOntoBattlefield(g, 1, "Serra Angel")}
	engine.PutCardOntoBattlefield(g, 1, model.Permanent(model.CopiableValues{
		Name: "Test Grounding", Types: model.NewTypeSet(model.CardTypeEnchantment),
		// "As long as two or more creatures have flying, creatures with flying lose all abilities."
		Statics: model.Statics{Layered: []model.LayeredEffect{{
			LoseAll: true,
			Objects: func(v model.View, o model.Object) bool {
				return o.Zone == model.ZoneBattlefield && flyers.Matches(v, o) && len(v.Permanents(flyers)) >= 2
			},
		}}},
	}))
	for _, id := range angels {
		wantKeyword(t, g, id, engine.KeywordFlying, false, "a Serra Angel")
	}
}

// TestRule613_8a_StaticGrantReadsTheEffectsItDependsOn checks that a static ability's effect in layer 6 reads the objects as the layers have made them so far:
// a resolution's effect with an earlier timestamp has applied (611.3a, 613.7a), and one with a later timestamp has too when applying it would change what
// the static ability's effect applies to, which makes the static ability's effect depend on it (613.8a).
func TestRule613_8a_StaticGrantReadsTheEffectsItDependsOn(t *testing.T) {
	t.Parallel()

	// "Creature cards in your hand have flash as long as you control a creature with flying."
	academy := model.Permanent(model.CopiableValues{
		Name: "Test Academy", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Statics: model.Statics{Layered: []model.LayeredEffect{{
			Objects: func(v model.View, o model.Object) bool {
				return o.Owner == v.You() && o.Zone == model.ZoneHand && len(v.Permanents(model.ObjectFilter{
					Types: flyers.Types, Keywords: flyers.Keywords, Controller: model.ControllerYou,
				})) > 0
			},
			AddKeywords: model.NewKeywordSet(model.KeywordFlash),
		}}},
	})

	t.Run("flying_given_before_the_source_entered", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		engine.GiveUntilEndOfTurn(g, bears, model.NewKeywordSet(engine.KeywordFlying))
		engine.PutCardOntoBattlefield(g, 0, academy)
		inHand := engine.PutInHand(g, 0, "Grizzly Bears")[0]
		wantKeyword(t, g, inHand, model.KeywordFlash, true, "a card in hand")
	})

	t.Run("flying_given_after_the_source_entered", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		engine.PutCardOntoBattlefield(g, 0, academy)
		engine.GiveUntilEndOfTurn(g, bears, model.NewKeywordSet(engine.KeywordFlying))
		inHand := engine.PutInHand(g, 0, "Grizzly Bears")[0]
		wantKeyword(t, g, inHand, model.KeywordFlash, true, "a card in hand")
	})

	t.Run("flyer_under_dress_down", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Serra Angel")
		engine.PutOntoBattlefield(g, 1, "Dress Down")
		engine.PutCardOntoBattlefield(g, 0, academy)
		inHand := engine.PutInHand(g, 0, "Grizzly Bears")[0]
		wantKeyword(t, g, inHand, model.KeywordFlash, false, "a card in hand")
	})
}

// TestRule613_8a_GrantWaitsForTheRemovalOfItsSourcesAbilities checks that Teferi, Mage of Zhalfir's grant depends on Dress Down's removal of abilities,
// so applies after it whatever their timestamps, and so doesn't exist (604.2, 613.8a).
func TestRule613_8a_GrantWaitsForTheRemovalOfItsSourcesAbilities(t *testing.T) {
	t.Parallel()

	// Each enters in turn, under its controller: Teferi under player 0, Dress Down under player 1.
	controllers := map[string]engine.PlayerID{"Teferi, Mage of Zhalfir": 0, "Dress Down": 1}
	for name, order := range map[string][]string{
		"dress_down_first": {"Dress Down", "Teferi, Mage of Zhalfir"},
		"teferi_first":     {"Teferi, Mage of Zhalfir", "Dress Down"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			ids := map[string]engine.ObjectID{}
			for _, card := range order {
				ids[card] = engine.PutOntoBattlefield(g, controllers[card], card)
			}
			teferi := ids["Teferi, Mage of Zhalfir"]
			bears := engine.PutInHand(g, 0, "Grizzly Bears")[0]
			wantKeyword(t, g, bears, model.KeywordFlash, false, "a creature card in hand")
			wantKeyword(t, g, teferi, model.KeywordFlash, false, "Teferi itself")
		})
	}
}

// TestRule613_1f_OneAbilityRemovesThenAddsAndGoesWhole checks a static ability that both removes abilities and adds one (613.1f):
// it has the objects lose all abilities, then gain the one it adds; and once its permanent loses its abilities, the whole of it stops (604.2).
func TestRule613_1f_OneAbilityRemovesThenAddsAndGoesWhole(t *testing.T) {
	t.Parallel()

	// "Creatures lose all abilities and have reach."
	treant := model.Permanent(model.CopiableValues{
		Name: "Test Treant", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Statics: model.Statics{Layered: []model.LayeredEffect{{
			Objects: func(_ model.View, o model.Object) bool {
				return o.Zone == model.ZoneBattlefield && o.Types.Has(model.CardTypeCreature)
			},
			LoseAll:     true,
			AddKeywords: model.NewKeywordSet(model.KeywordReach),
		}}},
	})

	t.Run("alone", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		angel := engine.PutOntoBattlefield(g, 0, "Serra Angel")
		engine.PutCardOntoBattlefield(g, 1, treant)
		wantKeyword(t, g, angel, engine.KeywordFlying, false, "Serra Angel")
		wantKeyword(t, g, angel, model.KeywordReach, true, "Serra Angel")
	})

	for name, dressDownFirst := range map[string]bool{"dress_down_first": true, "dress_down_last": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			angel := engine.PutOntoBattlefield(g, 0, "Serra Angel")
			if dressDownFirst {
				engine.PutOntoBattlefield(g, 0, "Dress Down")
			}
			engine.PutCardOntoBattlefield(g, 1, treant)
			if !dressDownFirst {
				engine.PutOntoBattlefield(g, 0, "Dress Down")
			}
			wantKeyword(t, g, angel, engine.KeywordFlying, false, "Serra Angel")
			wantKeyword(t, g, angel, model.KeywordReach, false, "Serra Angel")
		})
	}
}
