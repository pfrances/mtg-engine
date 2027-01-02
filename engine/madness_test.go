package engine_test

// Fiery Temper: "Fiery Temper deals 3 damage to any target. Madness {R}"
// Arrogant Wurm: "Trample. Madness {2}{G}"
// Rest in Peace: "If a card or token would be put into a graveyard from anywhere, exile it instead."
// Mind Rot: "Target player discards two cards."

import (
	"slices"
	"strings"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule702_35a_ACardWithMadnessIsDiscardedIntoExileAndCast checks 702.35a, 608.2g: each of two Fiery Tempers Mind Rot has player 0 discard is exiled, and cast
// for its madness cost as its ability resolves, {R} rather than {1}{R}{R}.
func TestRule702_35a_ACardWithMadnessIsDiscardedIntoExileAndCast(t *testing.T) {
	t.Parallel()

	s := madnessStart("Fiery Temper", "Fiery Temper")
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Mountain"})
	g := mustStartAt(t, engine.Config{Chooser: madnessChooser(true, "")}, s)

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: oneEach(model.Target{Player: 0})}); err != nil {
		t.Fatalf("CastSpell(Mind Rot) returned unexpected error: %v", err)
	}
	passAll(t, g)
	if got := len(g.Stack()); got != 2 {
		t.Fatalf("%d objects on the stack after the discard, want one madness ability for each Fiery Temper", got)
	}
	resolveStack(t, g)

	if got := g.Life(1); got != 14 {
		t.Errorf("Life(1) = %d, want 14", got)
	}
	if got, want := sorted(g, g.Graveyard(0)), []string{"Fiery Temper", "Fiery Temper", "Mind Rot"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}

// TestRule702_35a_ACardNotCastForItsMadnessCostIsPutIntoTheGraveyard checks 702.35a: Fiery Temper exiled with madness goes to its owner's graveyard if they
// decline to cast it, or can't pay {R}.
func TestRule702_35a_ACardNotCastForItsMadnessCostIsPutIntoTheGraveyard(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		cast       bool
		permanents int // of Island, Swamp, Swamp and the Mountain, the red source
	}{
		"declined":             {permanents: 4},
		"no_red":               {cast: true, permanents: 3},
		"declined_without_red": {permanents: 3},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := madnessStart("Fiery Temper", "Forest")
			s.Battlefield = s.Battlefield[:tc.permanents]
			g := mustStartAt(t, engine.Config{Chooser: madnessChooser(tc.cast, "")}, s)

			mustDiscardToMindRot(t, g)

			if got := g.Life(1); got != 20 {
				t.Errorf("Life(1) = %d, want 20", got)
			}
			if got, want := sorted(g, g.Graveyard(0)), []string{"Fiery Temper", "Forest", "Mind Rot"}; !slices.Equal(got, want) {
				t.Errorf("Graveyard(0) = %q, want %q", got, want)
			}
			if got := g.Exile(); len(got) != 0 {
				t.Errorf("Exile() = %q, want empty", names(g, got))
			}
		})
	}
}

// TestRule702_35a_ACardExiledWithMadnessIsStillDiscarded checks 702.35a, 701.9a, 701.9c: Arrogant Wurm is discarded though it goes to exile, a public zone, where
// Megrim and Surly Badgersaur see a creature card in it.
func TestRule702_35a_ACardExiledWithMadnessIsStillDiscarded(t *testing.T) {
	t.Parallel()

	s := discardStart("Mind Rot", nil, nil, []string{"Arrogant Wurm", "Forest"}, []string{"Island"})
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Megrim"}, engine.Permanent{Card: "Surly Badgersaur", Owner: 1, EnteredUnder: 1})
	g := mustStartAt(t, engine.Config{Chooser: madnessChooser(false, "")}, s)

	mustCastDiscardSpell(t, g, engine.CastChoices{Targets: oneEach(model.Target{Player: 1})})

	if got := g.Life(1); got != 16 {
		t.Errorf("Life(1) = %d, want 16", got)
	}
	if got := g.Counters(permanentNamed(g, 1, "Surly Badgersaur"), model.CounterKindPlusOnePlusOne); got != 1 {
		t.Errorf("Surly Badgersaur has %d +1/+1 counters, want 1", got)
	}
}

// TestRule702_35a_ACardDiscardedForHandSizeIsCastForItsMadnessCost checks 702.35a, 514.3a, 608.2g: Arrogant Wurm, discarded in the cleanup step, is cast then, though
// a creature spell has no timing to be cast in.
func TestRule702_35a_ACardDiscardedForHandSizeIsCastForItsMadnessCost(t *testing.T) {
	t.Parallel()

	hand := []string{"Arrogant Wurm", "Island", "Island", "Island", "Island", "Island", "Island", "Island"}
	s := engine.Start{
		Turn: 3, Step: model.StepEnd,
		Players:     []engine.PlayerStart{{Life: 20, Hand: hand}, {Life: 20, Library: engine.NewLibrary("Island")}},
		Battlefield: []engine.Permanent{{Card: "Forest"}, {Card: "Forest"}, {Card: "Forest"}},
	}
	g := mustStartAt(t, engine.Config{Chooser: picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionDiscard {
			return pickNamed("Arrogant Wurm")(v, c)
		}
		return nil
	}}}, s)

	passAll(t, g)
	resolveStack(t, g)

	if !onBattlefield(g, 0, "Arrogant Wurm") {
		t.Errorf("Graveyard(0) = %q and no Arrogant Wurm on the battlefield", names(g, g.Graveyard(0)))
	}
}

// TestRule616_1_ThePlayerChoosesBetweenMadnessAndAnotherReplacementOfTheirDiscard checks 616.1, 702.35a: the owner of Fiery Temper chooses whether madness or
// Library of Leng applies to its discard first. The other then no longer applies, and only a card madness exiled may be cast.
func TestRule616_1_ThePlayerChoosesBetweenMadnessAndAnotherReplacementOfTheirDiscard(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		other string
		first string
		life  int
		exile []string
	}{
		{name: "madness_then_library_of_leng", other: "Library of Leng", first: "exile it instead of putting", life: 17},
		{name: "library_of_leng_then_madness", other: "Library of Leng", first: "top of your library", life: 20},
		{name: "madness_then_rest_in_peace", other: "Rest in Peace", first: "exile it instead of putting", life: 17, exile: []string{"Fiery Temper", "Forest", "Mind Rot"}},
		{name: "rest_in_peace_then_madness", other: "Rest in Peace", first: "from anywhere", life: 20, exile: []string{"Fiery Temper", "Forest", "Mind Rot"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := madnessStart("Fiery Temper", "Forest")
			s.Battlefield = append(s.Battlefield, engine.Permanent{Card: tc.other})
			g := mustStartAt(t, engine.Config{Chooser: madnessChooser(true, tc.first)}, s)

			mustDiscardToMindRot(t, g)

			if got := g.Life(1); got != tc.life {
				t.Errorf("Life(1) = %d, want %d", got, tc.life)
			}
			if got := sorted(g, g.Exile()); !slices.Equal(got, tc.exile) {
				t.Errorf("Exile() = %q, want %q", got, tc.exile)
			}
		})
	}
}

// madnessStart is [discardStart] for player 0 to make themselves discard the two cards with Mind Rot, with a red source to spare for Fiery Temper's madness cost.
func madnessStart(hand ...string) engine.Start {
	s := discardStart("Mind Rot", hand, []string{"Island"}, nil, []string{"Island"})
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Mountain"})
	return s
}

// madnessChooser casts the cards it is offered to if cast, and aims them at player 1; it has the replacement effect whose text has first in it apply first.
func madnessChooser(cast bool, first string) picker {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		switch a := c.Purpose.Action; {
		case a == model.ActionCast && !cast:
			return []int{}
		case a == model.ActionTarget:
			return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Kind == choices.OptionKindPlayer && o.Player == 1 })}
		case a == model.ActionApplyReplacement:
			return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return strings.Contains(o.Text, first) })}
		}
		return nil
	}}
}

// mustDiscardToMindRot has player 0 cast Mind Rot on themselves, and everyone pass until it and all that follows from it have resolved.
func mustDiscardToMindRot(t *testing.T, g *engine.Game) {
	t.Helper()

	mustCastDiscardSpell(t, g, engine.CastChoices{Targets: oneEach(model.Target{Player: 0})})
}
