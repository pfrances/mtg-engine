package cards

import "mtg-engine/model"

func riteOfOblivion() *model.OracleCard {
	sacrifice := nonland()
	return model.Sorcery(face("Rite of Oblivion", model.CopiableValues{
		AdditionalCost: model.Cost{SacrificeN: model.NamedCost{N: 1, Filter: &sacrifice}},
		Own:            model.CastRules{Permissions: []model.CastPermission{model.Flashback(model.Cost{Mana: cost(2, model.ColorWhite, model.ColorBlack)})}},
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetPermanent(nonland()), func(ctx model.Ctx, targets []model.ObjectID) {
			ctx.Exile(targets...)
		})}},
	}))
}
