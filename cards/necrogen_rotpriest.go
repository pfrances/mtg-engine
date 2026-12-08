package cards

import "mtg-engine/model"

// Toxic 2.
// Whenever a creature you control with toxic deals combat damage to a player, that player gets an additional poison counter.
// {1}{B}{G}: Target creature you control with toxic gains deathtouch until end of turn.
func necrogenRotpriest() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Necrogen Rotpriest", ManaCost: cost(2, black, green),
		Oracle: "Toxic 2 (Players dealt combat damage by this creature also get two poison counters.)\nWhenever a creature you control with toxic deals combat damage to a player, that player gets an additional poison counter.\n{1}{B}{G}: Target creature you control with toxic gains deathtouch until end of turn.",
		Types:  model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Zombie", "Cleric"), Toxic: 2, Power: 1, Toughness: 5,
		Triggered: []model.TriggeredAbility{
			model.WheneverThat(model.DealCombatDamage(model.A(withToxic(creatureYouControl())), model.APlayer()), model.DoThat(func(ctx model.Ctx, dealt model.List[model.CombatDamage]) {
				d, _ := dealt.First()
				player, _ := d.To.Player()
				ctx.GetCounters(model.CounterKindPoison, 1, player)
			})).Paragraph(2),
		},
		Activated: []model.ActivatedAbility{{
			Cost: model.Cost{Mana: cost(1, black, green)},
			Effect: model.On(model.TargetPermanent(withToxic(creatureYouControl())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordDeathtouch)}}})
			}),
		}},
	})
}
