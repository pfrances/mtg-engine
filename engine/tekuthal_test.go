package engine_test

// Tekuthal, Inquiry Dominus: a replacement effect that has its controller proliferate twice (701.34, 614.1a).

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const tekuthal = "Tekuthal, Inquiry Dominus"

// TestRule701_34a_TekuthalMakesItsControllerProliferateTwice checks 701.34a, 614.1a: with Tekuthal, Inquiry Dominus, the proliferating of its controller is done twice,
// each time giving one more counter of each kind, and "whenever you proliferate" (Ezuri) triggers for each.
func TestRule701_34a_TekuthalMakesItsControllerProliferateTwice(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, atraxa)
	engine.PutOntoBattlefield(g, 0, tekuthal)
	engine.PutOntoBattlefield(g, 0, "Ezuri, Stalker of Spheres")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutCounters(g, bears, model.CounterKindPlusOnePlusOne, 1)
	engine.GivePoisonCounters(g, 1, 1)
	mustPassUntil(t, g, 1, model.StepEnd)
	hand := len(g.Hand(0))

	passAll(t, g) // Atraxa's ability proliferates, twice
	passAll(t, g) // Ezuri's first ability
	passAll(t, g) // its second

	if got := g.Counters(bears, model.CounterKindPlusOnePlusOne); got != 3 {
		t.Errorf("Counters(Grizzly Bears, +1/+1) = %d, want 3", got)
	}
	if got := g.PoisonCounters(1); got != 3 {
		t.Errorf("PoisonCounters(1) = %d, want 3", got)
	}
	if got := len(g.Hand(0)) - hand; got != 2 {
		t.Errorf("cards drawn = %d, want 2: Ezuri triggered once for each proliferating", got)
	}
}

// TestRule616_1_TheProliferatingPlayerOrdersTheProliferateReplacements checks 616.1, 701.34: player 1 controls Tekuthal, Inquiry Dominus and Chameleon, Master of Disguise
// entered as a copy of it, so two replacement effects apply to their proliferating: player 1, the affected player, chooses the order, and they proliferate four times.
func TestRule616_1_TheProliferatingPlayerOrdersTheProliferateReplacements(t *testing.T) {
	t.Parallel()

	var original model.ObjectID
	var asked []choices.Choice
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		switch c.Purpose.Action { //nolint:exhaustive // the other choices are DefaultChooser's
		case model.ActionCopy:
			return indexes(c, original)
		case model.ActionApplyReplacement:
			asked = append(asked, c)
			return []int{0}
		}
		return nil
	}})
	engine.PutOntoBattlefield(g, 1, atraxa)
	original = engine.PutOntoBattlefield(g, 1, tekuthal)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutCounters(g, bears, model.CounterKindPlusOnePlusOne, 1)
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustCastWithManaInPool(t, g, 1, chameleon, model.ColorBlue, model.ColorBlue, model.ColorBlue, model.ColorBlue)
	mustResolveStack(t, g)
	mustPassUntil(t, g, 2, model.StepEnd)

	passAll(t, g) // Atraxa's ability proliferates, four times

	if len(asked) != 1 || asked[0].Player != 1 || len(asked[0].Options) != 2 {
		t.Fatalf("replacement choices = %+v, want one between two, made by player 1", asked)
	}
	if got := g.Counters(bears, model.CounterKindPlusOnePlusOne); got != 5 {
		t.Errorf("Counters(Grizzly Bears, +1/+1) = %d, want 5", got)
	}
}

// TestRule701_34a_EachProliferatingMakesItsOwnChoices checks 701.34a: the two proliferating Tekuthal makes are two actions, each with its own choice among what has a counter then:
// the first chooses nothing, the second chooses the permanent, which gets one more counter only.
func TestRule701_34a_EachProliferatingMakesItsOwnChoices(t *testing.T) {
	t.Parallel()

	var offered [][]choices.Option
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionProliferate {
			return nil
		}
		offered = append(offered, c.Options)
		if len(offered) == 1 {
			return []int{}
		}
		return []int{0}
	}})
	engine.PutOntoBattlefield(g, 0, atraxa)
	engine.PutOntoBattlefield(g, 0, tekuthal)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutCounters(g, bears, model.CounterKindPlusOnePlusOne, 1)

	mustProliferateWithAtraxa(t, g)

	if len(offered) != 2 {
		t.Fatalf("proliferate choices = %d, want 2", len(offered))
	}
	if got := g.Counters(bears, model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("Counters(Grizzly Bears, +1/+1) = %d, want 2", got)
	}
}

// TestRule614_1a_AnOpponentsTekuthalDoesNotChangeProliferating checks 614.1a: "if you would proliferate" is about Tekuthal's controller only.
func TestRule614_1a_AnOpponentsTekuthalDoesNotChangeProliferating(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, atraxa)
	engine.PutOntoBattlefield(g, 1, tekuthal)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutCounters(g, bears, model.CounterKindPlusOnePlusOne, 1)

	mustProliferateWithAtraxa(t, g)

	if got := g.Counters(bears, model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("Counters(Grizzly Bears, +1/+1) = %d, want 2", got)
	}
}

// TestRule701_34a_TekuthalAndVorinclexTogether checks 701.34a, 614.1a: proliferating twice with Vorinclex, each counter added by each of the two proliferating is doubled.
func TestRule701_34a_TekuthalAndVorinclexTogether(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, atraxa)
	engine.PutOntoBattlefield(g, 0, tekuthal)
	engine.PutOntoBattlefield(g, 0, vorinclex)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutCounters(g, bears, model.CounterKindPlusOnePlusOne, 1)
	engine.GivePoisonCounters(g, 1, 1)

	mustProliferateWithAtraxa(t, g)

	if got := g.Counters(bears, model.CounterKindPlusOnePlusOne); got != 5 {
		t.Errorf("Counters(Grizzly Bears, +1/+1) = %d, want 5", got)
	}
	if got := g.PoisonCounters(1); got != 5 {
		t.Errorf("PoisonCounters(1) = %d, want 5", got)
	}
}
