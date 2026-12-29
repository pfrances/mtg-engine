package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestAngelicSleuthInvestigatesAsAPermanentWithCountersLeaves checks "Whenever another permanent you control leaves the battlefield, if it had counters on it,
// investigate.": a Fateful Absence destroys the Bears.
func TestAngelicSleuthInvestigatesAsAPermanentWithCountersLeaves(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		counters model.Counters
		owner    model.PlayerID
		clues    int
	}{
		"with_counters":              {counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 1), clues: 2}, // Sleuth's and Fateful Absence's
		"without":                    {clues: 1},
		"an_opponents_with_counters": {counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 1), owner: 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Fateful Absence"}}, {Life: 20}},
				Battlefield: []engine.Permanent{
					{Card: "Angelic Sleuth"}, {Card: "Grizzly Bears", Owner: tc.owner, EnteredUnder: tc.owner, Counters: tc.counters}, {Card: "Plains"}, {Card: "Plains"},
				},
			})

			mustCastAt(t, g, mustPermanentNamed(t, g, tc.owner, "Grizzly Bears").ID)

			if got := countNamed(g, 0, "Clue Token"); got != tc.clues {
				t.Errorf("player 0's Clue Tokens = %d, want %d", got, tc.clues)
			}
		})
	}
}

// TestAngelicSleuthDoesntInvestigateAsItLeaves checks "another permanent".
func TestAngelicSleuthDoesntInvestigateAsItLeaves(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Fateful Absence"}}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Angelic Sleuth", Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 1)}, {Card: "Plains"}, {Card: "Plains"},
		},
	})

	mustCastAt(t, g, g.Permanents(0)[0])

	if got := countNamed(g, 0, "Clue Token"); got != 1 {
		t.Errorf("Clue Tokens = %d, want Fateful Absence's alone", got)
	}
}
