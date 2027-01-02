package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// razorlashInGraveyard is player 0's main phase with Razorlash Transmogrant in their graveyard, the Swamps, and each player's Command Towers, nonbasic lands that make no mana without a commander.
func razorlashInGraveyard(t *testing.T, swamps int, towers ...int) *engine.Game {
	t.Helper()

	s := engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: make([]engine.PlayerStart, len(towers))}
	s.Battlefield = permanentsNamed(slices.Repeat([]string{"Swamp"}, swamps)...)
	for p, n := range towers {
		s.Players[p] = engine.PlayerStart{Life: 20}
		for range n {
			s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Command Tower", Owner: model.PlayerID(p), EnteredUnder: model.PlayerID(p)})
		}
	}
	s.Players[0].Graveyard = []string{"Razorlash Transmogrant"}
	return mustGameAt(t, s)
}

// TestRazorlashTransmograntReturnsForLessAgainstFourNonbasicLands checks "{4}{B}{B}: Return this card from your graveyard to the battlefield with a +1/+1 counter on it.
// This ability costs {4} less to activate if an opponent controls four or more nonbasic lands.": one opponent does, not the opponents together, nor its controller.
func TestRazorlashTransmograntReturnsForLessAgainstFourNonbasicLands(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		towers []int
		want   bool
	}{
		{name: "one opponent with four", towers: []int{0, 4}, want: true},
		{name: "one opponent with three", towers: []int{0, 3}},
		{name: "two opponents with two each", towers: []int{0, 2, 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := razorlashInGraveyard(t, 2, tc.towers...)

			err := g.ActivateAbility(0, g.Graveyard(0)[0], 1, engine.CastChoices{}) // {B}{B}, with two Swamps

			if got := err == nil; got != tc.want {
				t.Fatalf("ActivateAbility(Razorlash Transmogrant) = %v, want activated %t", err, tc.want)
			}
			if !tc.want {
				return
			}
			mustResolveStack(t, g)
			razorlash := mustPermanentNamed(t, g, 0, "Razorlash Transmogrant")
			if got := razorlash.Counters.Of(model.CounterKindPlusOnePlusOne); got != 1 {
				t.Errorf("Razorlash Transmogrant has %d +1/+1 counters, want 1", got)
			}
		})
	}
}

// TestRazorlashTransmograntCostsSixInAll pays {4}{B}{B} in full, its controller's own Command Towers, four of them, giving no reduction.
func TestRazorlashTransmograntCostsSixInAll(t *testing.T) {
	t.Parallel()

	g := razorlashInGraveyard(t, 6, 4, 0)

	if err := g.ActivateAbility(0, g.Graveyard(0)[0], 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(Razorlash Transmogrant) with six lands returned unexpected error: %v", err)
	}
	if tapped := slices.DeleteFunc(g.Permanents(0), func(id model.ObjectID) bool { return !mustObject(t, g, id).Tapped }); len(tapped) != 6 {
		t.Errorf("tapped %d lands, want 6", len(tapped))
	}
}

// TestRazorlashTransmograntCantBlockNorActivateOnTheBattlefield checks "This creature can't block.", and that the ability functions in the graveyard alone (113.6m).
func TestRazorlashTransmograntCantBlockNorActivateOnTheBattlefield(t *testing.T) {
	t.Parallel()

	g, _, defending := mustAttackedGame(t, []string{"Grizzly Bears"}, []string{"Razorlash Transmogrant", "Hill Giant"})

	if err := g.DeclareBlockers(1, []model.Block{{Blocker: defending[0], Attacker: g.Permanents(0)[0]}}); !errors.Is(err, engine.ErrCantBlock) {
		t.Errorf("DeclareBlockers(Razorlash Transmogrant) = %v, want ErrCantBlock", err)
	}
	if err := g.DeclareBlockers(1, nil); err != nil {
		t.Fatalf("DeclareBlockers(1, none) returned unexpected error: %v", err)
	}
	mustPass(t, g, 0)
	if err := g.ActivateAbility(1, defending[0], 1, engine.CastChoices{}); !errors.Is(err, engine.ErrNotFunctioning) {
		t.Errorf("ActivateAbility on the battlefield = %v, want ErrNotFunctioning", err)
	}
}
