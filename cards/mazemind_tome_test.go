package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestMazemindTomeIsExiledForFourLifeAtItsFourthPageCounter checks "{T}, Put a page counter on this artifact: Scry 1.", "{2}, {T}, Put a page counter on this
// artifact: Draw a card." and "When there are four or more page counters on this artifact, exile it. If you do, you gain 4 life." (603.8).
func TestMazemindTomeIsExiledForFourLifeAtItsFourthPageCounter(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		ability int
		pages   int
		life    int
		exile   []string
		cards   int
	}{
		{name: "scry_to_the_third", ability: 0, pages: 2, life: 20},
		{name: "scry_to_the_fourth", ability: 0, pages: 3, life: 24, exile: []string{"Mazemind Tome"}},
		{name: "draw_to_the_third", ability: 1, pages: 2, life: 20, cards: 1},
		{name: "draw_to_the_fourth", ability: 1, pages: 3, life: 24, exile: []string{"Mazemind Tome"}, cards: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			tome := engine.Permanent{Card: "Mazemind Tome", Counters: model.CountersOf(model.CounterKindPage, tc.pages)}
			g := mustGameAt(t, mainPhase(nil, append(lands("Island", 2), tome)...))

			mustActivateAndResolve(t, g, "Mazemind Tome", tc.ability)

			if got := lifeOfEach(g)[0]; got != tc.life {
				t.Errorf("life = %d, want %d", got, tc.life)
			}
			if got := names(g, g.Exile()); !slices.Equal(got, tc.exile) {
				t.Errorf("Exile() = %q, want %q", got, tc.exile)
			}
			if got := handSize(g); got != tc.cards {
				t.Errorf("hand = %d cards, want %d", got, tc.cards)
			}
		})
	}
}

// TestMazemindTomeCantActivateTapped checks the {T} in both costs.
func TestMazemindTomeCantActivateTapped(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, append(lands("Island", 2), engine.Permanent{Card: "Mazemind Tome", Tapped: true})...))

	assertCantActivate(t, g, "Mazemind Tome", 0, engine.CastChoices{})
	assertCantActivate(t, g, "Mazemind Tome", 1, engine.CastChoices{})
}

// TestMazemindTomeWithFivePageCountersIsExiled checks "four or more".
func TestMazemindTomeWithFivePageCountersIsExiled(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, engine.Permanent{Card: "Mazemind Tome", Counters: model.CountersOf(model.CounterKindPage, 5)}))

	mustResolveStack(t, g)

	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Mazemind Tome"}) {
		t.Errorf("Exile() = %q, want Mazemind Tome", got)
	}
}

// TestMazemindTomeDestroyedBeforeItsExileGainsNoLife checks "If you do" (118.12): Beast Within destroys it with its state trigger on the stack.
func TestMazemindTomeDestroyedBeforeItsExileGainsNoLife(t *testing.T) {
	t.Parallel()

	tome := engine.Permanent{Card: "Mazemind Tome", Counters: model.CountersOf(model.CounterKindPage, 3)}
	g := mustGameAt(t, mainPhase([]string{"Beast Within"}, append(forests(3), tome)...))
	id := mustPermanentNamed(t, g, 0, "Mazemind Tome").ID
	mustActivate(t, g, "Mazemind Tome", 0, engine.CastChoices{})

	mustCast(t, g, "Beast Within", model.TargetObject(id))
	mustResolveStack(t, g)

	if got := lifeOfEach(g)[0]; got != 20 {
		t.Errorf("life = %d, want 20", got)
	}
}
