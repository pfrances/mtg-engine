package engine_test

// PROTOTYPE (explore/cast-layers): static abilities generate their effects only while their permanent has them (604.2), in timestamp order
// with the effects of resolutions (613.7), after the removals they depend on (613.8); the rules about casting are gathered once the layers are applied
// (613.11). Run it with
//
//	go test ./engine -run TestPrototypeLayers -v

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func wantKeyword(t *testing.T, g *engine.Game, id engine.ObjectID, k engine.Keyword, want bool, what string) {
	t.Helper()
	if got := engine.HasKeyword(g, id, k); got != want {
		t.Errorf("%s: has %v = %v, want %v", what, k, got, want)
	}
}

func TestPrototypeLayers(t *testing.T) {
	t.Run("Teferi, Mage of Zhalfir under Dress Down: no grant while it lacks the ability (604.2), back once Dress Down is gone", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Teferi, Mage of Zhalfir")
		bears := engine.PutInHand(g, 0, "Grizzly Bears")[0]
		wantKeyword(t, g, bears, model.KeywordFlash, true, "before Dress Down")
		engine.PutOntoBattlefield(g, 1, "Dress Down")
		wantKeyword(t, g, bears, model.KeywordFlash, false, "under Dress Down")
		mustPassUntil(t, g, 2, engine.StepUpkeep) // Dress Down is sacrificed at the beginning of the end step
		wantKeyword(t, g, bears, model.KeywordFlash, true, "once Dress Down is sacrificed")
	})

	t.Run("Dress Down then Teferi, Mage of Zhalfir: the grant depends on the removal, whatever the timestamps (613.8a)", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 1, "Dress Down")
		teferi := engine.PutOntoBattlefield(g, 0, "Teferi, Mage of Zhalfir")
		bears := engine.PutInHand(g, 0, "Grizzly Bears")[0]
		wantKeyword(t, g, bears, model.KeywordFlash, false, "a card in hand")
		wantKeyword(t, g, teferi, model.KeywordFlash, false, "Teferi itself")
	})

	t.Run("Dress Down and the rules about casting: Lurrus permits, Drannith Magistrate prohibits, Thalia taxes no more (613.11)", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 0, "Lurrus of the Dream-Den")
		engine.PutOntoBattlefield(g, 1, "Thalia, Guardian of Thraben")
		engine.PutInGraveyard(g, 0, "Grizzly Bears")
		engine.PutInHand(g, 0, "Swords to Plowshares")
		wantOffers(t, g, "Grizzly Bears", castOffer{Way: engine.CastWay{From: model.ZoneGraveyard}, Via: "Lurrus of the Dream-Den", Cost: manaCost(1, G)})
		wantOffers(t, g, "Swords to Plowshares", castOffer{Way: engine.CastWay{From: model.ZoneHand}, Cost: manaCost(1, W)})
		engine.PutOntoBattlefield(g, 1, "Dress Down")
		wantOffers(t, g, "Grizzly Bears")
		wantOffers(t, g, "Swords to Plowshares", castOffer{Way: engine.CastWay{From: model.ZoneHand}, Cost: manaCost(0, W)})

		g = mustNewGameInMainPhase(t)
		engine.PutOntoBattlefield(g, 1, "Drannith Magistrate")
		engine.PutInGraveyard(g, 0, "Timeline Culler")
		wantOffers(t, g, "Timeline Culler")
		engine.PutOntoBattlefield(g, 1, "Dress Down")
		wantOffers(t, g, "Timeline Culler", castOffer{Way: engine.CastWay{From: model.ZoneGraveyard, Cost: model.WarpCost}, Via: "Timeline Culler", Cost: withLife(manaCost(0, B), 2)}) // its own ability works from the graveyard
	})

	t.Run("Vedalken Orrery losing its abilities: no more casting as though spells had flash", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		orrery := engine.PutOntoBattlefield(g, 0, "Vedalken Orrery")
		engine.PutInHand(g, 0, "Grizzly Bears")
		mustPassUntil(t, g, 1, engine.StepBeginningOfCombat)
		priorityTo(t, g, 0)
		wantOffers(t, g, "Grizzly Bears", castOffer{Way: engine.CastWay{From: model.ZoneHand}, Cost: manaCost(1, G)})
		engine.LoseAllAbilities(g, orrery)
		wantOffers(t, g, "Grizzly Bears")
	})

	t.Run("Flying and Dress Down: the later timestamp wins (613.7, 613.9)", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		engine.GiveUntilEndOfTurn(g, bears, model.NewKeywordSet(engine.KeywordFlying))
		engine.PutOntoBattlefield(g, 1, "Dress Down")
		wantKeyword(t, g, bears, engine.KeywordFlying, false, "flying, then Dress Down")

		g = mustNewGameInMainPhase(t)
		bears = engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		engine.PutOntoBattlefield(g, 1, "Dress Down")
		engine.GiveUntilEndOfTurn(g, bears, model.NewKeywordSet(engine.KeywordFlying))
		wantKeyword(t, g, bears, engine.KeywordFlying, true, "Dress Down, then flying")
	})

	t.Run("A grant that reads another permanent: flash while you control a Wizard (611.3a)", func(t *testing.T) {
		g := mustNewGameInMainPhase(t)
		wizard := model.ObjectFilter{Subtypes: model.ListOf("Wizard"), Controller: model.ControllerYou}
		engine.PutCardOntoBattlefield(g, 0, &engine.CardDef{
			Name: "Test Academy", Types: model.NewTypeSet(model.CardTypeEnchantment),
			Statics: model.Statics{Abilities: []model.AbilityEffect{{
				Objects: func(v model.View, o model.Object) bool {
					return o.Owner == v.You() && o.Zone == model.ZoneHand && len(v.Permanents(wizard)) > 0
				},
				Add: model.NewKeywordSet(model.KeywordFlash),
			}}},
		})
		bears := engine.PutInHand(g, 0, "Grizzly Bears")[0]
		wantKeyword(t, g, bears, model.KeywordFlash, false, "without a Wizard")
		engine.PutOntoBattlefield(g, 0, "Drannith Magistrate") // a Human Wizard
		wantKeyword(t, g, bears, model.KeywordFlash, true, "with a Wizard")
	})
}
