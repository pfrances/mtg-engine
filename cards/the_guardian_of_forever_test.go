package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// guardianStart is a start of player 0's main phase with The Guardian of Forever, the lands for its ability and the other permanents on the battlefield.
func guardianStart(more ...engine.Permanent) engine.Start {
	plains := engine.Permanent{Card: "Plains"}
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Island")},
			{Life: 20, Library: engine.NewLibrary("Island")},
		},
		Battlefield: append([]engine.Permanent{{Card: "The Guardian of Forever"}, plains, plains, plains, plains}, more...),
	}
}

// activateGuardian has player 0 activate "{4}, Sacrifice another nontoken creature: Return that card ...", sacrificing their permanent with the name.
func activateGuardian(t *testing.T, g *engine.Game, sacrificed string) error {
	t.Helper()

	guardian := mustPermanentNamed(t, g, 0, "The Guardian of Forever").ID
	return g.ActivateAbility(0, guardian, 0, engine.CastChoices{Paid: []model.ObjectID{mustPermanentNamed(t, g, 0, sacrificed).ID}})
}

// mustPassToEndStepAndResolve passes to the end step of the turn under way, and resolves what triggered as it began.
func mustPassToEndStepAndResolve(t *testing.T, g *engine.Game) {
	t.Helper()

	mustPassTo(t, g, g.Turn(), model.StepEnd)
	mustResolveStack(t, g)
}

// TestTheGuardianOfForeverReturnsTheSacrificedCardAtTheNextEndStep checks "{4}, Sacrifice another nontoken creature: Return that card to the battlefield under its
// owner's control at the beginning of the next end step.": the ability finds the card its cost moved, to a graveyard or, by Rest in Peace, to exile (400.7j).
func TestTheGuardianOfForeverReturnsTheSacrificedCardAtTheNextEndStep(t *testing.T) {
	t.Parallel()

	bears := engine.Permanent{Card: "Grizzly Bears"}
	for name, tc := range map[string]struct {
		more  []engine.Permanent
		owner model.PlayerID // of the Grizzly Bears
	}{
		"its own creature":          {more: []engine.Permanent{bears}},
		"a creature another owns":   {more: []engine.Permanent{{Card: "Grizzly Bears", Owner: 1}}, owner: 1},
		"a card that went to exile": {more: []engine.Permanent{bears, {Card: "Rest in Peace"}}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, guardianStart(tc.more...))
			if err := activateGuardian(t, g, "Grizzly Bears"); err != nil {
				t.Fatalf("ActivateAbility(The Guardian of Forever) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)

			if got := names(g, g.Permanents(tc.owner)); slices.Contains(got, "Grizzly Bears") {
				t.Fatalf("Permanents(%d) = %q before the end step, want no Grizzly Bears", tc.owner, got)
			}

			mustPassToEndStepAndResolve(t, g)

			if got := names(g, g.Permanents(tc.owner)); !slices.Contains(got, "Grizzly Bears") {
				t.Errorf("Permanents(%d) = %q, want Grizzly Bears among them", tc.owner, got)
			}
		})
	}
}

// TestTheGuardianOfForeverReturnsOnlyTheObjectItsCostMadeOfTheCreature checks "that card": a commander its owner puts into the command zone as state-based
// actions are checked (903.9a) is a new object (400.7), which the ability doesn't find; one they leave in the graveyard returns.
func TestTheGuardianOfForeverReturnsOnlyTheObjectItsCostMadeOfTheCreature(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		chooser engine.Chooser
		returns bool
	}{
		"moved to the command zone": {},
		"left in the graveyard":     {chooser: decliner{declined: []model.Action{model.ActionReturnToCommandZone}}, returns: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			start := guardianStart(engine.Permanent{Card: "Tobias Andrion"})
			for i := range start.Players {
				start.Players[i].Commanders = []engine.Commander{{Card: "Tobias Andrion"}}
			}
			g := mustGameOfFormatAt(t, model.FormatCommander, tc.chooser, start)
			if err := activateGuardian(t, g, "Tobias Andrion"); err != nil {
				t.Fatalf("ActivateAbility(The Guardian of Forever) returned unexpected error: %v", err)
			}
			mustResolveStack(t, g)
			mustPassToEndStepAndResolve(t, g)

			if got := slices.Contains(names(g, g.Permanents(0)), "Tobias Andrion"); got != tc.returns {
				t.Errorf("Tobias Andrion is on the battlefield = %t, want %t", got, tc.returns)
			}
		})
	}
}

// TestTheGuardianOfForeverSacrificesAnotherNontokenCreature checks "Sacrifice another nontoken creature": neither itself nor a token pays it (118.3).
func TestTheGuardianOfForeverSacrificesAnotherNontokenCreature(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, guardianStart(engine.Permanent{Card: "Grizzly Bears", Token: true}))

	for _, name := range []string{"The Guardian of Forever", "Grizzly Bears"} {
		if err := activateGuardian(t, g, name); err == nil {
			t.Errorf("ActivateAbility(The Guardian of Forever, sacrificing %s) returned no error, want one", name)
		}
	}
}
