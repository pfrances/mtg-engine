package cards

import "mtg-engine/model"

func zulAshurLichLord() *model.OracleCard {
	return creatureCard(face("Zul Ashur, Lich Lord", model.CopiableValues{
		Abilities: []model.Ability{
			model.WardPayLife(2).Paragraph(1),
			model.ActivatedAbility{
				Cost: model.Cost{Tap: true},
				Effect: model.On(model.TargetCardIn(model.ZoneGraveyard, youOwn(zombieCreature())), func(ctx model.Ctx, cards []model.ObjectID) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{
						{Scope: model.TheseObjects(cards), Mod: model.CastPermission{From: model.ZoneGraveyard, Spells: model.AnySpell}},
					}})
				}),
			},
		},
	}))
}
