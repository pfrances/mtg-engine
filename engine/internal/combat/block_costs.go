package combat

import (
	"fmt"
	"slices"

	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// The costs to block (509.1d-g, 118.12a). "Creatures can't block unless their controller pays {1} for each of those creatures" is a restriction that paying disobeys
// nothing of (509.1b): a creature it covers may be declared, and the declaration is then paid for.
// TODO(#462): requirements to block (509.1c), none of which would ask for that payment.

// blockCost returns what the blocks ask the controller of the blocking creatures to pay: the mana of each cost in force that covers each of them (509.1d).
func (in *combatRules) blockCost(w *world.State, blocks []model.Block) model.ManaCost {
	var total model.ManaCost
	if len(in.blockCosts) == 0 {
		return total // without reading the blockers
	}
	for _, b := range blocks {
		blocker := w.Object(b.Blocker)
		for i := range in.blockCosts {
			if r := &in.blockCosts[i]; r.Covers(blocker) {
				total = total.Plus(r.Mod.Mana)
			}
		}
	}
	return total
}

// payBlocks has player p pay what their declaration of blocks asks, if anything (509.1d-f). The total is locked in once determined (509.1d).
func (c *Combat) payBlocks(w *world.State, g Asks, in *combatRules, p model.PlayerID, blocks []model.Block) error {
	total := in.blockCost(w, blocks)
	if total == (model.ManaCost{}) {
		return nil
	}
	if err := g.PayDeclarationCost(p, total); err != nil {
		return fmt.Errorf("paying to block: %w", err)
	}
	return nil
}

// BlockCost returns what player p has to pay to declare the blocks; see engine.Game.BlockCost.
func (c *Combat) BlockCost(w *world.State, g Asks, p model.PlayerID, blocks []model.Block) model.ManaCost {
	in := rulesInForce(w)
	own := slices.DeleteFunc(slices.Clone(blocks), func(b model.Block) bool { return !g.Controls(p, b.Blocker) })
	return in.blockCost(w, own)
}
