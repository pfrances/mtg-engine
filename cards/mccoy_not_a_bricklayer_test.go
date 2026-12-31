package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestMcCoyPutsACounterOnEachCreatureYouControlAsADoctorEnters checks "Whenever McCoy or another Doctor you control enters, put a +1/+1 counter on each creature you control.
// Creatures you control with counters on them have lifelink.": McCoy, then another Doctor, and no other creature.
func TestMcCoyPutsACounterOnEachCreatureYouControlAsADoctorEnters(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		card     string
		counters int
	}{
		{card: "McCoy, Not a Bricklayer", counters: 1},
		{card: "Dr. Pulaski, Cynical Clinician", counters: 1},
		{card: "Grizzly Bears", counters: 0},
	} {
		t.Run(test.card, func(t *testing.T) {
			t.Parallel()

			s := engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{{Life: 20, Hand: []string{test.card}}, {Life: 20}},
				Battlefield: []engine.Permanent{
					{Card: "Forest"}, {Card: "Forest"}, {Card: "Forest"}, {Card: "Plains"}, {Card: "Plains"},
					{Card: "Hill Giant"}, {Card: "Craw Giant", Owner: 1, EnteredUnder: 1},
				},
			}
			if test.card != "McCoy, Not a Bricklayer" {
				s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "McCoy, Not a Bricklayer"})
			}
			g := mustGameAt(t, s)

			mustCastFromHandAndResolve(t, g)

			giant := mustPermanentNamed(t, g, 0, "Hill Giant")
			if got := giant.Counters.Of(model.CounterKindPlusOnePlusOne); got != test.counters {
				t.Errorf("Hill Giant has %d +1/+1 counters, want %d", got, test.counters)
			}
			if got, want := giant.Keywords.Has(model.KeywordLifelink), test.counters > 0; got != want {
				t.Errorf("Hill Giant has lifelink = %t, want %t", got, want)
			}
			if got := mustPermanentNamed(t, g, 1, "Craw Giant"); !got.Counters.IsZero() {
				t.Errorf("Craw Giant has counters %v, want none", got.Counters)
			}
		})
	}
}

// TestMcCoyGivesNoLifelinkToAnOpponentsCreature checks "Creatures you control with counters on them have lifelink.".
func TestMcCoyGivesNoLifelinkToAnOpponentsCreature(t *testing.T) {
	t.Parallel()

	countered := model.CountersOf(model.CounterKindCharge, 1)
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "McCoy, Not a Bricklayer"}, {Card: "Hill Giant", Counters: countered},
			{Card: "Craw Giant", Owner: 1, EnteredUnder: 1, Counters: countered},
		},
	})

	if !mustPermanentNamed(t, g, 0, "Hill Giant").Keywords.Has(model.KeywordLifelink) {
		t.Error("Hill Giant has no lifelink, want it from its charge counter")
	}
	if mustPermanentNamed(t, g, 1, "Craw Giant").Keywords.Has(model.KeywordLifelink) {
		t.Error("Craw Giant has lifelink, want none")
	}
}

// TestMcCoyCountsItselfWhenNoDoctor checks "Whenever McCoy or another Doctor you control enters": The Borg Queen assimilates McCoy, who enters as a Borg and no Doctor.
func TestMcCoyCountsItselfWhenNoDoctor(t *testing.T) {
	t.Parallel()

	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"The Borg Queen"}}, {Life: 20, Library: engine.NewLibrary("Island", "McCoy, Not a Bricklayer")}},
		Battlefield: []engine.Permanent{
			{Card: "Plains"}, {Card: "Island"}, {Card: "Swamp"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"},
			{Card: "Hill Giant"},
		},
	}
	g := mustGameAt(t, s)

	mustCastFromHandAndResolve(t, g)

	if got := mustPermanentNamed(t, g, 0, "Hill Giant").Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("Hill Giant has %d +1/+1 counters, want 1", got)
	}
}
