package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule702_88a_ACardWithReboundIsExiledAsItResolvesAndCastAgainAtTheNextUpkeep checks "Rebound" on each card that has it.
func TestRule702_88a_ACardWithReboundIsExiledAsItResolvesAndCastAgainAtTheNextUpkeep(t *testing.T) {
	t.Parallel()

	tests := []struct {
		card   string
		modes  []int
		target string // your permanent's name; "opponent" for the other player, and "" for none
	}{
		{card: "Fantastic Elasticity", modes: []int{0}, target: "Grizzly Bears"},
		{card: "Flame On!", target: "Grizzly Bears"},
		{card: "Invisible Force Field", target: "Grizzly Bears"},
		{card: "It's Clobberin' Time!", modes: []int{1}, target: "Mind Stone"},
		{card: "Quantum Misalignment", target: "Grizzly Bears"},
		{card: "Recurring Insight", target: "opponent"},
		{card: "Terramorph"},
	}
	for _, c := range tests {
		lands := append(lands("Island", 6), append(lands("Plains", 2), append(lands("Mountain", 5), lands("Forest", 4)...)...)...)
		s := mainPhase([]string{c.card}, with(append(theirs("Hill Giant"), lands...), "Grizzly Bears", "Mind Stone")...)
		g := mustGameAt(t, s)

		choices := engine.CastChoices{Modes: c.modes}
		switch c.target {
		case "":
		case "opponent":
			choices.Targets = [][]model.Target{{model.TargetPlayer(1)}}
		default:
			choices.Targets = [][]model.Target{{model.TargetObject(mustPermanentNamed(t, g, 0, c.target).ID)}}
		}
		if err := g.CastSpell(0, g.Hand(0)[0], choices); err != nil {
			t.Fatalf("%s: CastSpell() returned unexpected error: %v", c.card, err)
		}
		mustResolveStack(t, g)
		if got := names(g, g.Exile()); !slices.Equal(got, []string{c.card}) {
			t.Fatalf("%s: Exile() after it resolved = %q, want the card", c.card, got)
		}
		mustPassTo(t, g, 5, model.StepUpkeep)
		mustResolveStack(t, g)

		if got := names(g, g.Exile()); len(got) != 0 {
			t.Errorf("%s: Exile() after the next upkeep = %q, want it cast from there", c.card, got)
		}
	}
}
