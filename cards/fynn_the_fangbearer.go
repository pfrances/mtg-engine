package cards

import "mtg-engine/model"

// Deathtouch. Whenever a creature you control with deathtouch deals combat damage to a player, that player gets two poison counters.
func fynnTheFangbearer() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Fynn, the Fangbearer", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, Generic: 1},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human, "Warrior"),
		Power: 1, Toughness: 3,
		Abilities: model.AbilitiesOf(
			model.KeywordDeathtouch,
			model.WheneverThat(model.DealsCombatDamageToAPlayer(withDeathtouch(creatureYouControl())), func(ctx model.Ctx, d model.PlayerDamaged) {
				ctx.GetCounters(model.CounterKindPoison, 2, d.Player)
			}),
		),
	})
}
