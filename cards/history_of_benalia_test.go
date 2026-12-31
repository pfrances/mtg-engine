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

// TestHistoryOfBenaliaGivesTheKnightsPlusTwoPlusOneAtItsLastChapter checks chapter III, "Knights you control get +2/+1 until end of turn", over three of its
// controller's turns.
func TestHistoryOfBenaliaGivesTheKnightsPlusTwoPlusOneAtItsLastChapter(t *testing.T) {
	t.Parallel()

	islands := []string{"Island", "Island", "Island", "Island"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"History of Benalia"}, Library: engine.NewLibrary(islands...)}, {Life: 20, Library: engine.NewLibrary(islands...)}},
		Battlefield: []engine.Permanent{
			{Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Grizzly Bears"},
		},
	})

	mustCastFromHandAndResolve(t, g)
	for _, turn := range []int{5, 7} {
		mustPassTo(t, g, turn, model.StepPrecombatMain)
		mustResolveStack(t, g)
	}

	wantSizes := func(knight, bears [2]int) {
		t.Helper()

		for _, id := range g.Permanents(0) {
			o, _ := g.Object(id)
			want := map[string][2]int{"Knight Token": knight, "Grizzly Bears": bears}
			if size, ok := want[o.Name]; ok && (o.Power != size[0] || o.Toughness != size[1]) {
				t.Errorf("%s = %d/%d on turn %d, want %d/%d", o.Name, o.Power, o.Toughness, g.Turn(), size[0], size[1])
			}
		}
	}
	wantSizes([2]int{4, 3}, [2]int{2, 2})
	mustPassTo(t, g, 8, model.StepUpkeep)
	wantSizes([2]int{2, 2}, [2]int{2, 2})
}
