package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestConquestMissionCreatesABorgForEachNontokenArtifactAndTwoFromTheSixthQuestCounter checks "Whenever a nontoken artifact you control enters, put a quest counter on this
// enchantment. Create a 1/1 colorless Borg artifact creature token. If this enchantment has six or more quest counters on it, create two of those tokens instead.".
func TestConquestMissionCreatesABorgForEachNontokenArtifactAndTwoFromTheSixthQuestCounter(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		before, want int
	}{
		{name: "the first counter", before: 0, want: 1},
		{name: "the fifth counter", before: 4, want: 1},
		{name: "the sixth counter", before: 5, want: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Howling Mine"}}, {Life: 20}},
				Battlefield: append(permanentsNamed("Island", "Island"), engine.Permanent{Card: "Conquest Mission", Counters: model.CountersOf(model.CounterKindQuest, tc.before)}),
			})

			mustCast(t, g, "Howling Mine")
			mustResolveStack(t, g)

			if got := permanentsCount(g, "Borg Token"); got != tc.want {
				t.Errorf("Borg tokens = %d, want %d", got, tc.want)
			}
			if got := mustPermanentNamed(t, g, 0, "Conquest Mission").Counters.Of(model.CounterKindQuest); got != tc.before+1 {
				t.Errorf("quest counters = %d, want %d", got, tc.before+1)
			}
		})
	}
}

// TestConquestMissionIgnoresAnOpponentsArtifact checks "a nontoken artifact you control".
func TestConquestMissionIgnoresAnOpponentsArtifact(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Active: 1, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20, Hand: []string{"Howling Mine"}}},
		Battlefield: []engine.Permanent{
			{Card: "Conquest Mission"},
			{Card: "Forest", Owner: 1, EnteredUnder: 1}, {Card: "Forest", Owner: 1, EnteredUnder: 1},
		},
	})

	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(1, Howling Mine) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := permanentsCount(g, "Borg Token"); got != 0 {
		t.Errorf("Borg tokens = %d, want 0", got)
	}
}
