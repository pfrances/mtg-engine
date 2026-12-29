package cards

import "mtg-engine/model"

func rishkarPeemaRenegade() *model.OracleCard {
	withCounter := where(creatureYouControl(), func(_ model.View, o model.Object) bool { return !o.Counters.IsZero() })
	return creatureCard(face("Rishkar, Peema Renegade", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.UpTo(2, model.TargetPermanent(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, targets...)
			})).Paragraph(1),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: withCounter},
				Mods:    []model.Mod{model.GrantAbility{Ability: model.AddsMana(one(green))}},
			}},
		},
	}))
}
