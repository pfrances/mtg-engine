package engine

import (
	"testing"

	"mtg-engine/internal/testcards"
	"mtg-engine/model"
)

// TestCloneSharedStateAnswersFromTheClone checks that the shared state of a clone asks the clone, not the game it was made of, for the cards' views, and reads the clone's objects:
// the link upward is the one part of the state a copy leaves out (docs/adr/0002-shared-state-below-the-mechanics.md).
func TestCloneSharedStateAnswersFromTheClone(t *testing.T) {
	t.Parallel()

	catalog, err := NewCatalog(testcards.All()...)
	if err != nil {
		t.Fatal(err)
	}
	g, err := NewGameAt(Config{Format: model.FormatNoCommander, Catalog: catalog}, Start{Turn: 1, Step: model.StepPrecombatMain, Players: []PlayerStart{{Life: 20}, {Life: 20}}})
	if err != nil {
		t.Fatal(err)
	}
	clone := g.Clone()
	id := PutOntoBattlefield(clone, 0, "Grizzly Bears")

	if got := clone.world.View(id, 0).Object(id).Name; got != "Grizzly Bears" {
		t.Errorf("the view of the clone's shared state reads %q for object %d, want Grizzly Bears, put onto the battlefield of the clone alone", got, id)
	}
	if got := clone.world.Object(id).Name; got != "Grizzly Bears" {
		t.Errorf("the clone's shared state reads %q for object %d, want Grizzly Bears", got, id)
	}
}
