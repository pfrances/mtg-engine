package engine_test

import (
	"errors"
	"slices"
	"strconv"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// loopedTrampler is an attacker of a loop, what it is given, and the toughness of the planeswalker creature it attacks.
type loopedTrampler struct {
	attacker  string
	given     model.KeywordSet
	toughness int
}

// dreadmaws returns n Colossal Dreadmaws, each attacking a 0/6 planeswalker.
func dreadmaws(n int) []loopedTrampler {
	return slices.Repeat([]loopedTrampler{{attacker: "Colossal Dreadmaw", toughness: 6}}, n)
}

// dreadmawAtTwo is a Colossal Dreadmaw attacking a 0/2 planeswalker.
func dreadmawAtTwo() loopedTrampler {
	return loopedTrampler{attacker: "Colossal Dreadmaw", toughness: 2}
}

// TestRule510_1e_TramplersInALoopCountOnEachOther checks 510.1e, 702.19b: each of two or three Colossal Dreadmaws is blocked by the planeswalker the next one attacks, a 0/6.
// Each may assign all 6 to the planeswalker it attacks, as each blocker is assigned lethal damage by another Dreadmaw, but none after the first may then keep any for its blocker.
func TestRule510_1e_TramplersInALoopCountOnEachOther(t *testing.T) {
	t.Parallel()

	for _, n := range []int{2, 3} {
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			t.Parallel()

			g, walkers := mustAttackInALoop(t, engine.Deferring{}, dreadmaws(n))
			if got, want := mustLethalNumbers(t, g), []int{0}; !slices.Equal(got, want) {
				t.Errorf("damage each blocker must be assigned = %v, want %v", got, want)
			}
			mustChoose(t, g, divide(0, 6)...)
			for range n - 1 {
				if got, want := mustLethalNumbers(t, g), []int{0}; !slices.Equal(got, want) {
					t.Errorf("damage each blocker must be assigned = %v, want %v", got, want)
				}
				if err := g.Choose(g.WaitsOn().Player, divide(1, 5)); !errors.Is(err, engine.ErrIllegalChoice) {
					t.Errorf("Choose(divide(1, 5)) = %v, want %v", err, engine.ErrIllegalChoice)
				}
				mustChoose(t, g, divide(0, 6)...)
			}

			if got := len(g.Graveyard(0)); got != len(walkers) {
				t.Errorf("Graveyard(0) = %q, want every planeswalker, each assigned lethal damage", names(g, g.Graveyard(0)))
			}
		})
	}
}

// TestRule510_1e_DefaultChooserDividesALoopLegally checks 510.1e, 702.19b: DefaultChooser, asked after a Colossal Dreadmaw that counts on the others, makes it good.
func TestRule510_1e_DefaultChooserDividesALoopLegally(t *testing.T) {
	t.Parallel()

	first := true
	chooser := picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionAssignDamage && first {
			first = false
			return divide(0, 6)
		}
		chosen, _ := engine.DefaultChooser{}.Choose(v, c)
		return chosen
	}}
	g, _ := mustAttackInALoop(t, chooser, dreadmaws(3))

	if got := len(g.Graveyard(0)); got != 3 {
		t.Errorf("Graveyard(0) = %q, want every planeswalker, each assigned lethal damage", names(g, g.Graveyard(0)))
	}
}

// TestRule510_1e_ADivisionNoOtherCanMakeGoodIsRefused checks 510.1e, 702.19b: a Colossal Dreadmaw blocked by a 0/5 planeswalker and Grizzly Bears attacks a 0/2 one, which blocks
// a Hill Giant with trample that attacks the first. What the Giant can assign depends on what the Dreadmaw leaves it to assign its blocker: with 1 on the 0/2, the Giant keeps 1
// for it and assigns 2 to the 0/5, too few with the Dreadmaw's 2, though each blocker is assigned the damage the Dreadmaw must assign it.
func TestRule510_1e_ADivisionNoOtherCanMakeGoodIsRefused(t *testing.T) {
	t.Parallel()

	g, walkers := mustAttackInALoop(t, engine.Deferring{}, []loopedTrampler{dreadmawAtTwo(), {attacker: "Hill Giant", given: model.NewKeywordSet(model.KeywordTrample), toughness: 5}}, "Grizzly Bears")
	if got, want := mustLethalNumbers(t, g), []int{2, 2}; !slices.Equal(got, want) {
		t.Errorf("damage each blocker must be assigned = %v, want %v", got, want)
	}
	if err := g.Choose(g.WaitsOn().Player, divide(2, 3, 1)); !errors.Is(err, engine.ErrIllegalChoice) {
		t.Errorf("Choose(divide(2, 3, 1)) = %v, want %v", err, engine.ErrIllegalChoice)
	}
	mustChoose(t, g, divide(2, 2, 2)...)

	if got, want := mustLethalNumbers(t, g), []int{0}; !slices.Equal(got, want) {
		t.Errorf("damage each blocker must be assigned = %v, want %v", got, want)
	}
	if err := g.Choose(g.WaitsOn().Player, divide(1, 2)); !errors.Is(err, engine.ErrIllegalChoice) {
		t.Errorf("Choose(divide(1, 2)) = %v, want %v", err, engine.ErrIllegalChoice)
	}
	mustChoose(t, g, divide(0, 3)...)

	if got := g.Counters(walkers[1], model.CounterKindLoyalty); got != 15 {
		t.Errorf("loyalty counters on the planeswalker the Giant attacks = %d, want 15: 2 from the Dreadmaw that it blocks and 3 from the Giant", got)
	}
}

// TestRule510_1e_WhatAnAttackerHasAssignedIsWhatCounts checks 510.1e, 702.19b: once a Colossal Dreadmaw of a loop of two has assigned all 6 to its blocker, a 0/6 planeswalker
// the other attacks, the other can't assign any to it, as nothing is assigned to its own blocker: the first one's damage counts as assigned, not as it could have been.
func TestRule510_1e_WhatAnAttackerHasAssignedIsWhatCounts(t *testing.T) {
	t.Parallel()

	g, _ := mustAttackInALoop(t, engine.Deferring{}, dreadmaws(2))
	mustChoose(t, g, divide(6, 0)...)

	if got, want := mustLethalNumbers(t, g), []int{6}; !slices.Equal(got, want) {
		t.Errorf("damage each blocker must be assigned = %v, want %v", got, want)
	}
	if err := g.Choose(g.WaitsOn().Player, divide(0, 6)); !errors.Is(err, engine.ErrIllegalChoice) {
		t.Errorf("Choose(divide(0, 6)) = %v, want %v", err, engine.ErrIllegalChoice)
	}
	if err := g.Clone().Choose(g.WaitsOn().Player, divide(0, 6)); !errors.Is(err, engine.ErrIllegalChoice) { // a clone checks against what was assigned too
		t.Errorf("Choose on a clone(divide(0, 6)) = %v, want %v", err, engine.ErrIllegalChoice)
	}
	mustChoose(t, g, divide(6, 0)...)
}

// TestRule510_1e_ALoopThatAssignsNothingAtItsEndSupportsNoOne checks 510.1e, 702.19b: of three Colossal Dreadmaws in a loop, the last is blocked by the planeswalker the first attacks,
// a 0/30, so it can assign nothing to the one it attacks. The second then can't assign any to the one it attacks, nor the first: each keeps all for its blocker.
func TestRule510_1e_ALoopThatAssignsNothingAtItsEndSupportsNoOne(t *testing.T) {
	t.Parallel()

	tramplers := dreadmaws(3)
	tramplers[0].toughness = 30
	g, _ := mustAttackInALoop(t, engine.Deferring{}, tramplers)

	if got, want := mustLethalNumbers(t, g), []int{6}; !slices.Equal(got, want) {
		t.Errorf("damage each blocker must be assigned = %v, want %v", got, want)
	}
	if err := g.Choose(g.WaitsOn().Player, divide(0, 6)); !errors.Is(err, engine.ErrIllegalChoice) {
		t.Errorf("Choose(divide(0, 6)) = %v, want %v", err, engine.ErrIllegalChoice)
	}
}

// TestRule702_19b_AnAttackerWithoutTrampleIsNotCountedOnInALoop checks 510.1c, 702.19b: a Colossal Dreadmaw and a Hill Giant without trample each attack the other's blocker.
// The Giant assigns nothing to the planeswalker it attacks, so the Dreadmaw must assign lethal damage to its own blocker.
func TestRule702_19b_AnAttackerWithoutTrampleIsNotCountedOnInALoop(t *testing.T) {
	t.Parallel()

	g, _ := mustAttackInALoop(t, engine.Deferring{}, []loopedTrampler{dreadmawAtTwo(), {attacker: "Hill Giant", toughness: 5}})

	if got, want := mustLethalNumbers(t, g), []int{5}; !slices.Equal(got, want) {
		t.Errorf("damage each blocker must be assigned = %v, want %v", got, want)
	}
}

// TestRule510_4_ATramplerThatAssignsNoDamageInTheStepIsNotCountedOn checks 510.4, 702.19b: of two Colossal Dreadmaws in a loop, the first, given first strike, assigns its damage
// alone in the first combat damage step, so it must assign lethal damage to its blocker itself.
func TestRule510_4_ATramplerThatAssignsNoDamageInTheStepIsNotCountedOn(t *testing.T) {
	t.Parallel()

	tramplers := dreadmaws(2)
	tramplers[0].given = model.NewKeywordSet(model.KeywordFirstStrike)
	g, _ := mustAttackInALoop(t, engine.Deferring{}, tramplers)

	if got, want := mustLethalNumbers(t, g), []int{6}; !slices.Equal(got, want) {
		t.Errorf("damage each blocker must be assigned = %v, want %v", got, want)
	}
	if err := g.Choose(g.WaitsOn().Player, divide(0, 6)); !errors.Is(err, engine.ErrIllegalChoice) {
		t.Errorf("Choose(divide(0, 6)) = %v, want %v", err, engine.ErrIllegalChoice)
	}
}

// mustAttackInALoop has player 1 attack a planeswalker creature of player 0 with each attacker, in order. Each planeswalker blocks the attacker of the one before it,
// so the first is blocked by the second's planeswalker, and the last by the first's; the creatures named in beside block the first attacker too.
// The combat damage step has begun. It returns the planeswalkers.
func mustAttackInALoop(t *testing.T, chooser engine.Chooser, tramplers []loopedTrampler, beside ...string) (g *engine.Game, walkers []model.ObjectID) {
	t.Helper()

	g = newPlayerGame(t, 1, chooser)
	var attacks []model.Attack
	for i, tr := range tramplers {
		attacker := engine.PutOntoBattlefield(g, 1, tr.attacker)
		engine.GiveUntilEndOfTurn(g, attacker, tr.given)
		walkers = append(walkers, putCreatureWalker(g, "Test Walker "+string(rune('A'+i)), tr.toughness))
		attacks = append(attacks, model.Attack{Attacker: attacker, Defender: 0, Planeswalker: walkers[i]})
	}
	var blocks []model.Block
	for i, a := range attacks {
		blocks = append(blocks, model.Block{Blocker: walkers[(i+1)%len(walkers)], Attacker: a.Attacker})
	}
	for _, name := range beside {
		blocks = append(blocks, model.Block{Blocker: engine.PutOntoBattlefield(g, 0, name), Attacker: attacks[0].Attacker})
	}
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, attacks...)
	passAll(t, g) // declare attackers
	mustDeclareBlockers(t, g, 0, blocks...)
	passAll(t, g) // combat damage
	return g, walkers
}

// mustLethalNumbers returns, for the division of combat damage the game waits for, the numbers of its blockers, the options before the last.
func mustLethalNumbers(t *testing.T, g *engine.Game) []int {
	t.Helper()

	c, ok := engine.Waiting(g)
	if !ok || c.Purpose.Action != model.ActionAssignDamage {
		t.Fatalf("Waiting() = %+v, %t, want a division of combat damage", c, ok)
	}
	var numbers []int
	for _, o := range c.Options[:len(c.Options)-1] {
		numbers = append(numbers, o.Number)
	}
	return numbers
}

// divide returns the options chosen that assign the amounts to the options in order.
func divide(amounts ...int) []int {
	var chosen []int
	for i, n := range amounts {
		chosen = append(chosen, slices.Repeat([]int{i}, n)...)
	}
	return chosen
}
