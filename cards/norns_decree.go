package cards

import "mtg-engine/model"

func nornsDecree() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Norn's Decree", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 2},
		Types:     model.NewTypeSet(model.CardTypeEnchantment),
		Triggered: []model.TriggeredAbility{model.NewTriggeredAbility(decreePoisons{}), model.NewTriggeredAbility(decreeRewards{})},
	})
}

// Whenever one or more creatures an opponent controls deal combat damage to you, that player gets a poison counter.
type decreePoisons struct{ model.Whenever[model.PlayerID] }

func (decreePoisons) Condition() model.TriggerCondition[model.PlayerID] {
	creatures := filter[anOpponentControls[creature]]()
	return model.OncePer(func(v model.View, e model.DamageDealt) (opponent model.PlayerID, ok bool) {
		source := v.Object(e.Source)
		return source.Controller, e.Combat && e.To.Is(v.You()) && creatures.Matches(v, source)
	}).Described("whenever one or more creatures an opponent controls deal combat damage to you")
}

func (decreePoisons) Resolve(ctx model.Ctx, opponent model.PlayerID) {
	ctx.GetCounters(model.CounterKindPoison, 1, opponent)
}

// Whenever a player attacks, if one or more players being attacked are poisoned, the attacking player draws a card.
//
// TODO(#42): ask the view who is being attacked (508.6), once it has the state of combat: this asks whom the attack was declared on.
type decreeRewards struct{ model.APlayerAttacks }

func (decreeRewards) If(v model.View, attack model.Group[model.PlayerID, model.Recipient]) bool {
	for attacked := range attack.Members.All {
		if p, ok := attacked.Player(); ok && v.PoisonCounters(p) > 0 {
			return true
		}
	}
	return false
}

func (decreeRewards) Resolve(ctx model.Ctx, attack model.Group[model.PlayerID, model.Recipient]) {
	ctx.Draw(1, attack.Key)
}
