package cards

import "mtg-engine/model"

func ssBotanyBay() *model.OracleCard {
	return model.Permanent(face("S.S. Botany Bay", model.CopiableValues{
		Abilities: append([]model.Ability{
			model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: model.Do(eachExilesFromTheirGraveyard)},
			model.Station(),
		}, model.Stations(model.StationSymbol{
			N: 8, Keywords: model.NewKeywordSet(model.KeywordFlying), PT: ptBox("S.S. Botany Bay"),
			Abilities: []model.Ability{model.Whenever(model.DealCombatDamage(model.This(), model.APlayer()), model.Do(func(ctx model.Ctx) {
				ctx.PutOntoBattlefield(model.Entering{}, linked(ctx, func(o model.Object) bool { return isCreatureCard(o) && o.Owner == ctx.You() })...)
			})).Paragraph(4)},
		})...),
	}))
}

// eachExilesFromTheirGraveyard is "Each opponent exiles a card from their graveyard. You may exile a card from your graveyard.".
func eachExilesFromTheirGraveyard(ctx model.Ctx) {
	exile := model.Purpose{Action: model.ActionExile}
	var theirs []model.ObjectID
	for _, p := range ctx.Opponents() {
		if id, ok := ctx.Choose(p, exile, ctx.Graveyard(p, model.ObjectFilter{})); ok {
			theirs = append(theirs, id)
		}
	}
	ctx.Link(model.Became(ctx.Exile(theirs...))...)
	if id, ok := ctx.MayChoose(ctx.You(), exile, ctx.Graveyard(ctx.You(), model.ObjectFilter{})); ok {
		ctx.Link(model.Became(ctx.Exile(id))...)
	}
}
