package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestBattleOfWolf359ShrinksNonartifactCreaturesByYourArtifactCreatures(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Battle of Wolf 359"}}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp"},
			{Card: "Command Subadjunct"}, {Card: "Hill Giant", Owner: 1, EnteredUnder: 1}, {Card: "Command Subadjunct", Owner: 1, EnteredUnder: 1},
		},
	})
	mustCastFromHandAndResolve(t, g)

	for id, want := range map[model.ObjectID][2]int{g.Permanents(0)[5]: {2, 1}, g.Permanents(1)[0]: {2, 2}, g.Permanents(1)[1]: {2, 1}} {
		if o, _ := g.Object(id); o.Power != want[0] || o.Toughness != want[1] {
			t.Errorf("%s of player %d is %d/%d, want %d/%d", o.Name, o.Controller, o.Power, o.Toughness, want[0], want[1])
		}
	}
}
