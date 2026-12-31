package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestThopterFabricatorCreatesAThopterAsItsControllerDrawsTheirSecondCard checks "Whenever you draw your second card each turn".
func TestThopterFabricatorCreatesAThopterAsItsControllerDrawsTheirSecondCard(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		drawer model.PlayerID
		spells int
		want   int
	}{{drawer: 0, spells: 1, want: 0}, {drawer: 0, spells: 2, want: 1}, {drawer: 0, spells: 3, want: 1}, {drawer: 1, spells: 2, want: 0}} {
		s := mainPhase(nil, permanentsNamed("Thopter Fabricator")...)
		s.Active = test.drawer
		s.Players[test.drawer].Hand = slices.Repeat([]string{"Opt"}, test.spells)
		s.Players[test.drawer].Library = engine.NewLibrary(slices.Repeat([]string{"Forest"}, 4)...)
		s.Battlefield = append(s.Battlefield, slices.Repeat([]engine.Permanent{{Card: "Island", Owner: test.drawer, EnteredUnder: test.drawer}}, test.spells)...)
		g := mustGameAt(t, s)
		for range test.spells {
			opt := g.Hand(test.drawer)[slices.Index(names(g, g.Hand(test.drawer)), "Opt")]
			if err := g.CastSpell(test.drawer, opt, engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell(%d, Opt) returned unexpected error: %v", test.drawer, err)
			}
			mustResolveStack(t, g)
		}

		if got := permanentsCount(g, "Thopter Token"); got != test.want {
			t.Errorf("player %d draws %d cards: %d Thopters, want %d", test.drawer, test.spells, got, test.want)
		}
	}
}

// TestThopterFabricatorIsNotCrewedByOnePower checks "Crew 2".
func TestThopterFabricatorIsNotCrewedByOnePower(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Thopter Fabricator", "Llanowar Elves")...))

	assertCantActivate(t, g, "Thopter Fabricator", 1, engine.CastChoices{Paid: []model.ObjectID{g.Permanents(0)[1]}})
}
