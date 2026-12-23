package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestHistoryOfBenaliaCreatesAKnightWithVigilanceAsItEnters checks chapter I, "Create a 2/2 white Knight creature token with vigilance".
func TestHistoryOfBenaliaCreatesAKnightWithVigilanceAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"History of Benalia"}}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"},
		},
	})

	mustCastFromHandAndResolve(t, g)
	mustResolveStack(t, g)

	knight, ok := g.Object(g.Permanents(0)[len(g.Permanents(0))-1])
	if !ok || knight.Name != "Knight Token" || knight.Power != 2 || knight.Toughness != 2 || !knight.Keywords.Has(model.KeywordVigilance) {
		t.Errorf("Permanents(0) ends with %+v, want a 2/2 Knight token with vigilance", knight)
	}
}
