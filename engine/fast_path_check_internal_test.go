package engine

import (
	"testing"

	"mtg-engine/internal/testcards"
	"mtg-engine/model"
)

// TestChecksCompareTheControllerFastPath checks that the checks compare the controller of a permanent read without the layers, while the summary says no effect changes control,
// with the controller layer 2 gives it (613.1b) (#248): Control Magic's face, told by hand that it changes no controller, as a catalog that missed it would,
// leaves player 1's Grizzly Bears enchanted by it read as player 1's where the layers give it to player 0, which a read of the controller is told of.
func TestChecksCompareTheControllerFastPath(t *testing.T) {
	t.Parallel()

	g, told := gameUnderAMissedControlMagic(t)
	bears := g.Permanents(1)[0]
	g.controller(bears)
	if !told.recomputed() {
		t.Errorf("reading the controller of the Bears under Control Magic, as no control effect is counted, told %v, want the controller read without the layers told, and nothing else", told.all())
	}
}

// TestChecksCompareTheSkippedControlChanges checks that the checks compare the skip of permanents.Permanents.NoteControlChanges, while the summary says no effect changes control,
// with the controllers layer 2 gives the permanents (613.1b, 302.6) (#248): the game of [TestChecksCompareTheControllerFastPath], as its batch closes, is told of it.
func TestChecksCompareTheSkippedControlChanges(t *testing.T) {
	t.Parallel()

	g, told := gameUnderAMissedControlMagic(t)
	g.permanents.NoteControlChanges((*permanentsPort)(g))
	if !told.recomputed() {
		t.Errorf("noting the control changes, as no control effect is counted, told %v, want the changes skipped told, and nothing else", told.all())
	}
}

// TestChecksCompareTheGrantedTriggersPreFilter checks that the checks compare the sources triggering's possibleSources finds with every permanent that has a triggered ability on the events
// (603.2, 613.1f) (#248): Infinity Formula's face, told by hand that it grants no triggered ability, leaves the Bears it equips out of the possible sources of an attack,
// though the layers give it "Whenever this creature attacks", which the search is told of.
func TestChecksCompareTheGrantedTriggersPreFilter(t *testing.T) {
	t.Parallel()

	var told reports
	g := mustFingerprintedGameChecked(t, Checks{RecomputeEvery: 1, Report: told.add})
	bears := g.Permanents(0)[0]
	formula := PutOntoBattlefield(g, 0, "Infinity Formula")
	g.layers.FaceUp((*layersPort)(g), formula).GrantsTriggers = 0
	Attach(g, formula, bears)
	told.reset() // what the summary cached before the face was changed by hand told

	for p, ok := g.DeclaringPlayer(); !ok || p != 0; p, ok = g.DeclaringPlayer() {
		g.PassPriority()
	}
	if err := g.DeclareAttackers(0, []Attack{{Attacker: bears, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers() returned unexpected error: %v", err)
	}
	if !told.recomputed() {
		t.Errorf("an attack, as no granted triggered ability is counted, told %v, want the Bears left out of its possible sources told, and nothing else", told.all())
	}
}

// TestChecksCompareTheCardsFoundWithNothingToActivate checks that the checks compare a card found to have no ability to activate, without its characteristics computed
// (113.6), with those characteristics: Macetail Hystrodon's face in the hand, told by hand that it prints no activated ability, as a catalog that missed it would,
// is found to have none though it has cycling, which is told.
func TestChecksCompareTheCardsFoundWithNothingToActivate(t *testing.T) {
	t.Parallel()

	var told reports
	catalog, err := NewCatalog(testcards.All()...) // the test's own, whose face it changes
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	cfg := Config{Format: model.FormatNoCommander, Catalog: catalog, Checks: Checks{RecomputeEvery: 1, Report: told.add}}
	g, err := NewGameAt(cfg, Start{Turn: 1, Step: model.StepPrecombatMain, Players: []PlayerStart{{Life: 20, Hand: []string{"Macetail Hystrodon"}}, {Life: 20}}})
	if err != nil {
		t.Fatalf("NewGameAt(%+v) returned unexpected error: %v", cfg, err)
	}
	hystrodon := g.Hand(0)[0]
	g.layers.FaceUp((*layersPort)(g), hystrodon).ActivatedIn = 0
	told.reset() // what the game told as it started

	if g.layers.MayHaveActivation((*layersPort)(g), hystrodon) || !told.recomputed() {
		t.Errorf("asking whether the Hystrodon may have an ability to activate told %v, want it found to have none and its cycling told, and nothing else", told.all())
	}
}

// gameUnderAMissedControlMagic returns a game in which player 0's Control Magic enchants player 1's Grizzly Bears, its face told that it changes no controller,
// checked at each read, and what its checks tell from then on.
func gameUnderAMissedControlMagic(t *testing.T) (*Game, *reports) {
	t.Helper()

	told := &reports{}
	g := mustFingerprintedGameChecked(t, Checks{RecomputeEvery: 1, Report: told.add})
	magic := PutOntoBattlefield(g, 0, "Control Magic")
	g.layers.FaceUp((*layersPort)(g), magic).Controls = false
	bears := PutOntoBattlefield(g, 1, "Grizzly Bears")
	Attach(g, magic, bears)
	told.reset() // what the summary cached before the face was changed by hand told
	return g, told
}
