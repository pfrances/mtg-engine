package cards

import "mtg-engine/model"

func mcCoyNotABricklayer() *model.OracleCard {
	thisOrADoctor := where(youControl(model.ObjectFilter{}), func(v model.View, o model.Object) bool { return o.ID == v.Source() || o.Subtypes.Has("Doctor") })
	countered := where(creatureYouControl(), func(_ model.View, o model.Object) bool { return !o.Counters.IsZero() })
	return creatureCard(face("McCoy, Not a Bricklayer", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(thisOrADoctor)), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Permanents(creatureYouControl())...)
			})).Paragraph(1),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: countered},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordLifelink)}},
			}},
		},
	}))
}
