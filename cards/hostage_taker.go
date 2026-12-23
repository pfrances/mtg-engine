package cards

import "mtg-engine/model"

// "For as long as it remains exiled" is the exiled object itself (400.7).
func hostageTaker() *model.OracleCard {
	return model.PartlyWired(model.Permanent(face("Hostage Taker", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(another(artifactOrCreature())), func(ctx model.Ctx, targets []model.ObjectID) {
				exiled := model.Became(ctx.Exile(targets...))
				ctx.Create(model.UntilEndOfGame, model.Continuous{Rules: []model.ScopedRulesMod{{
					Scope: model.TheseObjects(exiled),
					Mod:   model.CastPermission{From: model.ZoneExile, Spells: model.AnySpell, Spend: model.SpendAsThoughAnyType},
				}}})
			})).Paragraph(1),
		},
	})), "the return of the exiled card when Hostage Taker leaves the battlefield: it stays exiled")
}
