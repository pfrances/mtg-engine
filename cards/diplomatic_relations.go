package cards

import "mtg-engine/model"

// Target creature you control gets +1/+0 and gains vigilance until end of turn. It deals damage equal to its power to target creature an opponent controls.
func diplomaticRelations() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Diplomatic Relations", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, Generic: 2},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.OnTwo(model.TargetPermanent(creatureYouControl()), model.TargetPermanent(anOpponentControls(creature())),
				func(ctx model.Ctx, mine, theirs []model.ObjectID) {
					if len(mine) == 0 { // 608.2b: an illegal first target is no "it" to deal damage
						return
					}
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(mine), Mods: []model.Mod{
						model.ModifyPT{PT: model.PT{Power: 1}}, model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordVigilance)},
					}})
					ctx.Damage(mine[0], ctx.Object(mine[0]).Power, model.RecipientObjects(theirs...)...)
				})},
		},
	})
}
