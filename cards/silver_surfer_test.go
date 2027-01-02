package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// Player 2's Grizzly Bears is the target: Silver Surfer, of player 0, deals combat damage to player 1.
func TestSilverSurferHasTheTargetCreatureAttackThatPlayerUntilTheEndOfYourNextTurn(t *testing.T) {
	t.Parallel()

	library := []string{"Island", "Island", "Island", "Island"}
	g := mustGameAt(t, engine.Start{
		Turn: 4, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(library...)}, {Life: 20, Library: engine.NewLibrary(library...)}, {Life: 20, Library: engine.NewLibrary(library...)}},
		Battlefield: []engine.Permanent{{Card: "Grizzly Bears", Owner: 2, EnteredUnder: 2}, {Card: "Silver Surfer, Galactus's Herald"}},
	})
	bears, surfer := model.ObjectID(1), model.ObjectID(2)
	mustReachDeclareAttackersOfTurn(t, g, 4)
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: surfer, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers(0, Silver Surfer) returned unexpected error: %v", err)
	}
	for g.Step() != model.StepPostcombatMain {
		if q, _ := g.Question(); q.Kind == engine.QuestionKindBlockers {
			if err := g.DeclareBlockers(q.Player, nil); err != nil {
				t.Fatalf("DeclareBlockers(%d, nothing) returned unexpected error: %v", q.Player, err)
			}
			continue
		}
		passRound(t, g)
	}

	mustReachDeclareAttackersOfTurn(t, g, 6) // player 2's
	want := []model.Attack{{Attacker: bears, Defender: 1}}
	if got := g.AttackOptions(2); !slices.Equal(got, want) {
		t.Errorf("AttackOptions(2) = %+v, want %+v", got, want)
	}
	for _, attacks := range [][]model.Attack{nil, {{Attacker: bears, Defender: 0}}} {
		if err := g.DeclareAttackers(2, attacks); !errors.Is(err, engine.ErrUnobeyedRequirement) {
			t.Errorf("DeclareAttackers(2, %+v) = %v, want ErrUnobeyedRequirement", attacks, err)
		}
	}
	if err := g.DeclareAttackers(2, want); err != nil {
		t.Fatalf("DeclareAttackers(2, %+v) returned unexpected error: %v", want, err)
	}

	mustReachDeclareAttackersOfTurn(t, g, 9) // player 2's next, after the end of player 0's next turn
	if g.MustAttack(bears) {
		t.Error("MustAttack(Grizzly Bears) = true after the end of player 0's next turn, want false")
	}
}

// mustReachDeclareAttackersOfTurn passes priority, declaring nothing on the way, until the declare attackers step of the turn waits on its player.
func mustReachDeclareAttackersOfTurn(t *testing.T, g *engine.Game, turn int) {
	t.Helper()

	for range 200 {
		switch q, _ := g.Question(); {
		case q.Kind == engine.QuestionKindAttackers && g.Turn() == turn:
			return
		case q.Kind == engine.QuestionKindAttackers:
			if err := g.DeclareAttackers(q.Player, nil); err != nil {
				t.Fatalf("DeclareAttackers(%d, nothing) on turn %d returned unexpected error: %v", q.Player, g.Turn(), err)
			}
		case q.Kind == engine.QuestionKindBlockers:
			if err := g.DeclareBlockers(q.Player, nil); err != nil {
				t.Fatalf("DeclareBlockers(%d, nothing) returned unexpected error: %v", q.Player, err)
			}
		default:
			passRound(t, g)
		}
	}
	t.Fatalf("Turn(), Step() = %d, %v after 200 moves, want the declare attackers step of turn %d", g.Turn(), g.Step(), turn)
}
