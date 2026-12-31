package combat

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/model"
)

// chooseAttacked asks which of the targets the creature, the object of the choice, attacks: its player chooses at least its least, none or one; ok is false
// if they choose none.
func (c *Combat) chooseAttacked(g Asks, ask choices.Choice, targets []model.Attack) (model.Attack, bool) {
	ask.Purpose, ask.Most = model.Purpose{Action: model.ActionChooseAttacked}, 1
	ask.Options = make([]choices.Option, len(targets))
	for i, t := range targets {
		ask.Options[i] = choosing.TargetOption(model.Target{Object: t.Planeswalker, Player: t.Defender})
	}
	chosen := g.Chosen(ask)
	if len(chosen) == 0 {
		return model.Attack{}, false
	}
	a := targets[chosen[0]]
	a.Attacker = ask.Object
	return a, true
}
