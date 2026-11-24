package cards

import "mtg-engine/model"

// Toxic 2 (Players dealt combat damage by this creature also get two poison counters.)
// Whenever a creature you control with toxic deals combat damage to a player, that player gets an additional poison counter.
// {1}{B}{G}: Target creature you control with toxic gains deathtouch until end of turn.
func necrogenRotpriest() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Necrogen Rotpriest", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1, model.ColorGreen: 1}, Generic: 2},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Zombie", "Cleric"), Power: 1, Toughness: 5,
		Abilities: model.AbilitiesOf(
			model.Toxic(2),
			model.WheneverThat(model.DealsCombatDamageToAPlayer(withToxic(creatureYouControl())), func(ctx model.Ctx, d model.PlayerDamaged) {
				ctx.GetCounters(model.CounterKindPoison, 1, d.Player)
			}),
			model.Activated(model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1, model.ColorGreen: 1}, Generic: 1}, func(ctx model.Ctx) {
				ctx.Affect(model.DurationEndOfTurn, []model.ObjectID{ctx.Target(0).Object}, model.Has(model.KeywordDeathtouch))
			}).Targeting(model.TargetSpec{Kind: model.TargetKindPermanent, Filter: withToxic(creatureYouControl())}),
		),
	})
}
