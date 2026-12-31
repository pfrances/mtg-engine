package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestUnificationShufflesACreatureAwayPutsASpacecraftAndDraws checks its chapters: "I — The owner of up to one target creature draws two cards, then shuffles
// that creature into their library.", "II — You may put a Spacecraft card from your hand or graveyard onto the battlefield." and "III — You and target opponent each draw two cards.".
func TestUnificationShufflesACreatureAwayPutsASpacecraftAndDraws(t *testing.T) {
	t.Parallel()

	library := slices.Repeat([]string{"Island"}, 6)
	for _, from := range [...]model.Zone{model.ZoneGraveyard, model.ZoneHand} {
		s := engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players: []engine.PlayerStart{
				{Life: 20, Hand: []string{"Unification"}, Library: engine.NewLibrary(library...)},
				{Life: 20, Library: engine.NewLibrary(library...)},
			},
			Battlefield: append(permanentsNamed("Island", "Island", "Island", "Plains", "Plains"),
				engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}),
		}
		if from == model.ZoneHand {
			s.Players[0].Hand = append(s.Players[0].Hand, "U.S.S. Prometheus, Prototype")
		} else {
			s.Players[0].Graveyard = []string{"U.S.S. Prometheus, Prototype"}
		}
		g := mustGameAt(t, s)

		mustCast(t, g, "Unification")
		mustResolveStack(t, g)

		if got := permanentsCount(g, "Grizzly Bears"); got != 0 {
			t.Errorf("%d Grizzly Bears on the battlefield after chapter I, want none", got)
		}
		if got, want := [2]int{len(g.Hand(1)), len(g.Library(1))}, [2]int{2, 5}; got != want {
			t.Errorf("player 1's cards in hand and library after chapter I = %v, want %v", got, want)
		}

		mustPassTo(t, g, 5, model.StepPrecombatMain)
		mustResolveStack(t, g)

		mustPermanentNamed(t, g, 0, "U.S.S. Prometheus, Prototype")

		mustPassTo(t, g, 7, model.StepPrecombatMain)
		before := [2]int{len(g.Library(0)), len(g.Library(1))}
		mustResolveStack(t, g)

		if got, want := [2]int{len(g.Library(0)), len(g.Library(1))}, [2]int{before[0] - 2, before[1] - 2}; got != want {
			t.Errorf("libraries after chapter III = %v, want %v", got, want)
		}
	}
}
