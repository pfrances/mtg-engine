package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestPolymorphsPutAsManyCreatureCardsAsCreaturesExiled checks "Exile all creatures you control", then "reveal cards from the top of your library until you reveal that
// many creature cards, put all creature cards revealed this way onto the battlefield, then shuffle the rest of the revealed cards into your library", Mass Polymorph
// at once and Synthetic Destiny at the next end step: tokens exiled count, opponents' creatures stay, and a library short of creature cards gives all it has.
func TestPolymorphsPutAsManyCreatureCardsAsCreaturesExiled(t *testing.T) {
	t.Parallel()

	library := []string{"Grizzly Bears", "Forest", "Hill Giant", "Island", "Serra Angel"} // from the bottom up
	for _, spell := range []struct {
		name  string
		lands int
		step  model.Step
	}{
		{name: "Mass Polymorph", lands: 6, step: model.StepPrecombatMain},
		{name: "Synthetic Destiny", lands: 6, step: model.StepEnd},
	} {
		for _, tc := range []struct {
			name             string
			mine             []engine.Permanent
			entered, library []string
		}{
			{name: "no_creature", library: []string{"Forest", "Grizzly Bears", "Hill Giant", "Island", "Serra Angel"}},
			{
				name:    "a_card_and_a_token",
				mine:    []engine.Permanent{{Card: "Typhoid Rats"}, {Card: "Llanowar Elves", Token: true}},
				entered: []string{"Hill Giant", "Serra Angel"},
				library: []string{"Forest", "Grizzly Bears", "Island"},
			},
			{
				name:    "more_than_the_creature_cards_left",
				mine:    permanentsNamed("Typhoid Rats", "Typhoid Rats", "Typhoid Rats", "Typhoid Rats"),
				entered: []string{"Grizzly Bears", "Hill Giant", "Serra Angel"},
				library: []string{"Forest", "Island"},
			},
		} {
			t.Run(spell.name+"/"+tc.name, func(t *testing.T) {
				t.Parallel()

				battlefield := append(lands("Island", spell.lands), append(tc.mine, opponents("Boggart Brute")...)...)
				s := mainPhase([]string{spell.name}, battlefield...)
				s.Players[0].Library = engine.NewLibrary(library...)
				g := mustGameAt(t, s)

				mustCastAndResolve(t, g, spell.name)
				mustPassTo(t, g, 3, spell.step)
				mustResolveStack(t, g)

				entered := slices.DeleteFunc(names(g, g.Permanents(0)), func(n string) bool { return n == "Island" })
				slices.Sort(entered)
				if !slices.Equal(entered, tc.entered) {
					t.Errorf("player 0 has %q beside the lands, want %q", entered, tc.entered)
				}
				left := names(g, g.Library(0))
				slices.Sort(left)
				if !slices.Equal(left, tc.library) {
					t.Errorf("Library(0) holds %q, want %q", left, tc.library)
				}
				if got := names(g, g.Permanents(1)); !slices.Equal(got, []string{"Boggart Brute"}) {
					t.Errorf("player 1 controls %q, want Boggart Brute", got)
				}
			})
		}
	}
}

// TestSyntheticDestinyWaitsForTheNextEndStep checks "At the beginning of the next end step": nothing is revealed as the spell resolves.
func TestSyntheticDestinyWaitsForTheNextEndStep(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Synthetic Destiny"}, append(lands("Island", 6), permanentsNamed("Grizzly Bears")...)...))

	mustCastAndResolve(t, g, "Synthetic Destiny")

	if got := len(g.Permanents(0)); got != 6 {
		t.Errorf("player 0 controls %q as the spell has resolved, want the six Islands alone", names(g, g.Permanents(0)))
	}
}

// TestMassPolymorphShufflesTheLibrary checks "then shuffle the rest of the revealed cards into your library", even with nothing revealed (701.24d).
func TestMassPolymorphShufflesTheLibrary(t *testing.T) {
	t.Parallel()

	library := []string{"Plains", "Island", "Swamp", "Mountain", "Forest"}
	shuffled := 0
	for seed := range uint64(8) {
		s := mainPhase([]string{"Mass Polymorph"}, lands("Island", 6)...)
		s.Players[0].Library = engine.NewLibrary(library...)
		g := mustGameConfiguredAt(t, engine.Config{Format: model.FormatNoCommander, Seed: seed}, s)

		mustCastAndResolve(t, g, "Mass Polymorph")

		if !slices.Equal(names(g, g.Library(0)), library) {
			shuffled++
		}
	}
	if shuffled == 0 {
		t.Error("the library kept its order under each of the seeds, want it shuffled")
	}
}

// TestMassPolymorphPutsTheCreatureCardsOntoTheBattlefieldAtOnce checks "Put all creature cards revealed this way onto the battlefield": each of two Lunarch Veterans
// sees the other enter.
func TestMassPolymorphPutsTheCreatureCardsOntoTheBattlefieldAtOnce(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Mass Polymorph"}, append(lands("Island", 6), permanentsNamed("Typhoid Rats", "Typhoid Rats")...)...)
	s.Players[0].Library = engine.NewLibrary("Lunarch Veteran", "Lunarch Veteran")
	g := mustGameAt(t, s)

	mustCastAndResolve(t, g, "Mass Polymorph")

	if got := mustPlayer(t, g, 0).Life; got != 22 {
		t.Errorf("Player(0).Life = %d, want 22", got)
	}
}
