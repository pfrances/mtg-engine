package engine_test

// Static abilities of cards generate their effects only while their permanent has them (604.2), in timestamp order with the effects
// of resolutions (613.7), after the removals they depend on (613.8); the rules about casting are gathered once the layers are applied (613.11).

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

func wantKeyword(t *testing.T, g *engine.Game, id model.ObjectID, k model.Keyword, want bool, what string) {
	t.Helper()
	if got := engine.HasKeyword(g, id, k); got != want {
		t.Errorf("%s: has %v = %v, want %v", what, k, got, want)
	}
}

// TestRule604_2_TeferiGrantsNothingWhileDressDownRemovesItsAbility checks 604.2: Teferi, Mage of Zhalfir gives no flash while Dress Down has it lack
// its ability, and gives it again once Dress Down is gone.
func TestRule604_2_TeferiGrantsNothingWhileDressDownRemovesItsAbility(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Teferi, Mage of Zhalfir")
	bears := engine.PutInHand(g, 0, "Grizzly Bears")[0]
	wantKeyword(t, g, bears, model.KeywordFlash, true, "before Dress Down")
	engine.PutOntoBattlefield(g, 1, "Dress Down")
	wantKeyword(t, g, bears, model.KeywordFlash, false, "under Dress Down")
	mustPassUntil(t, g, 2, model.StepUpkeep) // Dress Down is sacrificed at the beginning of the end step
	wantKeyword(t, g, bears, model.KeywordFlash, true, "once Dress Down is sacrificed")
}

// TestRule613_8a_TeferisGrantWaitsForDressDownWhateverTheTimestamps checks 613.8a: Teferi, Mage of Zhalfir's grant depends on Dress Down's removal,
// so Teferi entering later gives flash to nothing, itself included.
func TestRule613_8a_TeferisGrantWaitsForDressDownWhateverTheTimestamps(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Dress Down")
	teferi := engine.PutOntoBattlefield(g, 0, "Teferi, Mage of Zhalfir")
	bears := engine.PutInHand(g, 0, "Grizzly Bears")[0]
	wantKeyword(t, g, bears, model.KeywordFlash, false, "a card in hand")
	wantKeyword(t, g, teferi, model.KeywordFlash, false, "Teferi itself")
}

// TestRule613_11_DressDownStopsLurrusAndThalia checks 613.11: once Dress Down has creatures lose their abilities, Lurrus of the Dream-Den
// permits nothing and Thalia, Guardian of Thraben taxes nothing.
func TestRule613_11_DressDownStopsLurrusAndThalia(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Lurrus of the Dream-Den")
	engine.PutOntoBattlefield(g, 1, "Thalia, Guardian of Thraben")
	engine.PutInGraveyard(g, 0, "Grizzly Bears")
	engine.PutInHand(g, 0, "Swords to Plowshares")
	wantOffers(t, g, "Grizzly Bears", castOffer{Way: spellcast.Way{From: model.ZoneGraveyard}, Via: "Lurrus of the Dream-Den", Cost: manaCost(1, G)})
	wantOffers(t, g, "Swords to Plowshares", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(1, W)})
	engine.PutOntoBattlefield(g, 1, "Dress Down")
	wantOffers(t, g, "Grizzly Bears")
	wantOffers(t, g, "Swords to Plowshares", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(0, W)})
}

// TestRule613_11_DressDownStopsDrannithMagistrate checks 613.11: once Dress Down has creatures lose their abilities, Drannith Magistrate
// prohibits nothing, and Timeline Culler's own warp ability works from the graveyard.
func TestRule613_11_DressDownStopsDrannithMagistrate(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Drannith Magistrate")
	engine.PutInGraveyard(g, 0, "Timeline Culler")
	wantOffers(t, g, "Timeline Culler")
	engine.PutOntoBattlefield(g, 1, "Dress Down")
	wantOffers(t, g, "Timeline Culler", castOffer{Way: spellcast.Way{From: model.ZoneGraveyard, AlternativeCost: model.AlternativeCostKindWarp}, Via: "Timeline Culler", Cost: withLife(manaCost(0, B), 2)})
}

// TestRule613_11_OrreryLosingItsAbilitiesStopsCastingAsThoughFlash checks 613.11, 601.3b: once Vedalken Orrery loses its abilities,
// enchanted by Stop Cold ("Enchanted permanent loses all abilities"), its controller may no longer cast spells as though they had flash.
func TestRule613_11_OrreryLosingItsAbilitiesStopsCastingAsThoughFlash(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	orrery := engine.PutOntoBattlefield(g, 0, "Vedalken Orrery")
	engine.PutInHand(g, 0, "Grizzly Bears")
	mustPassUntil(t, g, 1, model.StepBeginningOfCombat)
	priorityToPlayer0(t, g)
	wantOffers(t, g, "Grizzly Bears", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(1, G)})
	if aura := engine.PutOntoBattlefield(g, 1, "Stop Cold"); !engine.Attach(g, aura, orrery) {
		t.Fatalf("Attach(Stop Cold, Vedalken Orrery) = false, want it attached")
	}
	wantOffers(t, g, "Grizzly Bears")
}

// TestRule613_7_LaterOfFlyingAndDressDownWins checks 613.7, 613.9: between flying given until end of turn and Dress Down's removal, the one
// with the later timestamp wins.
func TestRule613_7_LaterOfFlyingAndDressDownWins(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.GiveUntilEndOfTurn(g, bears, model.NewKeywordSet(model.KeywordFlying))
	engine.PutOntoBattlefield(g, 1, "Dress Down")
	wantKeyword(t, g, bears, model.KeywordFlying, false, "flying, then Dress Down")

	g = mustNewGameInMainPhase(t)
	bears = engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 1, "Dress Down")
	engine.GiveUntilEndOfTurn(g, bears, model.NewKeywordSet(model.KeywordFlying))
	wantKeyword(t, g, bears, model.KeywordFlying, true, "Dress Down, then flying")
}

// TestRule611_3a_GrantReadsAnotherPermanent checks 611.3a: a static ability that gives cards in hand flash while you control a Wizard
// gives it as soon as one enters.
func TestRule611_3a_GrantReadsAnotherPermanent(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	wizard := model.ObjectFilter{Subtypes: model.ListOf("Wizard"), Controller: model.You()}
	engine.PutCardOntoBattlefield(g, 0, model.Permanent(model.CopiableValues{
		Name: "Test Academy", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Zones: model.NewZoneSet(model.ZoneHand), Filter: model.ObjectFilter{Where: func(v model.View, o model.Object) bool {
					return o.Owner == v.You() && len(v.Permanents(wizard)) > 0
				}}},
				Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordFlash)}},
			}},
		},
	}))
	bears := engine.PutInHand(g, 0, "Grizzly Bears")[0]
	wantKeyword(t, g, bears, model.KeywordFlash, false, "without a Wizard")
	engine.PutOntoBattlefield(g, 0, "Drannith Magistrate") // a Human Wizard
	wantKeyword(t, g, bears, model.KeywordFlash, true, "with a Wizard")
}
