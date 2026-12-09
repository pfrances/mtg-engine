package cards

import "mtg-engine/model"

func novaHellkite() *model.OracleCard {
	return model.Permanent(face("Nova Hellkite", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordHaste),
		Own:      model.CastRules{Permissions: []model.CastPermission{model.Warp(model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorRed: 1}, Generic: 2}})}},
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(anOpponentControls(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Damage(ctx.Source(), 1, model.RecipientObject(targets[0]))
			})).Paragraph(2),
		},
	}))
}
