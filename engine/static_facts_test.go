package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// bearWhile is a test card, no catalog static reading what it does: a 2/2 creature that gets +2/+2 as long as the condition holds.
func bearWhile(name string, holds func(v model.View) bool) *model.OracleCard {
	self := model.ObjectFilter{This: true, Where: func(v model.View, _ model.Object) bool { return holds(v) }}
	return model.Permanent(model.CopiableValues{
		Name: name, Types: model.NewTypeSet(model.CardTypeCreature), Power: 2, Toughness: 2,
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: self},
			Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}},
		}}},
	})
}

// checkPower fails the test if the permanent's power isn't want.
func checkPower(t *testing.T, g *engine.Game, id model.ObjectID, want int, when string) {
	t.Helper()

	if o, _ := g.Object(id); o.Power != want {
		t.Errorf("power %s = %d, want %d", when, o.Power, want)
	}
}

// TestRule611_3a_AStaticAbilityThatReadsTheStepAppliesAsSoonAsItBegins checks 611.3a: a static ability's effect isn't locked in, so one reading the step (500.1)
// follows it.
func TestRule611_3a_AStaticAbilityThatReadsTheStepAppliesAsSoonAsItBegins(t *testing.T) {
	t.Parallel()

	card := bearWhile("Ender", func(v model.View) bool { return v.Step() == model.StepEnd })
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, card)}, startAt(model.StepPrecombatMain, engine.Permanent{Card: "Ender"}))
	bear := g.Permanents(0)[0]
	checkPower(t, g, bear, 2, "in the main phase")

	passToStep(t, g, model.StepEnd)

	checkPower(t, g, bear, 4, "in the end step")
}

// TestRule611_3a_AStaticAbilityThatReadsWhetherAttackersHaveBeenDeclaredApplies checks 611.3a for whether a declare attackers step of the turn has begun (508.1).
func TestRule611_3a_AStaticAbilityThatReadsWhetherAttackersHaveBeenDeclaredApplies(t *testing.T) {
	t.Parallel()

	card := bearWhile("Latecomer", model.View.DeclareAttackersStepBegan)
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, card)}, startAt(model.StepPrecombatMain, engine.Permanent{Card: "Latecomer"}))
	bear := g.Permanents(0)[0]
	checkPower(t, g, bear, 2, "before the declare attackers step")

	passToStep(t, g, model.StepDeclareAttackers)

	checkPower(t, g, bear, 4, "once it has begun")
}

// TestRule611_3a_AStaticAbilityThatReadsWhereTheCommanderIsAppliesAsItMoves checks 611.3a for the objects of a commander's card (903.3).
func TestRule611_3a_AStaticAbilityThatReadsWhereTheCommanderIsAppliesAsItMoves(t *testing.T) {
	t.Parallel()

	card := bearWhile("Herald", func(v model.View) bool {
		ids := v.Commanders(v.You())
		return len(ids) == 1 && v.Object(ids[0]).Zone == model.ZoneCommand
	})
	general := model.Permanent(model.CopiableValues{
		Name: "General", Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
	})
	s := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Herald"})
	for p := range s.Players {
		s.Players[p].Commanders = []engine.Commander{{Card: "General"}}
	}
	g := mustStartAt(t, engine.Config{Format: model.FormatCommander, Catalog: mustCatalog(t, card, general)}, s)
	bear := g.Permanents(0)[0]
	checkPower(t, g, bear, 4, "with the commander in the command zone")

	engine.ExilePermanent(g, g.CommandZone(0)[0])

	checkPower(t, g, bear, 2, "with the commander in exile")
}

// passToStep passes priority until the step, declaring no attackers on the way.
func passToStep(t *testing.T, g *engine.Game, step model.Step) {
	t.Helper()

	for range 10 {
		if g.Step() == step {
			return
		}
		if p, ok := engine.DeclaringPlayer(g); ok {
			if err := g.DeclareAttackers(p, nil); err != nil {
				t.Fatalf("DeclareAttackers(%d, nil) returned unexpected error: %v", p, err)
			}
			continue
		}
		passRound(t, g)
	}
	t.Fatalf("Step() = %v, want %v", g.Step(), step)
}
