package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCleverConcealmentPhasesOutNonlandPermanentsYouControl checks "Convoke", "Any number of target nonland permanents you control phase out.": the Bears
// it phases out also convoked it (702.51a), and neither a land nor an opponent's permanent is a target.
func TestCleverConcealmentPhasesOutNonlandPermanentsYouControl(t *testing.T) {
	t.Parallel()

	start := mainPhase([]string{"Clever Concealment"}, permanentsNamed("Plains", "Plains", "Grizzly Bears", "Mind Stone", "Grizzly Bears")...)
	start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Llanowar Elves", Owner: 1, EnteredUnder: 1})
	g := mustGameAt(t, start)
	plains, bears := g.Permanents(0)[0], g.Permanents(0)[2]
	stone, theirs := mustPermanentNamed(t, g, 0, "Mind Stone").ID, g.Permanents(1)[0]

	for _, illegal := range []model.ObjectID{plains, theirs} {
		err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(illegal)}}})
		if err == nil {
			t.Errorf("CastSpell(0, Clever Concealment) at %d returned no error, want the target refused", illegal)
		}
	}
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears), model.TargetObject(stone)}}}); err != nil {
		t.Fatalf("CastSpell(0, Clever Concealment) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	// Two Plains and Mind Stone make three of the four mana, at most, so a Bears paid the rest.
	if first, _ := g.Object(bears); !first.Tapped {
		t.Errorf("Object(%d).Tapped = false, want true for the Bears that convoked the spell", bears)
	}
	for _, id := range []model.ObjectID{bears, stone} {
		if o, _ := g.Object(id); !o.PhasedOut {
			t.Errorf("Object(%d).PhasedOut = false, want true", id)
		}
	}
}
