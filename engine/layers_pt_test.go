package engine_test

// Static abilities that modify characteristics in several layers: types (613.1d), abilities (613.1f), and power and toughness (613.4).

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func wantPower(t *testing.T, g *engine.Game, id model.ObjectID, power, toughness int, what string) {
	t.Helper()
	if p, tt := g.Power(id), g.Toughness(id); p != power || tt != toughness {
		t.Errorf("%s: power and toughness %d/%d, want %d/%d", what, p, tt, power, toughness)
	}
}

func wantCreature(t *testing.T, g *engine.Game, id model.ObjectID, want bool, what string) {
	t.Helper()
	if got := engine.HasType(g, id, model.CardTypeCreature); got != want {
		t.Errorf("%s: is a creature = %v, want %v", what, got, want)
	}
}

// TestRule613_1d_OpalescenceMakesOtherNonAuraEnchantmentsCreatures checks that Opalescence adds the creature type to every other enchantment
// but itself, with base power and toughness equal to its mana value (613.1d, 613.4b).
func TestRule613_1d_OpalescenceMakesOtherNonAuraEnchantmentsCreatures(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	opalescence := engine.PutOntoBattlefield(g, 0, "Opalescence")
	dressDown := engine.PutOntoBattlefield(g, 1, "Dress Down")
	wantCreature(t, g, opalescence, false, "Opalescence")
	wantCreature(t, g, dressDown, true, "Dress Down")
	wantPower(t, g, dressDown, 2, 2, "Dress Down")
}

// TestRule613_6_AnEffectKeepsApplyingToWhatItStartedWith checks that Opalescence's creature type, from layer 4, is there for Glorious Anthem's
// layer 7c, which gives +1/+1 to creatures its controller controls, and that Opalescence's power and toughness are set in 7b before (613.6, 613.4c).
func TestRule613_6_AnEffectKeepsApplyingToWhatItStartedWith(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Opalescence")
	anthem := engine.PutOntoBattlefield(g, 0, "Glorious Anthem")
	wantPower(t, g, anthem, 4, 4, "Glorious Anthem, a creature it gives +1/+1 to")
}

// TestRule613_4_HumilityAndGloriousAnthemMakeTwoTwoWhateverTheTimestamps checks that +1/+1 from layer 7c applies after the base 1/1 of
// layer 7b, whichever entered first (613.4b, 613.4c).
func TestRule613_4_HumilityAndGloriousAnthemMakeTwoTwoWhateverTheTimestamps(t *testing.T) {
	t.Parallel()

	for name, order := range map[string][]string{
		"humility_first": {"Humility", "Glorious Anthem"},
		"anthem_first":   {"Glorious Anthem", "Humility"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			angel := engine.PutOntoBattlefield(g, 0, "Serra Angel")
			for _, card := range order {
				engine.PutOntoBattlefield(g, 0, card)
			}
			wantPower(t, g, angel, 2, 2, "Serra Angel")
			wantKeyword(t, g, angel, model.KeywordFlying, false, "Serra Angel")
		})
	}
}

// TestRule613_6_HumilityAndOpalescence checks the two effects that apply in layers 4, 6 and 7b, in each timestamp order: Opalescence's creature
// type is there for Humility's layer 6 and 7b; Humility keeps applying to what it started with though it lost its abilities (613.6, 613.7).
func TestRule613_6_HumilityAndOpalescence(t *testing.T) {
	t.Parallel()

	t.Run("opalescence_older", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		opalescence := engine.PutOntoBattlefield(g, 0, "Opalescence")
		humility := engine.PutOntoBattlefield(g, 0, "Humility")
		other := engine.PutOntoBattlefield(g, 1, "Serra Angel")
		wantCreature(t, g, humility, true, "Humility")
		wantPower(t, g, humility, 1, 1, "Humility")
		wantPower(t, g, other, 1, 1, "Serra Angel")
		wantCreature(t, g, opalescence, false, "Opalescence")
		wantPower(t, g, opalescence, 0, 0, "Opalescence")
	})

	t.Run("humility_older", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		humility := engine.PutOntoBattlefield(g, 0, "Humility")
		opalescence := engine.PutOntoBattlefield(g, 0, "Opalescence")
		anthem := engine.PutOntoBattlefield(g, 1, "Glorious Anthem")
		other := engine.PutOntoBattlefield(g, 1, "Serra Angel")
		wantCreature(t, g, humility, true, "Humility")
		wantPower(t, g, humility, 4, 4, "Humility")
		wantPower(t, g, anthem, 3, 3, "Glorious Anthem")
		wantPower(t, g, other, 1, 1, "Serra Angel")
		wantKeyword(t, g, other, model.KeywordFlying, false, "Serra Angel")
		wantCreature(t, g, opalescence, false, "Opalescence")
	})
}

// TestRule613_8a_AnEffectDependsOnOneChangingWhatItAppliesTo checks, with two effects of layer 4, that one whose objects another's application
// changes waits for it: Biotransference's "Creatures you control are artifacts in addition to their other types" is older than Opalescence's "Each other non-Aura enchantment
// is a creature in addition to its other types", yet applies after it, so enchantments are artifacts too (613.8a, 613.8b).
func TestRule613_8a_AnEffectDependsOnOneChangingWhatItAppliesTo(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	biotransference := engine.PutOntoBattlefield(g, 0, "Biotransference")
	anthem := engine.PutOntoBattlefield(g, 0, "Glorious Anthem")
	engine.PutOntoBattlefield(g, 0, "Opalescence")
	for _, id := range []model.ObjectID{biotransference, anthem} {
		wantCreature(t, g, id, true, "an enchantment")
		if !engine.HasType(g, id, model.CardTypeArtifact) {
			t.Errorf("object %d: is not an artifact, though the effect that makes it a creature applies before the one that makes creatures artifacts", id)
		}
	}
}

// TestRule613_8a_AnEffectDependsOnAnotherThatMakesMoreOfWhatItAppliesTo checks, in layer 4, March of the Machines's "Each noncreature artifact is an artifact creature" and
// Biotransference's "Creatures you control are artifacts in addition to their other types", with a creature and an artifact on the battlefield, in each timestamp order:
// applying March makes a creature of the artifact, which Biotransference then applies to, so Biotransference depends on March and applies after it (613.8a).
// It is a chain, not a loop (613.8b): applying Biotransference changes nothing March applies to, a creature being no noncreature artifact. Both are artifact creatures either way.
func TestRule613_8a_AnEffectDependsOnAnotherThatMakesMoreOfWhatItAppliesTo(t *testing.T) {
	t.Parallel()

	for name, marchFirst := range map[string]bool{"march_first": true, "biotransference_first": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			if marchFirst {
				engine.PutCardOntoBattlefield(g, 0, marchOfTheMachines())
			}
			engine.PutOntoBattlefield(g, 0, "Biotransference")
			if !marchFirst {
				engine.PutCardOntoBattlefield(g, 0, marchOfTheMachines())
			}
			bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			trinket := engine.PutOntoBattlefield(g, 0, "Sol Ring")
			for _, id := range []model.ObjectID{bears, trinket} {
				wantCreature(t, g, id, true, "an artifact or creature")
				if !engine.HasType(g, id, model.CardTypeArtifact) {
					t.Errorf("object %d: is not an artifact", id)
				}
			}
		})
	}
}

// enchantedEvening is Enchanted Evening, which no card of the catalog is yet:
//
//	All permanents are enchantments in addition to their other types.
func enchantedEvening() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Enchanted Evening", ManaCost: model.ManaCost{Hybrid: model.HybridMana{model.HybridSymbolWU: 2}, Generic: 3},
		Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{},
				Mods:    []model.Mod{model.AddTypes{Types: model.NewTypeSet(model.CardTypeEnchantment)}},
			}},
		},
	})
}

// TestRule613_8a_AnEffectDependsOnOneThatAffectsEveryPermanent checks, in layer 4, that Opalescence's "Each other non-Aura enchantment is a creature in addition to its other types",
// though it is older, waits for Enchanted Evening's "All permanents are enchantments in addition to their other types", which affects every permanent, the two sources included:
// Sol Ring is then an enchantment as Opalescence applies, so a creature, 1/1 as its mana value is 1 (613.8a-b).
func TestRule613_8a_AnEffectDependsOnOneThatAffectsEveryPermanent(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Opalescence")
	ring := engine.PutOntoBattlefield(g, 0, "Sol Ring")
	engine.PutCardOntoBattlefield(g, 0, enchantedEvening())
	wantCreature(t, g, ring, true, "Sol Ring, an enchantment")
	wantPower(t, g, ring, 1, 1, "Sol Ring, an enchantment")
}

// fixtureCreature is a creature of the test's own with the power and toughness.
func fixtureCreature(name string, power int) *model.OracleCard {
	return model.Permanent(model.CopiableValues{Name: name, Types: model.NewTypeSet(model.CardTypeCreature), Power: power, Toughness: power})
}

// setsPowerToThatOf is an enchantment of the test's own with a static ability that applies to the creature named target: it applies the mods, then
// "<target> has base power and toughness each equal to <read>'s power", read as the layers have made it so far.
func setsPowerToThatOf(name, target, read string, mods ...model.Mod) *model.OracleCard {
	powerOf := func(v model.View, name string) int {
		for _, id := range v.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}) {
			if o := v.Object(id); o.Name == name {
				return o.Power
			}
		}
		return 0
	}
	return model.Permanent(model.CopiableValues{
		Name: name, Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Where: func(_ model.View, o model.Object) bool { return o.Name == target }}},
				Mods: append(mods, model.SetPT{PT: model.Dynamic(func(v model.View, _ model.Object) model.PT {
					p := powerOf(v, read)
					return model.PT{Power: p, Toughness: p}
				})}),
			}},
		},
	})
}

// TestRule613_8b_AnEffectDependingOnALoopMemberWaitsForIt checks, in layer 7b, a loop of two effects that set each other's reads, and an older effect that depends on
// one of them. Rook is 5/5, Pawn 1/1 and Anvil 9/9. "Pawn has base power and toughness each equal to Rook's power" (older) and "Rook has base power and toughness each equal
// to Pawn's power" depend on each other, so apply in timestamp order: Pawn becomes 5/5, then Rook 5/5. "Anvil has base power and toughness each equal to Pawn's power" is the oldest
// but depends on the first, so applies right after it, before the second: Anvil is 5/5, where timestamp order alone would have it 1/1 (613.8a-b).
// No printed card has an effect that sets power and toughness to another's, so the effects are of the test's own.
func TestRule613_8b_AnEffectDependingOnALoopMemberWaitsForIt(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutCardOntoBattlefield(g, 0, setsPowerToThatOf("Test Anvil Effect", "Test Anvil", "Test Pawn"))
	pawn := engine.PutCardOntoBattlefield(g, 0, fixtureCreature("Test Pawn", 1))
	rook := engine.PutCardOntoBattlefield(g, 0, fixtureCreature("Test Rook", 5))
	anvil := engine.PutCardOntoBattlefield(g, 0, fixtureCreature("Test Anvil", 9))
	engine.PutCardOntoBattlefield(g, 0, setsPowerToThatOf("Test Pawn Effect", "Test Pawn", "Test Rook"))
	engine.PutCardOntoBattlefield(g, 0, setsPowerToThatOf("Test Rook Effect", "Test Rook", "Test Pawn"))
	wantPower(t, g, pawn, 5, 5, "Pawn")
	wantPower(t, g, rook, 5, 5, "Rook")
	wantPower(t, g, anvil, 5, 5, "Anvil")
}

// TestRule613_8b_EveryEffectDependingOnALoopMemberWaitsForIt is the loop above with two effects older than it that depend on the first of the loop, Anvil's and Hammer's:
// neither is in the loop, so neither applies before Pawn's effect, the older of the two that are. Both are 5/5, where Hammer's effect applied first would have Hammer 1/1.
func TestRule613_8b_EveryEffectDependingOnALoopMemberWaitsForIt(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutCardOntoBattlefield(g, 0, setsPowerToThatOf("Test Anvil Effect", "Test Anvil", "Test Pawn"))
	engine.PutCardOntoBattlefield(g, 0, setsPowerToThatOf("Test Hammer Effect", "Test Hammer", "Test Pawn"))
	engine.PutCardOntoBattlefield(g, 0, fixtureCreature("Test Pawn", 1))
	engine.PutCardOntoBattlefield(g, 0, fixtureCreature("Test Rook", 5))
	anvil := engine.PutCardOntoBattlefield(g, 0, fixtureCreature("Test Anvil", 9))
	hammer := engine.PutCardOntoBattlefield(g, 0, fixtureCreature("Test Hammer", 9))
	engine.PutCardOntoBattlefield(g, 0, setsPowerToThatOf("Test Pawn Effect", "Test Pawn", "Test Rook"))
	engine.PutCardOntoBattlefield(g, 0, setsPowerToThatOf("Test Rook Effect", "Test Rook", "Test Pawn"))
	wantPower(t, g, anvil, 5, 5, "Anvil")
	wantPower(t, g, hammer, 5, 5, "Hammer")
}

// TestRule613_8a_AnEffectThatStartedInAnEarlierLayerStillDependsOnWhatItsValueReads is the same loop as the one above, with effects that each have a part in layer 6 first
// (they give their creature reach), so that each has started by layer 7b, where it applies to the same objects and exists as it did (613.6): only the power and toughness it
// reads can still change, and another effect's application changes them, so each still waits for what it depends on (613.8a-b).
func TestRule613_8a_AnEffectThatStartedInAnEarlierLayerStillDependsOnWhatItsValueReads(t *testing.T) {
	t.Parallel()

	reach := model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordReach)}
	g := mustNewGameInMainPhase(t)
	engine.PutCardOntoBattlefield(g, 0, setsPowerToThatOf("Test Anvil Effect", "Test Anvil", "Test Pawn", reach))
	pawn := engine.PutCardOntoBattlefield(g, 0, fixtureCreature("Test Pawn", 1))
	rook := engine.PutCardOntoBattlefield(g, 0, fixtureCreature("Test Rook", 5))
	anvil := engine.PutCardOntoBattlefield(g, 0, fixtureCreature("Test Anvil", 9))
	engine.PutCardOntoBattlefield(g, 0, setsPowerToThatOf("Test Pawn Effect", "Test Pawn", "Test Rook", reach))
	engine.PutCardOntoBattlefield(g, 0, setsPowerToThatOf("Test Rook Effect", "Test Rook", "Test Pawn", reach))
	wantPower(t, g, pawn, 5, 5, "Pawn")
	wantPower(t, g, rook, 5, 5, "Rook")
	wantPower(t, g, anvil, 5, 5, "Anvil")
	wantKeyword(t, g, anvil, model.KeywordReach, true, "Anvil")
}

// TestRule613_8a_AModificationThatReadsWaitsForOneThatChangesWhatItReads checks 613.4c and 613.8a: "Test Pawn gets +X/+X, where X is Test Rook's power" is older
// than Glorious Anthem, which modifies Rook's power in the same layer, so it applies after it: Rook is 6/6 and Pawn 8/8, where timestamp order alone would have Pawn 7/7.
// No printed card has an effect that gives +X/+X of another's power, so the effect is of the test's own.
func TestRule613_8a_AModificationThatReadsWaitsForOneThatChangesWhatItReads(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	pawn := engine.PutCardOntoBattlefield(g, 0, fixtureCreature("Test Pawn", 1))
	rook := engine.PutCardOntoBattlefield(g, 0, fixtureCreature("Test Rook", 5))
	engine.PutCardOntoBattlefield(g, 0, addsPowerOfThat("Test Pawn Effect", "Test Pawn", "Test Rook"))
	engine.PutOntoBattlefield(g, 0, "Glorious Anthem")
	wantPower(t, g, rook, 6, 6, "Rook")
	wantPower(t, g, pawn, 8, 8, "Pawn")
}

// addsPowerOfThat is an enchantment of the test's own with a static ability: the creature named target gets +X/+X, where X is the power of the one named read.
func addsPowerOfThat(name, target, read string) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: name, Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Where: func(_ model.View, o model.Object) bool { return o.Name == target }}},
				Mods: []model.Mod{model.ModifyPT{PT: model.Dynamic(func(v model.View, _ model.Object) model.PT {
					var x int
					for _, id := range v.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}) {
						if o := v.Object(id); o.Name == read {
							x = o.Power
						}
					}
					return model.PT{Power: x, Toughness: x}
				})}},
			}},
		},
	})
}

// putSwamps puts n Swamps onto the battlefield under the player's control.
func putSwamps(g *engine.Game, p model.PlayerID, n int) {
	for range n {
		engine.PutOntoBattlefield(g, p, "Swamp")
	}
}

// TestRule613_4a_DressDownTakesNightmaresDefinitionAndItIsZeroZero checks 604.3, 613.4a, 613.1f, 208.2a, 704.5f: Nightmare, "Nightmare's power and toughness are each equal
// to the number of Swamps you control", is 3/3 with three Swamps; Dress Down, "Creatures lose all abilities", removes its characteristic-defining ability in layer 6,
// before it would apply in 7a, so its printed * counts as 0, and the 0/0 Nightmare is put into its owner's graveyard.
func TestRule613_4a_DressDownTakesNightmaresDefinitionAndItIsZeroZero(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	putSwamps(g, 0, 3)
	nightmare := engine.PutOntoBattlefield(g, 0, "Nightmare")
	wantPT(t, g, nightmare, 3, 3)
	engine.PutOntoBattlefield(g, 1, "Dress Down")
	wantPT(t, g, nightmare, 0, 0)
	engine.PerformStateBasedActions(g)

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Nightmare"}) {
		t.Errorf("Graveyard(0) = %q, want the 0/0 Nightmare put there (704.5f)", got)
	}
}

// TestRule113_6a_NightmareCountsItsOwnersSwampsOffTheBattlefield checks 113.6a, 109.5, 108.4a: a characteristic-defining ability functions everywhere, so Nightmare in its owner's
// graveyard or hand counts the Swamps its owner controls, not another player's. Kudo, King Among Bears, "Other creatures have base power and toughness 2/2", affects
// the creatures on the battlefield only, not the Nightmare cards.
func TestRule113_6a_NightmareCountsItsOwnersSwampsOffTheBattlefield(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	putSwamps(g, 0, 3)
	putSwamps(g, 1, 1)
	engine.PutOntoBattlefield(g, 1, "Kudo, King Among Bears")
	engine.PutInGraveyard(g, 0, "Nightmare")
	inGraveyard := lastIn(g.Graveyard(0))
	inHand := engine.PutInHand(g, 0, "Nightmare")[0]

	wantPT(t, g, inGraveyard, 3, 3)
	wantPT(t, g, inHand, 3, 3)
}

// TestRule613_4a_KudoSetsTheBasePowerAndToughnessAfterNightmaresDefinition checks 613.4a, 613.4b, 613.3: Kudo, King Among Bears, then Nightmare with three Swamps:
// Nightmare's characteristic-defining ability applies in 7a, and Kudo's "base power and toughness 2/2" after it in 7b, though Kudo's timestamp is earlier, so Nightmare is a 2/2 Bear.
func TestRule613_4a_KudoSetsTheBasePowerAndToughnessAfterNightmaresDefinition(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Kudo, King Among Bears")
	putSwamps(g, 0, 3)
	nightmare := engine.PutOntoBattlefield(g, 0, "Nightmare")

	wantPT(t, g, nightmare, 2, 2)
	for _, subtype := range []string{"Bear", "Horse"} { // Bear is in addition to its other types
		if !engine.HasSubtype(g, nightmare, subtype) {
			t.Errorf("HasSubtype(g, Nightmare, %q) = false, want true", subtype)
		}
	}
}
