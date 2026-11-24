package cards

import "mtg-engine/model"

// Deathtouch.
func fynnTheFangbearer() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Fynn, the Fangbearer", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, Generic: 1},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human, "Warrior"),
		Keywords: model.NewKeywordSet(model.KeywordDeathtouch), Power: 1, Toughness: 3,
		Triggered: []model.TriggeredAbility{model.NewTriggeredAbility(fynnPoisons{})},
	})
}

// Whenever a creature you control with deathtouch deals combat damage to a player, that player gets two poison counters.
type fynnPoisons struct {
	model.DealsCombatDamageToAPlayer[withDeathtouch[creatureYouControl]]
}

func (fynnPoisons) Resolve(ctx model.Ctx, d model.PlayerDamaged) {
	ctx.GetCounters(model.CounterKindPoison, 2, d.Player)
}
