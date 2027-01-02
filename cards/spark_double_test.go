package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// castSparkDouble has player 0 cast Spark Double, with four Islands, over the permanents, in the order given, and resolve it.
// It returns what they then control, without the Islands.
func castSparkDouble(t *testing.T, chooser engine.Chooser, permanents ...engine.Permanent) (*engine.Game, []engine.Object) {
	t.Helper()

	g := mustGameChoosingAt(t, chooser, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Spark Double"}}, {Life: 20}},
		Battlefield: append(permanentsNamed("Island", "Island", "Island", "Island"), permanents...),
	})
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	var controlled []engine.Object
	for _, id := range g.Permanents(0) {
		if o, ok := g.Object(id); ok && o.Name != "Island" {
			controlled = append(controlled, o)
		}
	}
	return g, controlled
}

// TestSparkDoubleEntersAsACreatureWithACounterThatIsNotLegendary checks "except it enters with an additional +1/+1 counter on it if it's a creature, ... and
// it isn't legendary.": the copy of a legendary creature stays beside it.
func TestSparkDoubleEntersAsACreatureWithACounterThatIsNotLegendary(t *testing.T) {
	t.Parallel()

	g, controlled := castSparkDouble(t, nil, permanentsNamed("Padeem, Consul of Innovation")...)

	if len(controlled) != 2 || controlled[1].Name != "Padeem, Consul of Innovation" {
		t.Fatalf("Permanents(0) = %d permanents, want Padeem and the copy of Padeem", len(controlled))
	}
	if double := controlled[1]; double.Supertypes.Has(model.SupertypeLegendary) || mustObject(t, g, double.ID).Counters.Of(model.CounterKindPlusOnePlusOne) != 1 {
		t.Errorf("copy: legendary %t, %d +1/+1 counters, want not legendary with one", double.Supertypes.Has(model.SupertypeLegendary), mustObject(t, g, double.ID).Counters.Of(model.CounterKindPlusOnePlusOne))
	}
}

// TestSparkDoubleEntersAsAPlaneswalkerWithAnAdditionalLoyaltyCounter checks "it enters with an additional loyalty counter on it if it's a planeswalker":
// Liliana, the Last Hope's copy enters with one more than her printed 3, and no +1/+1 counter.
func TestSparkDoubleEntersAsAPlaneswalkerWithAnAdditionalLoyaltyCounter(t *testing.T) {
	t.Parallel()

	g, controlled := castSparkDouble(t, nil, engine.Permanent{Card: "Liliana, the Last Hope", Counters: model.CountersOf(model.CounterKindLoyalty, 3)})

	if len(controlled) != 2 {
		t.Fatalf("Permanents(0) = %d permanents, want Liliana and her copy", len(controlled))
	}
	double := controlled[1].ID
	if loyalty, counters := mustObject(t, g, double).Counters.Of(model.CounterKindLoyalty), mustObject(t, g, double).Counters.Of(model.CounterKindPlusOnePlusOne); loyalty != 4 || counters != 0 {
		t.Errorf("copy: %d loyalty, %d +1/+1 counters, want 4 and 0", loyalty, counters)
	}
}

// TestSparkDoubleCopiesOnlyWhatYouControl checks "a copy of a creature or planeswalker you control": with only an opponent's creature, it enters as itself,
// a 0/0 that is put into its owner's graveyard.
func TestSparkDoubleCopiesOnlyWhatYouControl(t *testing.T) {
	t.Parallel()

	g, _ := castSparkDouble(t, nil, engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1})

	if got, want := names(g, g.Graveyard(0)), []string{"Spark Double"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}

// copyingInTurn copies the objects of its names, one each time it is asked what to copy, and chooses as [engine.DefaultChooser] does otherwise.
type copyingInTurn []string

func (names *copyingInTurn) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionCopy || len(*names) == 0 {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	name := (*names)[0]
	*names = (*names)[1:]
	return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return nameOf(v, o.Object) == name })}, true
}

// TestSparkDoubleCopyingChameleonAddsNoCounter checks 707.9e: the Chameleon it copies has it copy something else as it enters (707.5), a later copy effect,
// so the additional counter of Spark Double's doesn't apply.
func TestSparkDoubleCopyingChameleonAddsNoCounter(t *testing.T) {
	t.Parallel()

	g, controlled := castSparkDouble(t, &copyingInTurn{"Chameleon, Master of Disguise", "Hill Giant"}, permanentsNamed("Chameleon, Master of Disguise", "Hill Giant")...)

	double := controlled[len(controlled)-1]
	if double.Power != 3 || mustObject(t, g, double.ID).Counters.Of(model.CounterKindPlusOnePlusOne) != 0 {
		t.Errorf("copy = %s, power %d, with %d +1/+1 counters, want a copy of Hill Giant with none", double.Name, double.Power, mustObject(t, g, double.ID).Counters.Of(model.CounterKindPlusOnePlusOne))
	}
}
