package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestChaosWarpShufflesAPermanentIntoItsOwnersLibraryAndPutsAPermanentCardBack checks "The owner of target permanent shuffles it into their library, then reveals
// the top card of their library. If it's a permanent card, they put it onto the battlefield.": their library empty, the card comes back, under its owner.
func TestChaosWarpShufflesAPermanentIntoItsOwnersLibraryAndPutsAPermanentCardBack(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		target engine.Permanent
		owner  model.PlayerID
	}{
		{name: "an opponent's", target: engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1, Tapped: true}, owner: 1},
		{name: "one you took from an opponent", target: engine.Permanent{Card: "Grizzly Bears", Owner: 1, Tapped: true}, owner: 1},
		{name: "yours", target: engine.Permanent{Card: "Grizzly Bears", Tapped: true}},
	} {
		s := spellStart("Chaos Warp", []string{"Mountain", "Mountain", "Mountain"}, test.target)
		s.Players[0].Library = engine.Library{}
		g := mustGameAt(t, s)

		mustCastAt(t, g, g.Permanents(test.target.EnteredUnder)[len(g.Permanents(test.target.EnteredUnder))-1])

		if o := mustPermanentNamed(t, g, test.owner, "Grizzly Bears"); o.Tapped {
			t.Errorf("%s: Grizzly Bears is still tapped, want a new object (400.7)", test.name)
		}
	}
}

// TestChaosWarpLeavesANonpermanentCardOnTop checks "If it's a permanent card": the Lightning Bolt revealed stays, the token shuffled in being no card (108.2b).
func TestChaosWarpLeavesANonpermanentCardOnTop(t *testing.T) {
	t.Parallel()

	s := spellStart("Chaos Warp", []string{"Mountain", "Mountain", "Mountain"}, engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1, Token: true})
	s.Players[1].Library = engine.NewLibrary("Lightning Bolt")
	g := mustGameAt(t, s)

	mustCastAt(t, g, g.Permanents(1)[0])

	if got := names(g, g.Library(1)); !slices.Equal(got, []string{"Lightning Bolt"}) {
		t.Errorf("Library(1) = %q, want Lightning Bolt", got)
	}
	if got := len(g.Permanents(1)); got != 0 {
		t.Errorf("player 1 has %d permanents, want none", got)
	}
}

// TestChaosWarpRevealsTheTopCardAndNotATokenShuffledIn checks that the token, in the library until state-based actions (704.5d), is no card there (108.2b),
// wherever the shuffle puts it: the Grizzly Bears under or over it always enters.
func TestChaosWarpRevealsTheTopCardAndNotATokenShuffledIn(t *testing.T) {
	t.Parallel()

	for seed := range uint64(8) {
		s := spellStart("Chaos Warp", []string{"Mountain", "Mountain", "Mountain"}, engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1, Token: true})
		s.Players[1].Library = engine.NewLibrary("Grizzly Bears")
		g := mustGameConfiguredAt(t, engine.Config{Format: model.FormatNoCommander, Seed: seed}, s)

		mustCastAt(t, g, g.Permanents(1)[0])

		if got := countNamed(g, 1, "Grizzly Bears"); got != 1 {
			t.Errorf("seed %d: %d Grizzly Bears on the battlefield, want 1", seed, got)
		}
	}
}

// TestChaosWarpShufflesTheLibrary checks "shuffles it into their library": the warped card doesn't stay on top, so another card comes under some seeds.
func TestChaosWarpShufflesTheLibrary(t *testing.T) {
	t.Parallel()

	others := 0
	for seed := range uint64(8) {
		s := spellStart("Chaos Warp", []string{"Mountain", "Mountain", "Mountain"}, opponents("Grizzly Bears")...)
		s.Players[1].Library = engine.NewLibrary("Hill Giant", "Hill Giant", "Hill Giant")
		g := mustGameConfiguredAt(t, engine.Config{Format: model.FormatNoCommander, Seed: seed}, s)

		mustCastAt(t, g, g.Permanents(1)[0])

		others += countNamed(g, 1, "Hill Giant")
	}
	if others == 0 {
		t.Error("Grizzly Bears came back under each of the seeds, want the library shuffled")
	}
}
