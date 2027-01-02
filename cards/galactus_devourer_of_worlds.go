package cards

import "mtg-engine/model"

// galactussHerald is the name of Galactus's herald.
const galactussHerald = "Silver Surfer, Galactus's Herald"

func galactusDevourerOfWorlds() *model.OracleCard {
	herald := where(youControl(creature()), func(_ model.View, o model.Object) bool { return o.Name == galactussHerald })
	return creatureCard(face("Galactus, Devourer of Worlds", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordTrample, model.KeywordIndestructible),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(model.ObjectFilter{}),
				func(ctx model.Ctx, targets []model.ObjectID) { ctx.Exile(targets...) })).Paragraph(2),
			model.Static{
				Condition: func(v model.View) bool { return len(v.Permanents(herald)) == 0 },
				Effect:    model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: this()}, Mod: model.AttacksOpponentWithMostLifeIfAble{}}}},
			},
		},
	}))
}
