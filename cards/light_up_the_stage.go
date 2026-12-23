package cards

import "mtg-engine/model"

func lightUpTheStage() *model.OracleCard {
	return model.PartlyWired(model.Sorcery(face("Light Up the Stage", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				exiled := model.Became(ctx.ExileTop(2, ctx.You()))
				those := model.TheseObjects(exiled)
				ctx.Create(model.UntilEndOfYourNextTurn, model.Continuous{Rules: []model.ScopedRulesMod{
					{Scope: those, Mod: model.CastPermission{From: model.ZoneExile, Spells: model.AnySpell}},
					{Scope: those, Mod: model.LandPermission{From: model.ZoneExile, Lands: model.AnyCard}}, // "play": lands too
				}})
			})},
		},
	})), "spectacle {R} (702.137): the engine casts it only for its mana cost")
}
