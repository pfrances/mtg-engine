package cards

import "mtg-engine/model"

// Until end of turn, target creature gets +2/+0 and gains "When this creature dies, return it to the battlefield tapped under its owner's control.".
func supernaturalStamina() *model.OracleCard {
	returns := model.WheneverThat(model.Dies(model.This()), model.DoThat(func(ctx model.Ctx, died model.List[model.LeftZone]) {
		if left, ok := died.First(); ok {
			ctx.PutOntoBattlefieldUnder(ctx.Object(left.Became).Owner, true, left.Became)
		}
	}))
	return model.Instant(model.CopiableValues{
		Name: "Supernatural Stamina", ManaCost: mana(0, model.ColorBlack),
		Oracle: "Until end of turn, target creature gets +2/+0 and gains \"When this creature dies, return it to the battlefield tapped under its owner's control.\"",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{
					model.ModifyPT{PT: model.PT{Power: 2}}, model.GrantAbility{Ability: returns},
				}})
			})},
		},
	})
}
