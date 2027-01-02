package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestLieutenantSuluExploresWhenHeBecomesTapped checks "Whenever Lieutenant Sulu becomes tapped, he explores.": attacking taps him (508.1f).
func TestLieutenantSuluExploresWhenHeBecomesTapped(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepDeclareAttackers,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island")}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Lieutenant Hikaru Sulu"}},
	})
	sulu := g.Permanents(0)[0]

	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: sulu, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers(0, Lieutenant Sulu) returned unexpected error: %v", err)
	}
	passRound(t, g)
	mustResolveStack(t, g)

	if got := names(g, g.Hand(0)); !slices.Equal(got, []string{"Island"}) {
		t.Errorf("Hand(0) after Lieutenant Sulu attacked = %v, want %v", got, []string{"Island"})
	}
}

// TestLieutenantSulusControllerPutsTheCounter checks "Otherwise, put a +1/+1 counter on this creature": player 1 attacks with the Lieutenant Sulu player 0 owns, so
// player 1 puts the counter, which their Vorinclex, Monstrous Raider doubles.
func TestLieutenantSulusControllerPutsTheCounter(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 4, Active: 1, Step: model.StepDeclareAttackers,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20, Library: engine.NewLibrary("Grizzly Bears")}},
		Battlefield: []engine.Permanent{
			{Card: "Lieutenant Hikaru Sulu", EnteredUnder: 1},
			{Card: "Vorinclex, Monstrous Raider", Owner: 1, EnteredUnder: 1},
		},
	})
	sulu := g.Permanents(1)[0]

	if err := g.DeclareAttackers(1, []model.Attack{{Attacker: sulu, Defender: 0}}); err != nil {
		t.Fatalf("DeclareAttackers(1, Lieutenant Sulu) returned unexpected error: %v", err)
	}
	passRound(t, g)
	mustResolveStack(t, g)

	if got := mustObject(t, g, sulu).Counters.Of(model.CounterKindPlusOnePlusOne); got != 2 {
		t.Errorf("+1/+1 counters on Lieutenant Sulu = %d, want 2", got)
	}
}

// TestLieutenantSuluCantActivateWithoutItsCostOrACreatureToTarget checks "{2}{U}: Target creature can't be blocked this turn.".
func TestLieutenantSuluCantActivateWithoutItsCostOrACreatureToTarget(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		islands int
		target  int // the index among player 0's permanents: Sulu, then the Islands
		want    error
	}{
		"two_mana":      {islands: 2, target: 0, want: engine.ErrNotEnoughMana},
		"a_land_target": {islands: 3, target: 1, want: engine.ErrIllegalTarget},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			battlefield := []engine.Permanent{{Card: "Lieutenant Hikaru Sulu"}}
			for range tc.islands {
				battlefield = append(battlefield, engine.Permanent{Card: "Island"})
			}
			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
				Battlefield: battlefield,
			})
			sulu, target := g.Permanents(0)[0], g.Permanents(0)[tc.target]

			err := g.ActivateAbility(0, sulu, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(target)}}})

			if !errors.Is(err, tc.want) {
				t.Errorf("ActivateAbility(0, Lieutenant Sulu, 1) error = %v, want %v", err, tc.want)
			}
		})
	}
}

// TestLieutenantSuluMakesTheTargetCreatureUnblockableThisTurn checks "{2}{U}: Target creature can't be blocked this turn.": Hill Giant can block it on a later turn.
func TestLieutenantSuluMakesTheTargetCreatureUnblockableThisTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island")}, {Life: 20, Library: engine.NewLibrary("Island")}},
		Battlefield: []engine.Permanent{
			{Card: "Lieutenant Hikaru Sulu"},
			{Card: "Grizzly Bears"},
			{Card: "Hill Giant"}, // attacks along, so that there is a block to declare
			{Card: "Island"}, {Card: "Island"}, {Card: "Island"},
			{Card: "Hill Giant", Owner: 1, EnteredUnder: 1},
		},
	})
	permanents := g.Permanents(0)
	sulu, bears, attackingGiant, giant := permanents[0], permanents[1], permanents[2], g.Permanents(1)[0]

	if err := g.ActivateAbility(0, sulu, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Lieutenant Sulu, 1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: bears, Defender: 1}, {Attacker: attackingGiant, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers(0, Grizzly Bears) returned unexpected error: %v", err)
	}
	passRound(t, g)

	if err := g.DeclareBlockers(1, []model.Block{{Blocker: giant, Attacker: bears}}); !errors.Is(err, engine.ErrCantBlock) {
		t.Errorf("DeclareBlockers(1, Hill Giant blocking Grizzly Bears) error = %v, want %v", err, engine.ErrCantBlock)
	}
	if err := g.DeclareBlockers(1, nil); err != nil {
		t.Fatalf("DeclareBlockers(1, nothing) returned unexpected error: %v", err)
	}
	mustPassTo(t, g, 5, model.StepDeclareAttackers)
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: bears, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers(0, Grizzly Bears) on the next turn returned unexpected error: %v", err)
	}
	passRound(t, g)

	if err := g.DeclareBlockers(1, []model.Block{{Blocker: giant, Attacker: bears}}); err != nil {
		t.Errorf("DeclareBlockers(1, Hill Giant blocking Grizzly Bears) on the next turn error = %v, want none", err)
	}
}
