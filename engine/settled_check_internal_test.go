package engine

import (
	"testing"

	"mtg-engine/engine/choices"
)

// TestChecksTellAnUnsettledAct checks that a game with a report is told of an act that ends with a change to what the layers read that closed no batch (#248):
// as the act ends, whether the game keeps what it takes to do it again or not, and as the act goes on when it waited for a choice in the middle of its batch,
// not as it stopped there. The white-box act changes what the layers read without closing a batch, which no act of the engine does.
func TestChecksTellAnUnsettledAct(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		unreplayable, waits bool
	}{
		"replayable":           {},
		"unreplayable":         {unreplayable: true},
		"waiting for a choice": {waits: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var told reports
			g := mustFingerprintedGameChecked(t, Checks{Report: told.add})
			g.driver.unreplayable = test.unreplayable
			if test.waits {
				g.driver.chooser = Deferring{}
			}
			if err := g.act(changingUnsettled{waits: test.waits}); err != nil {
				t.Fatalf("act() returned unexpected error: %v", err)
			}
			if test.waits {
				if got := told.count(errUnsettled); got != 0 {
					t.Errorf("told %d times of the game unsettled as the act waits for a choice, want none", got)
				}
				if err := g.Choose(g.waiting.Player, []int{0}); err != nil {
					t.Fatalf("Choose([0]) returned unexpected error: %v", err)
				}
			}
			if got := told.count(errUnsettled); got != 1 {
				t.Errorf("told %d times of the game unsettled as the act ends, want once (%v)", got, told.all())
			}
		})
	}
}

// changingUnsettled is an act that changes what the layers read without closing a batch, and, if it waits, asks for a choice after that.
type changingUnsettled struct {
	waits bool
}

func (a changingUnsettled) do(g *Game) error {
	g.world.Layers.Changed()
	if a.waits {
		g.ask(choices.Choice{Player: 0, Options: []choices.Option{{Kind: choices.OptionKindNumber, Number: 1}, {Kind: choices.OptionKindNumber, Number: 2}}, Least: 1, Most: 1})
	}
	return nil
}
