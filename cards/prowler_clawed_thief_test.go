package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestProwlerConnivesAsAnotherVillainYouControlEnters checks "Whenever another Villain you control enters, Prowler connives.": Kang is another Villain.
func TestProwlerConnivesAsAnotherVillainYouControlEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Kang, Temporal Tyrant"}, Library: engine.NewLibrary("Grizzly Bears")}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Prowler, Clawed Thief"}, {Card: "Island"}, {Card: "Swamp"}, {Card: "Island"}, {Card: "Island"},
		},
	})

	mustCastFromHandAndResolve(t, g)

	if got := mustPermanentNamed(t, g, 0, "Prowler, Clawed Thief").Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("+1/+1 counters on Prowler = %d, want 1", got)
	}
}

// TestProwlerDoesntConniveAsItEntersOrAnotherCreatureOrAnOpponentsVillainDoes checks "another Villain you control".
func TestProwlerDoesntConniveAsItEntersOrAnotherCreatureOrAnOpponentsVillainDoes(t *testing.T) {
	t.Parallel()

	lands := []engine.Permanent{{Card: "Island"}, {Card: "Swamp"}, {Card: "Forest"}, {Card: "Island"}}
	opponents := []engine.Permanent{
		{Card: "Island", Owner: 1, EnteredUnder: 1}, {Card: "Swamp", Owner: 1, EnteredUnder: 1},
		{Card: "Forest", Owner: 1, EnteredUnder: 1}, {Card: "Island", Owner: 1, EnteredUnder: 1},
	}
	prowler := engine.Permanent{Card: "Prowler, Clawed Thief"}
	for name, tc := range map[string]struct {
		card        string
		caster      model.PlayerID
		battlefield []engine.Permanent
	}{
		"itself":               {card: "Prowler, Clawed Thief", battlefield: lands},
		"a_creature":           {card: "Grizzly Bears", battlefield: append(slices.Clone(lands), prowler)},
		"an_opponents_villain": {card: "Kang, Temporal Tyrant", caster: 1, battlefield: append(slices.Clone(opponents), prowler)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := engine.Start{
				Turn: 3, Active: tc.caster, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Hill Giant")}, {Life: 20}},
				Battlefield: tc.battlefield,
			}
			s.Players[tc.caster].Hand = []string{tc.card}
			g := mustGameAt(t, s)

			if err := g.CastSpell(tc.caster, g.Hand(tc.caster)[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell(%d, %s) returned unexpected error: %v", tc.caster, tc.card, err)
			}
			mustResolveStack(t, g)

			if got := g.Library(0); len(got) != 1 {
				t.Errorf("Library(0) = %q, want the card still there", names(g, got))
			}
		})
	}
}
