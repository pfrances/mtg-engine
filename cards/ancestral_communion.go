package cards

import "mtg-engine/model"

func ancestralCommunion() *model.OracleCard {
	return model.Sorcery(face("Ancestral Communion", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.While(youControlYourCommander, model.Cast(model.You(), model.This())), model.Do(func(ctx model.Ctx) {
				ctx.CopySpellWithNewTargets(ctx.Source())
			})).Paragraph(1),
			model.SpellAbility{Effect: model.On(model.TargetCardIn(model.ZoneGraveyard, youOwn(permanentCard(model.ObjectFilter{}))),
				func(ctx model.Ctx, targets []model.ObjectID) { ctx.ReturnToHand(targets...) })},
		},
	}))
}
