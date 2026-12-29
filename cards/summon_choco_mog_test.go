package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSummonChocoMogGivesTheOtherCreaturesPlusOnePlusZero checks "I, II, III, IV — Stampede! — Other creatures you control get +1/+0 until end of turn":
// the Saga creature (715.1a) is a 3/3 that its own chapter leaves as it is.
func TestSummonChocoMogGivesTheOtherCreaturesPlusOnePlusZero(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Summon: Choco/Mog"}}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Grizzly Bears"},
		},
	})

	mustCastFromHandAndResolve(t, g)

	var bears, chocoMog engine.Object
	for _, id := range g.Permanents(0) {
		switch o, _ := g.Object(id); o.Name {
		case "Grizzly Bears":
			bears = o
		case "Summon: Choco/Mog":
			chocoMog = o
		}
	}
	if bears.Power != 3 || bears.Toughness != 2 || chocoMog.Power != 3 || chocoMog.Toughness != 3 {
		t.Errorf("Grizzly Bears, Summon: Choco/Mog = %d/%d, %d/%d, want 3/2, 3/3", bears.Power, bears.Toughness, chocoMog.Power, chocoMog.Toughness)
	}
}

// TestRule715_3a_ASagaThatEntersWithoutItsAbilitiesGetsNoLoreCounter checks 715.3a, 614.12: under Humility or Dress Down, Summon: Choco/Mog would be on the battlefield
// with no abilities, the one that has it enter with a lore counter among them.
func TestRule715_3a_ASagaThatEntersWithoutItsAbilitiesGetsNoLoreCounter(t *testing.T) {
	t.Parallel()

	for _, remover := range []string{"Humility", "Dress Down"} {
		g := mustGameAt(t, engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Summon: Choco/Mog"}}, {Life: 20}},
			Battlefield: []engine.Permanent{{Card: remover}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}},
		})

		mustCastFromHandAndResolve(t, g)

		saga := g.Permanents(0)[len(g.Permanents(0))-1]
		if got := mustObject(t, g, saga).Counters.Of(model.CounterKindLore); mustObject(t, g, saga).Name != "Summon: Choco/Mog" || got != 0 {
			t.Errorf("under %s, lore counters of %s = %d, want 0 on Summon: Choco/Mog", remover, mustObject(t, g, saga).Name, got)
		}
	}
}
