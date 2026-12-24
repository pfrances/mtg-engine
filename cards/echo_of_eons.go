package cards

import "mtg-engine/model"

func echoOfEons() *model.OracleCard {
	return model.Sorcery(face("Echo of Eons", model.CopiableValues{
		Own: model.CastRules{Permissions: []model.CastPermission{model.Flashback(model.Cost{Mana: cost(2, model.ColorBlue)})}},
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			var shuffled []model.ObjectID
			for _, p := range ctx.Players() {
				shuffled = append(shuffled, ctx.Hand(p, model.ObjectFilter{})...)
				shuffled = append(shuffled, ctx.Graveyard(p, model.ObjectFilter{})...)
			}
			ctx.PutIntoLibrary(model.LibraryPlacement{}, shuffled...)
			ctx.Shuffle(ctx.Players()...) // 701.24a: even with nothing to shuffle in
			ctx.Draw(7, ctx.Players()...)
		})}},
	}))
}
