package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTheBorgQueenAssimilatesAsItEntersOrAttacks checks "Whenever The Borg Queen enters or attacks, target opponent exiles cards from the top of their library until they exile
// a creature card. Assimilate that card. They put the rest on the bottom in a random order." (701.72b). The assimilated creature enters with its +1/+1 counter,
// which Vorinclex doubles (122.6), and is a Borg artifact creature, which The Borg Queen's "Artifact creatures you control get +2/+2." raises,
// unlike Hill Giant, no artifact.
func TestTheBorgQueenAssimilatesAsItEntersOrAttacks(t *testing.T) {
	t.Parallel()

	lands := []string{"Plains", "Island", "Swamp", "Plains", "Plains", "Plains", "Plains", "Hill Giant"}
	for _, tc := range []struct {
		name        string
		hand        []string
		battlefield []string
		collect     func(*testing.T, *engine.Game) // has the ability trigger, and resolves it
		wantPower   int
		wantCounter int
	}{
		{name: "enters", hand: []string{"The Borg Queen"}, battlefield: lands, collect: mustCastFromHandAndResolve, wantPower: 5, wantCounter: 1},
		{name: "attacks", battlefield: []string{"The Borg Queen", "Hill Giant"}, collect: mustAttackWithFirstAndResolve, wantPower: 5, wantCounter: 1},
		{
			name: "counter_doubled", battlefield: []string{"The Borg Queen", "Hill Giant", "Vorinclex, Monstrous Raider"},
			collect: mustAttackWithFirstAndResolve, wantPower: 6, wantCounter: 2,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			start := engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players: []engine.PlayerStart{
					{Life: 20, Hand: tc.hand},
					{Life: 20, Library: engine.NewLibrary("Island", "Grizzly Bears", "Forest", "Opt")},
				},
			}
			for _, card := range tc.battlefield {
				start.Battlefield = append(start.Battlefield, engine.Permanent{Card: card})
			}
			g := mustGameAt(t, start)

			tc.collect(t, g)

			permanents := g.Permanents(0)
			bears, _ := g.Object(permanents[len(permanents)-1])
			if got := mustObject(t, g, bears.ID).Name; got != "Grizzly Bears" {
				t.Fatalf("the last permanent of player 0 is %s, want Grizzly Bears", got)
			}
			if got := bears.Owner; got != 1 {
				t.Errorf("Owner(Grizzly Bears) = %d, want 1", got)
			}
			if !bears.Types.Has(model.CardTypeArtifact) || !bears.Types.Has(model.CardTypeCreature) || bears.Subtypes.Len() != 1 || !bears.Subtypes.Has("Borg") {
				t.Errorf("Grizzly Bears has types %v and subtypes %v, want an artifact creature, Borg alone", bears.Types, slices.Collect(bears.Subtypes.All))
			}
			if got := bears.Counters.Of(model.CounterKindPlusOnePlusOne); got != tc.wantCounter || bears.Power != tc.wantPower {
				t.Errorf("Grizzly Bears has %d +1/+1 counters and power %d, want %d and %d", got, bears.Power, tc.wantCounter, tc.wantPower)
			}
			giant := permanents[slices.IndexFunc(permanents, func(id model.ObjectID) bool { return mustObject(t, g, id).Name == "Hill Giant" })]
			if o, _ := g.Object(giant); o.Power != 3 {
				t.Errorf("Object(Hill Giant).Power = %d, want 3", o.Power)
			}
			if got := len(g.Exile()); got != 0 {
				t.Errorf("len(Exile()) = %d, want 0", got)
			}
			library := names(g, g.Library(1))
			if len(library) != 3 || library[2] != "Island" || !slices.Contains(library[:2], "Forest") || !slices.Contains(library[:2], "Opt") {
				t.Errorf("Library(1) = %q, want Forest and Opt below Island", library)
			}
		})
	}
}
