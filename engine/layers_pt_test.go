package engine_test

// Static abilities that modify characteristics in several layers: types (613.1d), abilities (613.1f), and power and toughness (613.4).

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func wantPower(t *testing.T, g *engine.Game, id engine.ObjectID, power, toughness int, what string) {
	t.Helper()
	if p, tt := g.Power(id), g.Toughness(id); p != power || tt != toughness {
		t.Errorf("%s: power and toughness %d/%d, want %d/%d", what, p, tt, power, toughness)
	}
}

func wantCreature(t *testing.T, g *engine.Game, id engine.ObjectID, want bool, what string) {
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
			wantKeyword(t, g, angel, engine.KeywordFlying, false, "Serra Angel")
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
		wantKeyword(t, g, other, engine.KeywordFlying, false, "Serra Angel")
		wantCreature(t, g, opalescence, false, "Opalescence")
	})
}

// TestRule613_8a_AnEffectDependsOnOneChangingWhatItAppliesTo checks, with two effects of layer 4, that one whose objects another's application
// changes waits for it: "Creatures are artifacts in addition to their other types" is older than "Enchantments are creatures in addition",
// yet applies after it, so enchantments are artifacts too (613.8a, 613.8b).
func TestRule613_8a_AnEffectDependsOnOneChangingWhatItAppliesTo(t *testing.T) {
	t.Parallel()

	artifacts := model.Permanent(model.CopiableValues{
		Name: "Test Rust", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Statics: model.Statics{Layered: []model.LayeredEffect{{
			Objects: func(_ model.View, o model.Object) bool {
				return o.Zone == model.ZoneBattlefield && o.Types.Has(model.CardTypeCreature)
			},
			Mods: []model.Mod{model.AddTypes{Types: model.NewTypeSet(model.CardTypeArtifact)}},
		}}},
	})
	creatures := model.Permanent(model.CopiableValues{
		Name: "Test Animation", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Statics: model.Statics{Layered: []model.LayeredEffect{{
			Objects: func(_ model.View, o model.Object) bool {
				return o.Zone == model.ZoneBattlefield && o.Types.Has(model.CardTypeEnchantment)
			},
			Mods: []model.Mod{model.AddTypes{Types: model.NewTypeSet(model.CardTypeCreature)}},
		}}},
	})

	g := mustNewGameInMainPhase(t)
	rust := engine.PutCardOntoBattlefield(g, 0, artifacts)
	animation := engine.PutCardOntoBattlefield(g, 0, creatures)
	for _, id := range []engine.ObjectID{rust, animation} {
		wantCreature(t, g, id, true, "an enchantment")
		if !engine.HasType(g, id, model.CardTypeArtifact) {
			t.Errorf("object %d: is not an artifact, though the effect that makes it a creature applies before the one that makes creatures artifacts", id)
		}
	}
}

// TestRule613_8b_ADependencyLoopAppliesInTimestampOrder checks that two effects of layer 4 that each change what the other applies to,
// "Creatures are artifacts" and "Artifacts are creatures" with a creature and an artifact on the battlefield, still apply, in timestamp order (613.8b).
func TestRule613_8b_ADependencyLoopAppliesInTimestampOrder(t *testing.T) {
	t.Parallel()

	makes := func(name string, from, to model.CardType) *model.OracleCard {
		return model.Permanent(model.CopiableValues{
			Name: name, Types: model.NewTypeSet(model.CardTypeEnchantment),
			Statics: model.Statics{Layered: []model.LayeredEffect{{
				Objects: func(_ model.View, o model.Object) bool { return o.Zone == model.ZoneBattlefield && o.Types.Has(from) },
				Mods:    []model.Mod{model.AddTypes{Types: model.NewTypeSet(to)}},
			}}},
		})
	}
	g := mustNewGameInMainPhase(t)
	engine.PutCardOntoBattlefield(g, 0, makes("Test Loop One", model.CardTypeCreature, model.CardTypeArtifact))
	engine.PutCardOntoBattlefield(g, 0, makes("Test Loop Two", model.CardTypeArtifact, model.CardTypeCreature))
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	trinket := engine.PutCardOntoBattlefield(g, 0, model.Permanent(model.CopiableValues{Name: "Test Trinket", Types: model.NewTypeSet(model.CardTypeArtifact)}))
	for _, id := range []engine.ObjectID{bears, trinket} {
		wantCreature(t, g, id, true, "an artifact or creature")
		if !engine.HasType(g, id, model.CardTypeArtifact) {
			t.Errorf("object %d: is not an artifact", id)
		}
	}
}

// TestRule613_8b_AnEffectDependingOnALoopMemberWaitsForIt checks, in layer 7b, a loop of two effects that set each other's reads, and an older effect that depends on
// one of them. Rook is 5/5, Pawn 1/1 and Anvil 9/9. "Pawn has base power and toughness each equal to Rook's power" (older) and "Rook has base power and toughness each equal
// to Pawn's power" depend on each other, so apply in timestamp order: Pawn becomes 5/5, then Rook 5/5. "Anvil has base power and toughness each equal to Pawn's power" is the oldest
// but depends on the first, so applies right after it, before the second: Anvil is 5/5, where timestamp order alone would have it 1/1 (613.8a-b).
func TestRule613_8b_AnEffectDependingOnALoopMemberWaitsForIt(t *testing.T) {
	t.Parallel()

	creature := func(name string, power int) *model.OracleCard {
		return model.Permanent(model.CopiableValues{Name: name, Types: model.NewTypeSet(model.CardTypeCreature), Power: power, Toughness: power})
	}
	powerOf := func(v model.View, name string) int {
		for _, id := range v.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}) {
			if o := v.Object(id); o.Name == name {
				return o.Power
			}
		}
		return 0
	}
	// "<target> has base power and toughness each equal to <read>'s power."
	copies := func(name, target, read string) *model.OracleCard {
		return model.Permanent(model.CopiableValues{
			Name: name, Types: model.NewTypeSet(model.CardTypeEnchantment),
			Statics: model.Statics{Layered: []model.LayeredEffect{{
				Objects: func(_ model.View, o model.Object) bool { return o.Zone == model.ZoneBattlefield && o.Name == target },
				Mods: []model.Mod{model.SetPT{PT: model.Dynamic(func(v model.View, _ model.Object) model.PT {
					p := powerOf(v, read)
					return model.PT{Power: p, Toughness: p}
				})}},
			}}},
		})
	}

	g := mustNewGameInMainPhase(t)
	engine.PutCardOntoBattlefield(g, 0, copies("Test Anvil Effect", "Test Anvil", "Test Pawn"))
	pawn := engine.PutCardOntoBattlefield(g, 0, creature("Test Pawn", 1))
	rook := engine.PutCardOntoBattlefield(g, 0, creature("Test Rook", 5))
	anvil := engine.PutCardOntoBattlefield(g, 0, creature("Test Anvil", 9))
	engine.PutCardOntoBattlefield(g, 0, copies("Test Pawn Effect", "Test Pawn", "Test Rook"))
	engine.PutCardOntoBattlefield(g, 0, copies("Test Rook Effect", "Test Rook", "Test Pawn"))
	wantPower(t, g, pawn, 5, 5, "Pawn")
	wantPower(t, g, rook, 5, 5, "Rook")
	wantPower(t, g, anvil, 5, 5, "Anvil")
}
