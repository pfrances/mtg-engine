package cards

import "mtg-engine/model"

// attackedARicherPlayer is "whenever [the source] attacks a player who has more life than you", which determines that player.
func attackedARicherPlayer(v model.View, e model.AttackerDeclared) (model.PlayerID, bool) {
	p, ok := e.Attacked.Player()
	return p, ok && e.Attacker == v.Source() && v.Life(p) > v.Life(v.You())
}

// merfolkToken is a 1/1 blue Merfolk creature token.
func merfolkToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Merfolk Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Merfolk"),
		Power: 1, Toughness: 1, ColorIndicator: model.NewColors(model.ColorBlue),
	})
}

func namorAtlanteanKing() *model.OracleCard {
	return creatureCard(face("Namor, Atlantean King", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.You(), model.A(noncreature())), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(merfolkToken(), 1) })).Paragraph(2),
			model.WheneverThat(model.EachThat(attackedARicherPlayer), func(attacked model.PlayerID) model.Effect {
				return model.Do(func(ctx model.Ctx) {
					others := where(another(creatureYouControl()), func(v model.View, o model.Object) bool {
						attacks, ok := v.Attacked(o.ID)
						return ok && attacks == model.RecipientPlayer(attacked)
					})
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(ctx.Permanents(others)), Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2})}}})
				})
			}).Paragraph(3),
		},
	}))
}
