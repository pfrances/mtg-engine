package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// returnToDustStart is a start at the step of the turn of the player, with Return to Dust in player 0's hand, the lands to cast it and two artifacts of the opponent's.
func returnToDustStart(active model.PlayerID, step model.Step) engine.Start {
	plains := engine.Permanent{Card: "Plains"}
	return engine.Start{
		Turn: 3, Step: step, Active: active,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Return to Dust"}, Library: engine.NewLibrary("Island")},
			{Life: 20, Library: engine.NewLibrary("Island")},
		},
		Battlefield: []engine.Permanent{plains, plains, plains, plains, {Card: "Sol Ring", Owner: 1, EnteredUnder: 1}, {Card: "Mind Stone", Owner: 1, EnteredUnder: 1}},
	}
}

// castReturnToDust has player 0 cast Return to Dust at the artifacts of the opponent's named.
func castReturnToDust(t *testing.T, g *engine.Game, names ...string) error {
	t.Helper()

	var targets []model.Target
	for _, name := range names {
		targets = append(targets, model.TargetObject(mustPermanentNamed(t, g, 1, name).ID))
	}
	return g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{targets}})
}

// TestReturnToDustExilesAnotherTargetDuringItsCastersMainPhase checks "If you cast this spell during your main phase, you may exile up to one other target artifact or
// enchantment.": both main phases are one (505.1a), and the second target is one that may be left out.
func TestReturnToDustExilesAnotherTargetDuringItsCastersMainPhase(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		step    model.Step
		targets []string
	}{
		"precombat main, two":  {step: model.StepPrecombatMain, targets: []string{"Sol Ring", "Mind Stone"}},
		"postcombat main, two": {step: model.StepPostcombatMain, targets: []string{"Sol Ring", "Mind Stone"}},
		"main, one":            {step: model.StepPrecombatMain, targets: []string{"Mind Stone"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, returnToDustStart(0, tc.step))

			if err := castReturnToDust(t, g, tc.targets...); err != nil {
				t.Fatalf("CastSpell(Return to Dust, %q) returned unexpected error: %v", tc.targets, err)
			}
			mustResolveStack(t, g)

			if got := names(g, g.Exile()); !slices.Equal(got, tc.targets) {
				t.Errorf("exile = %q, want %q", got, tc.targets)
			}
		})
	}
}

// TestReturnToDustHasOneTargetOutsideItsCastersMainPhase checks that the other target can't be chosen unless the spell is cast during the caster's own main phase (601.2c),
// and that the one that is left is exiled.
func TestReturnToDustHasOneTargetOutsideItsCastersMainPhase(t *testing.T) {
	t.Parallel()

	for name, start := range map[string]engine.Start{
		"their upkeep":              returnToDustStart(0, model.StepUpkeep),
		"their end step":            returnToDustStart(0, model.StepEnd),
		"an opponent's main phase":  returnToDustStart(1, model.StepPrecombatMain),
		"an opponent's second main": returnToDustStart(1, model.StepPostcombatMain),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, start)
			if start.Active != 0 {
				mustPass(t, g, 1)
			}

			if err := castReturnToDust(t, g, "Sol Ring", "Mind Stone"); err == nil {
				t.Errorf("CastSpell(Return to Dust, two targets) returned no error, want one")
			}
			if err := castReturnToDust(t, g, "Sol Ring"); err != nil {
				t.Fatalf("CastSpell(Return to Dust, one target) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got, want := names(g, g.Exile()), []string{"Sol Ring"}; !slices.Equal(got, want) {
				t.Errorf("exile = %q, want %q", got, want)
			}
		})
	}
}

// TestReturnToDustCantTargetTheSameObjectAsTheOther checks "up to one other target": the two are different objects (601.2c).
func TestReturnToDustCantTargetTheSameObjectAsTheOther(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, returnToDustStart(0, model.StepPrecombatMain))

	if err := castReturnToDust(t, g, "Sol Ring", "Sol Ring"); err == nil {
		t.Errorf("CastSpell(Return to Dust, the same target twice) returned no error, want one")
	}
}

// TestReturnToDustHasNoMoreThanTwoTargetsAndNoFewerThanOne checks "Exile target artifact or enchantment" and "up to one other" (601.2c).
func TestReturnToDustHasNoMoreThanTwoTargetsAndNoFewerThanOne(t *testing.T) {
	t.Parallel()

	for name, targets := range map[string][]string{
		"none":  nil,
		"three": {"Sol Ring", "Mind Stone", "Thought Vessel"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			start := returnToDustStart(0, model.StepPrecombatMain)
			start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Thought Vessel", Owner: 1, EnteredUnder: 1})
			g := mustGameAt(t, start)

			if err := castReturnToDust(t, g, targets...); err == nil {
				t.Errorf("CastSpell(Return to Dust, %q) returned no error, want one", targets)
			}
		})
	}
}
