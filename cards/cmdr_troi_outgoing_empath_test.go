package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

func TestCmdrTroiCopiesTheSpellTheOpponentCastsAndMayChooseNewTargets(t *testing.T) {
	t.Parallel()

	g := mustActivateTroiInPlayer1sTurn(t, "Fiery Temper")

	if got, want := [2]int{mustPlayer(t, g, 0).Life, mustPlayer(t, g, 1).Life}, [2]int{17, 17}; got != want {
		t.Errorf("life totals = %v, want %v: the spell deals 3 damage to player 0, its copy to player 1", got, want)
	}
	if got := len(g.Hand(0)); got != 0 {
		t.Errorf("len(Hand(0)) = %d, want 0: a spell was cast", got)
	}
	if troi := mustPermanentNamed(t, g, 0, "Cmdr. Troi, Outgoing Empath"); !troi.Tapped {
		t.Errorf("Cmdr. Troi is untapped, want tapped as the cost of its ability")
	}
}

func TestCmdrTroiDrawsACardWhenNoSpellIsCast(t *testing.T) {
	t.Parallel()

	g := mustActivateTroiInPlayer1sTurn(t, "Island")

	if got := len(g.Hand(0)); got != 1 {
		t.Errorf("len(Hand(0)) = %d, want 1", got)
	}
}

func TestCmdrTroiTargetsOnlyAnOpponentWhoseTurnItIs(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 2, Active: 1, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 20}},
		Battlefield: permanentsNamed("Cmdr. Troi, Outgoing Empath"),
	})
	mustPass(t, g, 1)
	mustPass(t, g, 2)
	troi := mustPermanentNamed(t, g, 0, "Cmdr. Troi, Outgoing Empath")

	for _, p := range []model.PlayerID{0, 2} {
		if err := g.ActivateAbility(0, troi.ID, 0, engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(p)}}}); err == nil {
			t.Errorf("ActivateAbility targeting player %d = nil, want an error: it isn't an opponent whose turn it is", p)
		}
	}
	if err := g.ActivateAbility(0, troi.ID, 0, engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(1)}}}); err != nil {
		t.Errorf("ActivateAbility targeting player 1 returned unexpected error: %v", err)
	}
}

func TestCmdrTroiDoesNotTargetItsControllerOnTheirTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: permanentsNamed("Cmdr. Troi, Outgoing Empath"),
	})
	troi := mustPermanentNamed(t, g, 0, "Cmdr. Troi, Outgoing Empath")

	for p := range model.PlayerID(2) {
		if err := g.ActivateAbility(0, troi.ID, 0, engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(p)}}}); err == nil {
			t.Errorf("ActivateAbility targeting player %d = nil, want an error: it isn't an opponent whose turn it is", p)
		}
	}
}

// mustActivateTroiInPlayer1sTurn is a game in player 1's main phase, player 1 holding the cards, in which Troi's ability of player 0, targeting player 1, has resolved
// with the players choosing as [atTheOtherPlayer] does, and the stack after it too.
func mustActivateTroiInPlayer1sTurn(t *testing.T, hand ...string) *engine.Game {
	t.Helper()

	g := mustGameChoosingAt(t, atTheOtherPlayer{}, engine.Start{
		Turn: 2, Active: 1, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island")}, {Life: 20, Hand: hand}},
		Battlefield: permanentsNamed("Cmdr. Troi, Outgoing Empath"),
	})
	mustPass(t, g, 1)
	troi := mustPermanentNamed(t, g, 0, "Cmdr. Troi, Outgoing Empath")
	if err := g.ActivateAbility(0, troi.ID, 0, engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(1)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Cmdr. Troi) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	return g
}

// atTheOtherPlayer is a Chooser with which player 1 alone casts when they may, and each player targets the other of two.
type atTheOtherPlayer struct{}

func (atTheOtherPlayer) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionCast {
		if c.Player != 1 {
			return nil, true
		}
		return []int{0}, true
	}
	if c.Purpose.Action == model.ActionTarget {
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Kind == choices.OptionKindPlayer && o.Player != c.Player })}, true
	}
	return engine.DefaultChooser{}.Choose(v, c)
}
