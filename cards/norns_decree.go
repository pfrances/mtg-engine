package cards

import (
	"slices"

	"mtg-engine/model"
)

// Whenever one or more creatures an opponent controls deal combat damage to you, that player gets a poison counter.
// Whenever a player attacks, if one or more players being attacked are poisoned, the attacking player draws a card.
func nornsDecree() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Norn's Decree", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 2},
		Types:     model.NewTypeSet(model.CardTypeEnchantment),
		Triggered: []model.TriggeredAbility{decreePoison{}, decreeDraw{}},
	})
}

type decreePoison struct{ model.TriggeredDefaults }

func (decreePoison) Triggers(v model.View, batch []model.Event) []int {
	return oncePer(batch, func(e model.DamageDealt) (opponent model.PlayerID, ok bool) {
		source := v.Object(e.Source)
		return source.Controller, e.Combat && e.ToPlayer() && e.Player == v.You() && source.Types.Has(model.CardTypeCreature) && source.Controller != v.You()
	})
}

func (decreePoison) Resolve(ctx model.Ctx) {
	if e, ok := ctx.Event().(model.DamageDealt); ok {
		ctx.GetCounters(ctx.Object(e.Source).Controller, model.CounterKindPoison, 1)
	}
}

type decreeDraw struct{ model.TriggeredDefaults }

func (decreeDraw) Triggers(_ model.View, batch []model.Event) []int {
	return each(batch, func(model.AttackersDeclared) bool { return true })
}

func (decreeDraw) If(v model.View, e model.Event) bool {
	attack, ok := e.(model.AttackersDeclared)
	return ok && slices.ContainsFunc(attack.Attack, func(p model.PlayerID) bool { return v.PoisonCounters(p) > 0 })
}

func (decreeDraw) Resolve(ctx model.Ctx) {
	if e, ok := ctx.Event().(model.AttackersDeclared); ok {
		ctx.Draw(e.Player, 1)
	}
}
