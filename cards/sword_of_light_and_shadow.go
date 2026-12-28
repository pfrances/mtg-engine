package cards

import "mtg-engine/model"

func swordOfLightAndShadow() *model.OracleCard {
	equipped := model.ObjectFilter{AttachedToSource: true}
	return model.Permanent(face("Sword of Light and Shadow", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: equipped},
				Mods: []model.Mod{
					model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})},
					model.GrantAbility{Ability: protectionFromColor(model.ColorWhite)},
					model.GrantAbility{Ability: protectionFromColor(model.ColorBlack)},
				},
			}},
			model.Whenever(model.DealCombatDamage(model.A(equipped), model.APlayer()), model.On(model.UpTo(1, model.TargetCardIn(model.ZoneGraveyard, youOwn(creature()))),
				func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.GainLife(3, ctx.You())
					if len(targets) > 0 && ctx.May(ctx.You(), model.Purpose{Action: model.ActionReturnToHand}) {
						ctx.ReturnToHand(targets...)
					}
				})).Paragraph(2),
			model.Equip(model.Cost{Mana: cost(2)}),
		},
	}))
}
