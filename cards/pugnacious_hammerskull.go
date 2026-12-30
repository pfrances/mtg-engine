package cards

import "mtg-engine/model"

func pugnaciousHammerskull() *model.OracleCard {
	noOtherDinosaur := func(v model.View) bool {
		return len(v.Permanents(another(youControl(model.ObjectFilter{Subtypes: model.ListOf("Dinosaur")})))) == 0
	}
	return model.Permanent(face("Pugnacious Hammerskull", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.While(noOtherDinosaur, model.Attacks(model.This())), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindStun, 1, ctx.Source())
			})).Paragraph(1),
		},
	}))
}
