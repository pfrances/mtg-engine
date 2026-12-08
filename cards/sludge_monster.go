package cards

import "mtg-engine/model"

// Whenever this creature enters or attacks, put a slime counter on up to one other target creature.
// Non-Horror creatures with slime counters on them lose all abilities and have base power and toughness 2/2.
// (Commander Legends: Battle for Baldur's Gate.)
func sludgeMonster() *model.OracleCard {
	slime := model.On(model.UpTo(1, model.TargetPermanent(another(creature()))), func(ctx model.Ctx, ids []model.ObjectID) {
		ctx.PutCounters(model.CounterKindSlime, 1, ids...)
	})
	return creatureCard(model.CopiableValues{
		Name: "Sludge Monster", ManaCost: cost(3, blue, blue),
		Oracle: "Whenever this creature enters or attacks, put a slime counter on up to one other target creature.\n" +
			"Non-Horror creatures with slime counters on them lose all abilities and have base power and toughness 2/2.",
		Subtypes: model.ListOf("Horror"), Power: 5, Toughness: 5,
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), slime).Paragraph(1),
			model.Whenever(model.Attacks(model.This()), slime).Paragraph(1),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{
					Types: model.NewTypeSet(model.CardTypeCreature), ExcludedSubtypes: model.ListOf("Horror"),
					Where: func(_ model.View, o model.Object) bool { return o.Counters.Of(model.CounterKindSlime) > 0 },
				}},
				Mods: []model.Mod{model.LoseAll{}, model.SetPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}},
			}},
		},
	})
}
