package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// scriptedTargets chooses, for each choice of targets in turn, the players and objects named, and records what each offered.
type scriptedTargets struct {
	answers [][]choices.Option
	offered *[][]choices.Option
}

func (tg scriptedTargets) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionTarget {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	answer := tg.answers[len(*tg.offered)]
	*tg.offered = append(*tg.offered, c.Options)
	var chosen []int
	for _, o := range answer {
		chosen = append(chosen, slices.Index(c.Options, o))
	}
	return chosen, true
}

// TestDrakusethDealsDamageToAnyTargetAndUpToTwoOthers checks "Whenever Drakuseth attacks, Drakuseth deals 4 damage to any target and 3 damage to each of up to two other targets.".
func TestDrakusethDealsDamageToAnyTargetAndUpToTwoOthers(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, engine.Permanent{Card: "Drakuseth, Maw of Flames"}))
	drakuseth := g.Permanents(0)[0]
	opponent := choices.Option{Kind: choices.OptionKindPlayer, Player: 1}
	you := choices.Option{Kind: choices.OptionKindPlayer, Player: 0}
	offered := [][]choices.Option{}
	g.SetChooser(scriptedTargets{answers: [][]choices.Option{{opponent}, {you}}, offered: &offered})

	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustAttack(t, g, drakuseth)
	mustResolveStack(t, g)

	if got := [2]int{mustPlayer(t, g, 1).Life, mustPlayer(t, g, 0).Life}; got != [2]int{20 - 4, 20 - 3} {
		t.Errorf("life of players 1 and 0 = %v, want 4 damage to the first and 3 to the second", got)
	}
	if len(offered) != 2 || slices.Contains(offered[1], opponent) {
		t.Errorf("offered = %v, want the second choice without the player chosen first", offered)
	}
}
