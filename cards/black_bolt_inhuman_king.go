package cards

import "mtg-engine/model"

// lethalVoice is "destroy target nonland permanent that player controls", that player being who controls what targeted the source.
func lethalVoice(targeted model.List[model.BecameTarget]) model.Effect {
	e, _ := targeted.First()
	theirs := where(nonland(), func(v model.View, o model.Object) bool { return o.Controller == v.Object(e.Of).Controller })
	return model.On(model.TargetPermanent(theirs), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })
}

func blackBoltInhumanKing() *model.OracleCard {
	return creatureCard(face("Black Bolt, Inhuman King", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.You(), model.A(noncreature())), model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{ctx.Source()}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}}})
			})).Paragraph(2),
			model.WheneverThat(model.BecomesTheTargetOfSpellOrAbility(model.This(), model.A(model.ObjectFilter{Controller: model.AnOpponent()})), lethalVoice).Paragraph(3),
		},
	}))
}
