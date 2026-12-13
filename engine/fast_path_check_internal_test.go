package engine

import (
	"reflect"
	"testing"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// TestSameCharacteristicsComparesEveryField checks that the comparison the checks make of a cached object with one computed again sees each field of its characteristics (#248):
// a field it left out, as the copiable values a copy reads (707.2), would let a stale cache through.
func TestSameCharacteristicsComparesEveryField(t *testing.T) {
	t.Parallel()

	changes := map[string]func(c *characteristics){
		"values":         func(c *characteristics) { c.values = &cardtext.Face{} },
		"mv":             func(c *characteristics) { c.mv = mvFront },
		"name":           func(c *characteristics) { c.name = "Grizzly Bears" },
		"cost":           func(c *characteristics) { c.cost.Generic = 1 },
		"supertypes":     func(c *characteristics) { c.supertypes = model.NewSupertypeSet(model.SupertypeLegendary) },
		"types":          func(c *characteristics) { c.types = model.NewTypeSet(model.CardTypeCreature) },
		"subtypes":       func(c *characteristics) { c.subtypes = model.ListOf("Bear") },
		"keywords":       func(c *characteristics) { c.keywords = model.NewKeywordSet(model.KeywordFlying) },
		"restrictions":   func(c *characteristics) { c.restrictions = 1 },
		"abilities":      func(c *characteristics) { c.abilities = []cardtext.Held{{GrantedAt: 1}} },
		"power":          func(c *characteristics) { c.power = 2 },
		"toughness":      func(c *characteristics) { c.toughness = 2 },
		"colorIndicator": func(c *characteristics) { c.colorIndicator = model.NewColors(model.ColorGreen) },
		"enchant":        func(c *characteristics) { c.enchant = &ObjectFilter{} },
	}
	for _, f := range reflect.VisibleFields(reflect.TypeFor[characteristics]()) {
		change, ok := changes[f.Name]
		if !ok {
			t.Errorf("characteristics.%s has no change in the test: add one, and compare it in sameCharacteristics", f.Name)
			continue
		}
		var a, b characteristics
		change(&b)
		if sameCharacteristics(a, b) {
			t.Errorf("sameCharacteristics(characteristics that differ in %s) = true, want false", f.Name)
		}
	}
}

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

// TestChecksCompareTheSkippedControlChanges checks that the checks compare the skip of [Game.noteControlChanges], while the summary says no effect changes control,
// with the controllers layer 2 gives the permanents (613.1b, 302.6) (#248): the game of [TestChecksCompareTheControllerFastPath], as its batch closes, is told of it.
func TestChecksCompareTheSkippedControlChanges(t *testing.T) {
	t.Parallel()

	g, told := gameUnderAMissedControlMagic(t)
	g.noteControlChanges()
	if !told.recomputed() {
		t.Errorf("noting the control changes, as no control effect is counted, told %v, want the changes skipped told, and nothing else", told.all())
	}
}

// TestChecksCompareTheGrantedTriggersPreFilter checks that the checks compare the sources [Game.possibleSources] finds with every permanent that has a triggered ability on the events
// (603.2, 613.1f) (#248): Infinity Formula's face, told by hand that it grants no triggered ability, leaves the Bears it equips out of the possible sources of an attack,
// though the layers give it "Whenever this creature attacks", which the search is told of.
func TestChecksCompareTheGrantedTriggersPreFilter(t *testing.T) {
	t.Parallel()

	var told reports
	g := mustFingerprintedGameChecked(t, Checks{RecomputeEvery: 1, Report: told.add})
	bears := g.Permanents(0)[0]
	formula := PutOntoBattlefield(g, 0, "Infinity Formula")
	g.layers.FaceUp((*layerInput)(g), formula).GrantsTriggers = 0
	Attach(g, formula, bears)
	told.reset() // what the summary cached before the face was changed by hand told

	g.possibleSources(&batch{kinds: model.KindsOf(model.AttackerDeclared{})})
	if !told.recomputed() {
		t.Errorf("looking for the sources of an attack, as no granted triggered ability is counted, told %v, want the Bears told, and nothing else", told.all())
	}
}

// gameUnderAMissedControlMagic returns a game in which player 0's Control Magic enchants player 1's Grizzly Bears, its face told that it changes no controller,
// checked at each read, and what its checks tell from then on.
func gameUnderAMissedControlMagic(t *testing.T) (*Game, *reports) {
	t.Helper()

	told := &reports{}
	g := mustFingerprintedGameChecked(t, Checks{RecomputeEvery: 1, Report: told.add})
	magic := PutOntoBattlefield(g, 0, "Control Magic")
	g.layers.FaceUp((*layerInput)(g), magic).Controls = false
	bears := PutOntoBattlefield(g, 1, "Grizzly Bears")
	Attach(g, magic, bears)
	told.reset() // what the summary cached before the face was changed by hand told
	return g, told
}
