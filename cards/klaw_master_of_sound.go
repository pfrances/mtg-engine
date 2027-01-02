package cards

import "mtg-engine/model"

func klawMasterOfSound() *model.OracleCard {
	return model.Permanent(face("Klaw, Master of Sound", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordDeathtouch),
		Abilities: []model.Ability{
			model.Whenever(model.Plays(model.You(), model.ZoneExile), model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.TheseObjects{ctx.Source()},
					Mods:    []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordIndestructible)}},
				})
			})).Paragraph(2),
			model.WheneverThat(model.DealCombatDamage(model.This(), model.APlayer()), func(dealt model.List[model.CombatDamage]) model.Effect {
				damage, _ := dealt.First()
				player, _ := damage.To.Player()
				return model.Do(func(ctx model.Ctx) {
					those := lookAndExileTopFaceDown(ctx, player)
					ctx.Create(model.UntilEndOfGame, model.Continuous{Rules: []model.ScopedRulesMod{
						{Scope: those, Mod: model.CastPermission{From: model.ZoneExile, Spells: model.AnySpell, Spend: model.SpendAsThoughAnyType}},
						{Scope: those, Mod: model.LandPermission{From: model.ZoneExile, Lands: model.AnyCard}},
					}})
				})
			}).Paragraph(3),
		},
	}))
}
