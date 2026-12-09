package cards

import "mtg-engine/model"

// Creatures with power less than this creature's power can't block creatures you control.
// Whenever another creature you control enters, put a +1/+1 counter on this creature.
func championOfLambholt() *model.OracleCard {
	lesserPower := func(v model.View, o model.Object) bool { return o.Power < v.Object(v.Source()).Power }
	return creatureCard(model.CopiableValues{
		Name: "Champion of Lambholt", ManaCost: cost(1, green, green), Subtypes: model.ListOf(human, warrior),
		Oracle: "Creatures with power less than this creature's power can't block creatures you control.\nWhenever another creature you control enters, put a +1/+1 counter on this creature.",
		Power:  1, Toughness: 1,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Rules: []model.ScopedRulesMod{{
					Scope: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Where: lesserPower}},
					Mod:   model.CantBlock{Attackers: creatureYouControl()},
				}},
			}},
			model.Whenever(model.Enters(model.A(another(creatureYouControl()))),
				model.Do(func(ctx model.Ctx) { ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source()) })).Paragraph(2),
		},
	})
}
