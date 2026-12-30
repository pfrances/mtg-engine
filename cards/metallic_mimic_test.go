package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// namingInTurn chooses the creature types of the list, one after the other, as permanents ask for them as they enter, and as [engine.DefaultChooser] does otherwise.
type namingInTurn []string

func (n *namingInTurn) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionChooseCreatureType {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	next := naming((*n)[0])
	*n = (*n)[1:]
	return next.Choose(v, c)
}

// TestMetallicMimicIsTheTypeChosenAndTheOthersOfItEnterWithACounter checks "This creature is the chosen type in addition to its other types."
// and "Each other creature you control of the chosen type enters with an additional +1/+1 counter on it.".
func TestMetallicMimicIsTheTypeChosenAndTheOthersOfItEnterWithACounter(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, naming("Bear"), chosenTypeStart([]string{"Metallic Mimic", "Grizzly Bears", "Merfolk of the Pearl Trident"}))
	mustCastAndResolve(t, g, "Metallic Mimic")
	mustCastAndResolve(t, g, "Grizzly Bears")
	mustCastAndResolve(t, g, "Merfolk of the Pearl Trident")

	mimic := mustPermanentNamed(t, g, 0, "Metallic Mimic").ID
	bears, merfolk := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID, mustPermanentNamed(t, g, 0, "Merfolk of the Pearl Trident").ID
	if got, want := subtypesOf(g, mimic), []string{"Shapeshifter", "Bear"}; !slices.Equal(got, want) {
		t.Errorf("Subtypes(Metallic Mimic) = %v, want %v", got, want)
	}
	for id, want := range map[model.ObjectID]int{mimic: 0, bears: 1, merfolk: 0} {
		if got := mustObject(t, g, id).Counters.Of(model.CounterKindPlusOnePlusOne); got != want {
			t.Errorf("Object(%d).Counters.Of(+1/+1) = %d, want %d", id, got, want)
		}
	}
}

// TestMetallicMimicEntersAsTheTypeItChooses checks that a Mimic entering is read with the type it has chosen, so another Mimic's counters apply to it (614.12, 614.12a).
func TestMetallicMimicEntersAsTheTypeItChooses(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, naming("Bear"), chosenTypeStart([]string{"Metallic Mimic", "Metallic Mimic"}))
	mustCastAndResolve(t, g, "Metallic Mimic")
	first := mustPermanentNamed(t, g, 0, "Metallic Mimic").ID
	mustCastAndResolve(t, g, "Metallic Mimic")

	if got := countersOnNamed(g, 0, "Metallic Mimic", model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("+1/+1 counters on the Mimics = %d, want 1", got)
	}
	if got := mustObject(t, g, first).Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("Object(first Metallic Mimic).Counters.Of(+1/+1) = %d, want 0: it isn't another creature", got)
	}
}

// TestChameleonCopyingMetallicMimicMakesItsOwnChoice checks that a copy of a permanent that chose a value makes its own choice as it enters, not taking the original's (707.6).
func TestChameleonCopyingMetallicMimicMakesItsOwnChoice(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		choice   string
		counters int
	}{{choice: "Merfolk", counters: 0}, {choice: "Bear", counters: 1}} {
		t.Run(tc.choice, func(t *testing.T) {
			t.Parallel()

			start := chosenTypeStart([]string{"Metallic Mimic", "Chameleon, Master of Disguise"})
			start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Island"})
			g := mustGameChoosingAt(t, &namingInTurn{"Bear", tc.choice}, start)
			mustCastAndResolve(t, g, "Metallic Mimic")
			mustCastAndResolve(t, g, "Chameleon, Master of Disguise")

			chameleon := mustPermanentNamed(t, g, 0, "Chameleon, Master of Disguise").ID
			if got := subtypesOf(g, chameleon); !slices.Contains(got, tc.choice) {
				t.Errorf("Subtypes(Chameleon) = %v, want %s among them", got, tc.choice)
			}
			if got := mustObject(t, g, chameleon).Counters.Of(model.CounterKindPlusOnePlusOne); got != tc.counters {
				t.Errorf("Object(Chameleon).Counters.Of(+1/+1) = %d, want %d", got, tc.counters)
			}
		})
	}
}

// TestPhasedOutMetallicMimicKeepsItsChoice checks that phasing out, which changes no zone, forgets no choice (702.26d, 400.7).
func TestPhasedOutMetallicMimicKeepsItsChoice(t *testing.T) {
	t.Parallel()

	start := chosenTypeStart([]string{"Metallic Mimic", "Teferi's Protection", "Grizzly Bears"}, "Forest", "Forest")
	start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Plains"})
	g := mustGameChoosingAt(t, naming("Bear"), start)
	mustCastAndResolve(t, g, "Metallic Mimic")
	mustCastAndResolve(t, g, "Teferi's Protection")

	mustPassTo(t, g, 5, model.StepPrecombatMain)
	mustCastAndResolve(t, g, "Grizzly Bears")
	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID
	if got := mustObject(t, g, bears).Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("Object(Grizzly Bears).Counters.Of(+1/+1) = %d, want 1", got)
	}
}

// TestTwoMetallicMimicsEachAddACounter checks that the counters of each are "additional" to those of the other.
func TestTwoMetallicMimicsEachAddACounter(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, naming("Bear"), chosenTypeStart([]string{"Metallic Mimic", "Metallic Mimic", "Grizzly Bears"}))
	mustCastAndResolve(t, g, "Metallic Mimic")
	mustCastAndResolve(t, g, "Metallic Mimic")
	mustCastAndResolve(t, g, "Grizzly Bears")

	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears").ID
	if got := mustObject(t, g, bears).Counters.Of(model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("Object(Grizzly Bears).Counters.Of(+1/+1) = %d, want 2", got)
	}
}

// TestMetallicMimicLeavesAnOpponentsCreaturesAlone checks that only the creatures "you control" enter with a counter.
func TestMetallicMimicLeavesAnOpponentsCreaturesAlone(t *testing.T) {
	t.Parallel()

	start := chosenTypeStart([]string{"Metallic Mimic"})
	start.Players[1].Hand = []string{"Grizzly Bears"}
	for range 2 {
		start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Forest", Owner: 1, EnteredUnder: 1})
	}
	g := mustGameChoosingAt(t, naming("Bear"), start)
	mustCastAndResolve(t, g, "Metallic Mimic")
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(1, Grizzly Bears) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	bears := mustPermanentNamed(t, g, 1, "Grizzly Bears").ID
	if got := mustObject(t, g, bears).Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("Object(opponent's Grizzly Bears).Counters.Of(+1/+1) = %d, want 0", got)
	}
}

// countingReplacementOrders names the Bear type, and counts the times a player is asked for a creature type, and which replacement effect to apply next.
type countingReplacementOrders struct{ types, asked int }

func (c *countingReplacementOrders) Choose(v engine.PlayerView, choice choices.Choice) ([]int, bool) {
	if choice.Purpose.Action == model.ActionApplyReplacement {
		c.asked++
	}
	if choice.Purpose.Action == model.ActionChooseCreatureType {
		c.types++
	}
	return naming("Bear").Choose(v, choice)
}

// TestMetallicMimicReplacesOnlyEntering checks that a creature of the chosen type leaving the battlefield is no event of the Mimic's,
// so a Rest in Peace is the only replacement to apply to it (614.1c, 616.1).
func TestMetallicMimicReplacesOnlyEntering(t *testing.T) {
	t.Parallel()

	start := chosenTypeStart([]string{"Metallic Mimic", "Beast Within", "Beast Within"})
	start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Rest in Peace"}, engine.Permanent{Card: "Grizzly Bears"})
	chooser := &countingReplacementOrders{}
	g := mustGameChoosingAt(t, chooser, start)
	mustCastAndResolve(t, g, "Metallic Mimic")

	mustCast(t, g, "Beast Within", model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID))
	mustResolveStack(t, g)

	mustCast(t, g, "Beast Within", model.TargetObject(mustPermanentNamed(t, g, 0, "Metallic Mimic").ID))
	mustResolveStack(t, g)

	if chooser.asked != 0 || chooser.types != 1 {
		t.Errorf("times asked which replacement effect applies, for a creature type = %d, %d, want 0, 1", chooser.asked, chooser.types)
	}
}

// TestMetallicMimicThatChoseNothingAddsNoType checks that a Mimic that didn't choose a type, as one that was on the battlefield from the start, is no other type (607.5a).
func TestMetallicMimicThatChoseNothingAddsNoType(t *testing.T) {
	t.Parallel()

	start := chosenTypeStart(nil)
	start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Metallic Mimic"})
	g := mustGameAt(t, start)

	if got, want := subtypesOf(g, mustPermanentNamed(t, g, 0, "Metallic Mimic").ID), []string{"Shapeshifter"}; !slices.Equal(got, want) {
		t.Errorf("Subtypes(Metallic Mimic) = %v, want %v", got, want)
	}
}

// subtypesOf returns the subtypes of the object.
func subtypesOf(g *engine.Game, id model.ObjectID) []string {
	o, _ := g.Object(id)
	return slices.Collect(o.Subtypes.All)
}

// countersOnNamed returns how many counters of the kind are on the player's permanents of that name together.
func countersOnNamed(g *engine.Game, p model.PlayerID, name string, kind model.CounterKind) int {
	n := 0
	for _, id := range g.Permanents(p) {
		if o, _ := g.Object(id); o.Name == name {
			n += o.Counters.Of(kind)
		}
	}
	return n
}
