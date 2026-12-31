package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestEzriEntersAsACopyOfACreatureCardOfHersThatDiedThisTurn checks "You may have Ezri Dax enter as a copy of any creature card in your graveyard that was put there
// from the battlefield this turn, except her name is Ezri Dax, Newly Joined and she's a legendary Trill in addition to her other types.": she enters as the Hill Giant
// that died, not as the creature card that was in her graveyard before (707.2, 707.9b, 700.4).
func TestEzriEntersAsACopyOfACreatureCardOfHersThatDiedThisTurn(t *testing.T) {
	t.Parallel()

	swamp, plains := engine.Permanent{Card: "Swamp"}, engine.Permanent{Card: "Plains"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Heartless Act", "Ezri Dax, Newly Joined"}, Library: engine.NewLibrary("Swamp"), Graveyard: []string{"Grizzly Bears"}},
			{Life: 20},
		},
		Battlefield: []engine.Permanent{{Card: "Hill Giant"}, swamp, swamp, plains, plains},
	})

	mustCastAt(t, g, g.Permanents(0)[0], 0)
	mustCastFromHandAndResolve(t, g)

	permanents := g.Permanents(0)
	ezri, _ := g.Object(permanents[len(permanents)-1])
	if ezri.Name != "Ezri Dax, Newly Joined" || mustObject(t, g, ezri.ID).Power != 3 || !ezri.Supertypes.Has(model.SupertypeLegendary) ||
		!ezri.Subtypes.Has("Giant") || !ezri.Subtypes.Has("Trill") {
		t.Errorf("Ezri is %q %v %v, want a legendary Giant Trill copy of Hill Giant named Ezri Dax, Newly Joined", ezri.Name, ezri.Supertypes, ezri.Subtypes)
	}
}

// TestEzriCopiesNoCardOfAnOpponent checks "your graveyard": the Hill Giant of an opponent that died this turn leaves her as herself (108.3).
func TestEzriCopiesNoCardOfAnOpponent(t *testing.T) {
	t.Parallel()

	swamp, plains := engine.Permanent{Card: "Swamp"}, engine.Permanent{Card: "Plains"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Heartless Act", "Ezri Dax, Newly Joined"}, Library: engine.NewLibrary("Swamp")},
			{Life: 20},
		},
		Battlefield: []engine.Permanent{{Card: "Hill Giant", Owner: 1, EnteredUnder: 1}, swamp, swamp, plains, plains},
	})

	mustCastAt(t, g, g.Permanents(1)[0], 0)
	mustCastFromHandAndResolve(t, g)

	permanents := g.Permanents(0)
	if ezri, _ := g.Object(permanents[len(permanents)-1]); ezri.Subtypes.Has("Giant") {
		t.Errorf("Ezri is %q %v, want no copy of the opponent's Hill Giant", ezri.Name, ezri.Subtypes)
	}
	if got := names(g, g.Graveyard(1)); !slices.Equal(got, []string{"Hill Giant"}) {
		t.Errorf("Graveyard(1) = %q, want the Hill Giant that died", got)
	}
}
