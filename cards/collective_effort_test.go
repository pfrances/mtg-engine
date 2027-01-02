package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCollectiveEffortTapsACreatureForEachModeBeyondTheFirst checks "Escalate—Tap an untapped creature you control." (702.120a): two creatures are tapped for the three modes.
func TestCollectiveEffortTapsACreatureForEachModeBeyondTheFirst(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Collective Effort", []string{"Plains", "Plains", "Plains"},
		append(opponents("Serra Angel", "Glorious Anthem", "Wall of Omens"), permanentsNamed("Hill Giant", "Grizzly Bears", "Elvish Mystic")...)...))
	angel, anthem := mustPermanentNamed(t, g, 1, "Serra Angel").ID, mustPermanentNamed(t, g, 1, "Glorious Anthem").ID

	choices := engine.CastChoices{
		Modes:   []int{0, 1, 2},
		Targets: [][]model.Target{{model.TargetObject(angel)}, {model.TargetObject(anthem)}, {model.TargetPlayer(1)}},
		Paid:    []model.ObjectID{mustPermanentNamed(t, g, 0, "Grizzly Bears").ID, mustPermanentNamed(t, g, 0, "Elvish Mystic").ID},
	}
	if err := g.CastSpell(0, g.Hand(0)[0], choices); err != nil {
		t.Fatalf("CastSpell() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Graveyard(1)), []string{"Serra Angel", "Glorious Anthem"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
	if got := tappedPermanents(g); got != 5 {
		t.Errorf("tappedPermanents() = %d, want the 3 Plains of {1}{W}{W} and 2 creatures", got)
	}
	wall, giant := mustPermanentNamed(t, g, 1, "Wall of Omens"), mustPermanentNamed(t, g, 0, "Hill Giant")
	if got, want := [2]int{wall.Counters.Of(model.CounterKindPlusOnePlusOne), giant.Counters.Of(model.CounterKindPlusOnePlusOne)}, [2]int{1, 0}; got != want {
		t.Errorf("+1/+1 counters on the target player's creature and the caster's = %v, want %v", got, want)
	}
}

// TestCollectiveEffortDestroysNoCreatureOfPowerLessThanFour checks "Destroy target creature with power 4 or greater.".
func TestCollectiveEffortDestroysNoCreatureOfPowerLessThanFour(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Collective Effort", []string{"Plains", "Plains", "Plains"}, opponents("Hill Giant")...))
	giant := mustPermanentNamed(t, g, 1, "Hill Giant").ID

	err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Modes: []int{0}, Targets: [][]model.Target{{model.TargetObject(giant)}}})

	if !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("CastSpell() = %v, want %v", err, engine.ErrIllegalTarget)
	}
}

// TestCollectiveEffortTapsOnlyACreatureOfItsCaster checks "Escalate—Tap an untapped creature you control." (702.120a): neither another player's creature nor a land pays it.
func TestCollectiveEffortTapsOnlyACreatureOfItsCaster(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		controller model.PlayerID
		tapped     string
	}{
		{name: "an opponent's creature", controller: 1, tapped: "Wall of Omens"},
		{name: "a land", controller: 0, tapped: "Plains"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, spellStart("Collective Effort", []string{"Plains", "Plains", "Plains", "Plains"},
				append(opponents("Serra Angel", "Glorious Anthem", "Wall of Omens"), permanentsNamed("Hill Giant")...)...))

			err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{
				Modes: []int{0, 1},
				Targets: [][]model.Target{
					{model.TargetObject(mustPermanentNamed(t, g, 1, "Serra Angel").ID)},
					{model.TargetObject(mustPermanentNamed(t, g, 1, "Glorious Anthem").ID)},
				},
				Paid: []model.ObjectID{mustPermanentNamed(t, g, tc.controller, tc.tapped).ID},
			})

			if !errors.Is(err, engine.ErrIllegalPaid) {
				t.Errorf("CastSpell() = %v, want %v", err, engine.ErrIllegalPaid)
			}
		})
	}
}

// TestCollectiveEffortCastOptionsListTheCreaturesToTapForItsModes checks that the creatures escalate taps are listed for the modes chosen (601.2b, 702.120a).
func TestCollectiveEffortCastOptionsListTheCreaturesToTapForItsModes(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Collective Effort", []string{"Plains", "Plains", "Plains"},
		append(opponents("Serra Angel", "Glorious Anthem"), permanentsNamed("Hill Giant", "Grizzly Bears")...)...))

	options := g.CastOptions(0, g.Hand(0)[0], engine.CastChoices{Modes: []int{0, 1, 2}})

	if got, want := names(g, options.Paid), []string{"Hill Giant", "Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("CastOptions().Paid = %q, want %q", got, want)
	}
}

// TestCollectiveEffortWithOneModeTapsNoCreature checks that the first mode is free of escalate (702.120a).
func TestCollectiveEffortWithOneModeTapsNoCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Collective Effort", []string{"Plains", "Plains", "Plains"},
		append(opponents("Glorious Anthem"), permanentsNamed("Hill Giant")...)...))

	mustCastAt(t, g, mustPermanentNamed(t, g, 1, "Glorious Anthem").ID, 1)

	if got := tappedPermanents(g); got != 3 {
		t.Errorf("tappedPermanents() = %d, want the 3 Plains alone", got)
	}
}

// TestCollectiveEffortCannotBeCastWithMoreModesThanCreaturesToTap checks that escalate is part of the total cost, which is paid whole or not at all (601.2h, 702.120a).
func TestCollectiveEffortCannotBeCastWithMoreModesThanCreaturesToTap(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, spellStart("Collective Effort", []string{"Plains", "Plains", "Plains"},
		append(opponents("Serra Angel", "Glorious Anthem"), permanentsNamed("Hill Giant")...)...))

	choices := engine.CastChoices{
		Modes: []int{0, 1, 2},
		Targets: [][]model.Target{
			{model.TargetObject(mustPermanentNamed(t, g, 1, "Serra Angel").ID)},
			{model.TargetObject(mustPermanentNamed(t, g, 1, "Glorious Anthem").ID)},
			{model.TargetPlayer(0)},
		},
		Paid: []model.ObjectID{mustPermanentNamed(t, g, 0, "Hill Giant").ID},
	}
	if err := g.CastSpell(0, g.Hand(0)[0], choices); err == nil {
		t.Error("CastSpell() returned no error, want one: one creature to tap for two extra modes")
	}
}
