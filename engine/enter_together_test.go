package engine_test

// What enters the battlefield in one event: how each permanent enters is read before any of them is there (614.12), whatever the order they enter in.

import (
	"slices"
	"strings"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule614_12_WhatEntersTogetherDoesntChangeWhetherALandEntersTapped checks 614.12, 614.1c: Eerie Ultimatum returns an Island and Castle Vantress at once,
// which enters tapped, as its controller controls no Island before the event, whichever of the two enters first.
func TestRule614_12_WhatEntersTogetherDoesntChangeWhetherALandEntersTapped(t *testing.T) {
	t.Parallel()

	for _, order := range [][]string{{"Island", "Castle Vantress"}, {"Castle Vantress", "Island"}} {
		t.Run(firstOf(order), func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhaseWith(t, choosingAll())
			for _, name := range order {
				engine.PutInGraveyard(g, 0, name)
			}

			mustCastEerieUltimatum(t, g)

			castle := permanentNamed(g, 0, "Castle Vantress")
			if tapped, ok := g.IsTapped(castle); !ok || !tapped {
				t.Errorf("IsTapped(Castle Vantress) = %v, %v, want tapped", tapped, ok)
			}
		})
	}
}

// TestRule614_12_WhatEntersTogetherDoesntTakeAwayAnEnterWithCounters checks 614.12, 122.6: Eerie Ultimatum returns Humility and Servant of the Scale at once.
// Humility's effect doesn't exist before the event, so the Servant enters with its counter, whichever of the two enters first (Solemnity's ruling of 2017-07-14
// covers the same case).
func TestRule614_12_WhatEntersTogetherDoesntTakeAwayAnEnterWithCounters(t *testing.T) {
	t.Parallel()

	for _, order := range [][]string{{"Humility", "Servant of the Scale"}, {"Servant of the Scale", "Humility"}} {
		t.Run(firstOf(order), func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhaseWith(t, choosingAll())
			for _, name := range order {
				engine.PutInGraveyard(g, 0, name)
			}

			mustCastEerieUltimatum(t, g)

			servant := permanentNamed(g, 0, "Servant of the Scale")
			if got := g.Counters(servant, model.CounterKindPlusOnePlusOne); got != 1 {
				t.Errorf("Counters(Servant of the Scale) = %d, want 1", got)
			}
		})
	}
}

// TestRule303_4f_AnAurasHostIsReadBeforeAnythingEnters checks 303.4f, 614.12 and the Open the Vaults ruling (2020-08-07): Open the Vaults returns Opalescence
// and Control Magic at once. Player 1's Phyrexian Arena is no creature before the event, so Control Magic has nothing to enchant and stays in the graveyard,
// whichever of the two enters first.
func TestRule303_4f_AnAurasHostIsReadBeforeAnythingEnters(t *testing.T) {
	t.Parallel()

	for _, order := range [][]string{{"Opalescence", "Control Magic"}, {"Control Magic", "Opalescence"}} {
		t.Run(firstOf(order), func(t *testing.T) {
			t.Parallel()

			g, _ := newTimestampGame(t, order)
			engine.PutOntoBattlefield(g, 1, "Phyrexian Arena")
			for _, name := range order {
				engine.PutInGraveyard(g, 0, name)
			}

			mustCastOpenTheVaults(t, g)

			if onBattlefield(g, 0, "Control Magic") || !onBattlefield(g, 1, "Phyrexian Arena") {
				t.Errorf("Permanents(0) = %q, Permanents(1) = %q, want Control Magic in the graveyard and the Arena under player 1", permanentNames(g, 0), permanentNames(g, 1))
			}
		})
	}
}

// TestRule303_4f_AnAuraEntersAttachedToWhatItsPlayerChoseWhateverEntersWithIt checks 303.4f, 303.4d, 302.6: player 1's Control Magic, returned by Open the Vaults
// with their Animate Auras, enters attached to player 0's Grizzly Bears, which gives player 1 control of them until, a creature that enchants, it is put into
// the graveyard by a state-based action (704.5m). Player 0 hasn't controlled the Bears continuously since their turn began, so they can't attack,
// whichever of the two enters first.
func TestRule303_4f_AnAuraEntersAttachedToWhatItsPlayerChoseWhateverEntersWithIt(t *testing.T) {
	t.Parallel()

	for _, order := range [][]string{{"Animate Auras", "Control Magic"}, {"Control Magic", "Animate Auras"}} {
		t.Run(firstOf(order), func(t *testing.T) {
			t.Parallel()

			g, _ := newTimestampGame(t, order, animateAuras())
			bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			mustPassUntil(t, g, 3, model.StepPrecombatMain)
			for _, name := range order {
				engine.PutInGraveyard(g, 1, name)
			}

			mustCastOpenTheVaults(t, g)

			if !slices.Contains(names(g, g.Graveyard(1)), "Control Magic") || !onBattlefield(g, 0, "Grizzly Bears") {
				t.Fatalf("Graveyard(1) = %q, Permanents(0) = %q, want Control Magic in the graveyard and the Bears back", names(g, g.Graveyard(1)), permanentNames(g, 0))
			}
			if g.CanAttack(bears) {
				t.Error("CanAttack(Grizzly Bears) = true, want false: player 1 has controlled them")
			}
		})
	}
}

// TestRule616_1_ThePlayerAPermanentEntersUnderOrdersTheReplacementsOfItsCounters checks 616.1, 614.12, 122.6: player 0's Servant of the Scale enters under player 1's
// control, with player 1's Conclave Mentor and Vorinclex to modify the counter it enters with. The affected object's controller is player 1, who chooses, though
// the Servant isn't on the battlefield as they do.
func TestRule616_1_ThePlayerAPermanentEntersUnderOrdersTheReplacementsOfItsCounters(t *testing.T) {
	t.Parallel()

	var servant model.ObjectID
	var asked []model.PlayerID
	cfg, decks := testConfig(t, instant("Probe", model.Do(func(ctx model.Ctx) { ctx.PutOntoBattlefield(model.Entering{Under: model.ControlOf(1)}, servant) })))
	cfg.Chooser = picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionApplyReplacement {
			asked = append(asked, c.Player)
			return []int{0}
		}
		return nil
	}}
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 1, "Conclave Mentor")
	engine.PutOntoBattlefield(g, 1, vorinclex)
	engine.PutInGraveyard(g, 0, "Servant of the Scale")
	servant = g.Graveyard(0)[0]

	mustCastWith(t, g, 0, "Probe", engine.CastChoices{})
	mustResolveStack(t, g)

	if len(asked) == 0 || asked[0] != 1 {
		t.Errorf("players who chose the replacement to apply = %v, want player 1", asked)
	}
	// Conclave Mentor's one more, chosen first, then Vorinclex's doubling of what player 1 puts.
	if got := g.Counters(permanentNamed(g, 1, "Servant of the Scale"), model.CounterKindPlusOnePlusOne); got != 4 {
		t.Errorf("Counters(Servant of the Scale) = %d, want 4", got)
	}
}

// TestRule614_17d_ARuleKeepsCountersOffAPermanentAsItWouldExist checks 614.17d, 614.12, 122.6: player 0's Chainbreaker enters under the control of player 1,
// whose Melira, Sylvok Outcast keeps -1/-1 counters off the creatures they control, as the Chainbreaker would be one of them.
func TestRule614_17d_ARuleKeepsCountersOffAPermanentAsItWouldExist(t *testing.T) {
	t.Parallel()

	var card model.ObjectID
	cfg, decks := testConfig(t, instant("Probe", model.Do(func(ctx model.Ctx) { ctx.PutOntoBattlefield(model.Entering{Under: model.ControlOf(1)}, card) })), chainbreaker())
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 1, "Melira, Sylvok Outcast")
	engine.PutInGraveyard(g, 0, "Chainbreaker")
	card = g.Graveyard(0)[0]

	mustCastWith(t, g, 0, "Probe", engine.CastChoices{})
	mustResolveStack(t, g)

	if got := g.Counters(permanentNamed(g, 1, "Chainbreaker"), model.CounterKindMinusOneMinusOne); got != 0 {
		t.Errorf("Counters(Chainbreaker) = %d, want 0", got)
	}
}

// TestRule614_17d_ACounterARuleKeepsOffAPermanentIsNotOnItAsItWouldExist checks 614.17d, 614.12: with creatures kept from having -1/-1 counters, as by Melira,
// the Chainbreaker that would enter is a 3/3, so an effect about the creatures with power 3 applies to it.
func TestRule614_17d_ACounterARuleKeepsOffAPermanentIsNotOnItAsItWouldExist(t *testing.T) {
	t.Parallel()

	ward := model.Permanent(model.CopiableValues{Name: "Ward", Types: model.NewTypeSet(model.CardTypeEnchantment), Abilities: []model.Ability{
		model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
			Scope: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}},
			Mod:   model.CantHaveCountersPut{Kind: model.CounterKindMinusOneMinusOne},
		}}}},
	}})
	cfg, decks := testConfig(t, chainbreaker(), ward, timeKeeper(func(o model.Object) bool { return o.Power == 3 }))
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, "Ward")
	engine.PutOntoBattlefield(g, 0, "Keeper")

	mustCastWithManaInPool(t, g, 0, "Chainbreaker", model.ColorColorless, model.ColorColorless)
	mustResolveStack(t, g)

	if got := g.Counters(permanentNamed(g, 0, "Chainbreaker"), model.CounterKindTime); got != 1 {
		t.Errorf("Counters(Chainbreaker, time) = %d, want 1", got)
	}
}

// chainbreaker is Chainbreaker, whose activated ability the test doesn't need:
//
//	Chainbreaker enters with two -1/-1 counters on it.
func chainbreaker() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Chainbreaker", ManaCost: model.ManaCost{Generic: 2},
		Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Subtypes: model.ListOf("Scarecrow"), Power: 3, Toughness: 3,
		Abilities: []model.Ability{
			model.EntersWithCounters("Chainbreaker enters with two -1/-1 counters on it.", model.CounterKindMinusOneMinusOne, 2),
		},
	})
}

// TestRule614_17d_APermanentsOwnRuleKeepsCountersOffItAsItEnters checks 614.12, 614.17d, 122.6: Tatterkite's "This creature can't have counters put on it"
// would apply to it once it is on the battlefield, so it enters with none of Master Biomancer's +1/+1 counters.
func TestRule614_17d_APermanentsOwnRuleKeepsCountersOffItAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, tatterkite())
	engine.PutOntoBattlefield(g, 0, "Master Biomancer")

	mustCastWithManaInPool(t, g, 0, "Tatterkite", model.ColorColorless, model.ColorColorless, model.ColorColorless)
	mustResolveStack(t, g)

	if got := g.Counters(permanentNamed(g, 0, "Tatterkite"), model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("Counters(Tatterkite) = %d, want 0", got)
	}
}

// tatterkite is Tatterkite, whose rule takes a kind of counter, here the one the test puts:
//
//	Flying
//	This creature can't have counters put on it.
func tatterkite() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Tatterkite", ManaCost: model.ManaCost{Generic: 3},
		Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Subtypes: model.ListOf("Scarecrow"), Power: 2, Toughness: 1,
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
			Scope: model.Matching{Filter: model.ObjectFilter{This: true}},
			Mod:   model.CantHaveCountersPut{Kind: model.CounterKindPlusOnePlusOne},
		}}}}},
	})
}

// TestRule614_12a_ACopiedPlaneswalkerEntersWithItsLoyalty checks 614.12a, 707.5, 306.5b: Clever Impersonator enters as a copy of player 1's
// Liliana, Death's Majesty, so with as many loyalty counters as her printed loyalty, 5.
func TestRule614_12a_ACopiedPlaneswalkerEntersWithItsLoyalty(t *testing.T) {
	t.Parallel()

	cfg, decks := testConfig(t, cleverImpersonator())
	cfg.Chooser = picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionCopy {
			return []int{0}
		}
		return nil
	}}
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	liliana := engine.PutOntoBattlefield(g, 1, "Liliana, Death's Majesty")
	engine.PutCounters(g, liliana, model.CounterKindLoyalty, 2)

	mustCastWithManaInPool(t, g, 0, "Clever Impersonator", model.ColorBlue, model.ColorBlue, model.ColorColorless, model.ColorColorless)
	mustResolveStack(t, g)

	if got := g.Counters(permanentNamed(g, 0, "Liliana, Death's Majesty"), model.CounterKindLoyalty); got != 5 {
		t.Errorf("Counters(the copy) = %d, want 5", got)
	}
}

// cleverImpersonator is Clever Impersonator:
//
//	You may have this creature enter as a copy of any nonland permanent on the battlefield.
func cleverImpersonator() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Clever Impersonator", ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlue: 2}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Shapeshifter"),
		Abilities: []model.Ability{model.MayEnterAsCopy("You may have this creature enter as a copy of any nonland permanent on the battlefield.",
			model.ObjectFilter{ExcludedTypes: model.NewTypeSet(model.CardTypeLand)}, nil)},
	})
}

// TestRule614_12_MasterBiomancerSeesAPermanentAsItWouldExist checks 614.12: with Opalescence on the battlefield, a Phyrexian Arena would be a creature there,
// so it enters with two +1/+1 counters from Master Biomancer.
func TestRule614_12_MasterBiomancerSeesAPermanentAsItWouldExist(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Opalescence")
	engine.PutOntoBattlefield(g, 0, "Master Biomancer")

	mustCastWithManaInPool(t, g, 0, "Phyrexian Arena", model.ColorBlack, model.ColorBlack, model.ColorBlack)
	mustResolveStack(t, g)

	arena := permanentNamed(g, 0, "Phyrexian Arena")
	if got := g.Counters(arena, model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("Counters(Phyrexian Arena) = %d, want 2", got)
	}
}

// TestRule614_12_WhatEntersTogetherDoesntMakeAPermanentACreatureForMasterBiomancer checks 614.12: Open the Vaults returns Opalescence and Phyrexian Arena at once.
// Opalescence's effect doesn't exist before the event, so the Arena would be no creature, and enters with no counter from Master Biomancer, whichever of the two enters first.
func TestRule614_12_WhatEntersTogetherDoesntMakeAPermanentACreatureForMasterBiomancer(t *testing.T) {
	t.Parallel()

	for _, order := range [][]string{{"Opalescence", "Phyrexian Arena"}, {"Phyrexian Arena", "Opalescence"}} {
		t.Run(firstOf(order), func(t *testing.T) {
			t.Parallel()

			g, _ := newTimestampGame(t, order)
			engine.PutOntoBattlefield(g, 0, "Master Biomancer")
			for _, name := range order {
				engine.PutInGraveyard(g, 0, name)
			}

			mustCastOpenTheVaults(t, g)

			arena := permanentNamed(g, 0, "Phyrexian Arena")
			if got := g.Counters(arena, model.CounterKindPlusOnePlusOne); got != 0 {
				t.Errorf("Counters(Phyrexian Arena) = %d, want 0", got)
			}
		})
	}
}

// firstOf names the case of an order of entering by the card that enters first.
func firstOf(order []string) string {
	return strings.ToLower(strings.ReplaceAll(order[0], " ", "_")) + "_first"
}
