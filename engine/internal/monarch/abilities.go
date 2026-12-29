package monarch

import (
	"sync"

	"mtg-engine/model"
)

// inherent are the triggered abilities that come with the designation, which have no source (726.2), built once.
// Their "you" is their controller, the player who is the monarch as they trigger, an exception to 113.8.
var inherent = sync.OnceValue(func() []model.TriggeredAbility { //nolint:gochecknoglobals // read-only, built once
	return []model.TriggeredAbility{
		model.Whenever(model.BeginningOf(model.You(), model.StepEnd), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })),
		model.WheneverThat(model.DealCombatDamage(model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}), model.You()),
			model.DoThat(func(ctx model.Ctx, dealt model.List[model.CombatDamage]) {
				d, _ := dealt.First()
				ctx.BecomeMonarch(ctx.Object(d.Source).Controller) // as it is now, or as it last was (608.2h)
			})),
	}
})

// Abilities returns the abilities that can trigger now with no source, and the player who controls each of their triggerings (726.2); none while there is no monarch.
func (m *Monarch) Abilities() (controller model.PlayerID, abilities []model.TriggeredAbility) {
	if !m.held {
		return 0, nil
	}
	return m.player, inherent()
}
