package cards

import "mtg-engine/model"

func transwarpHub() *model.OracleCard {
	return model.Permanent(face("Transwarp Hub", model.CopiableValues{
		Abilities: append([]model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(millFiveTakingArtifacts)).Paragraph(1),
			model.Station(),
		}, model.Stations(model.StationSymbol{N: 3, Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects(targets), Mod: model.CantBeBlocked{}}}})
			})},
		}})...),
	}))
}

// millFiveTakingArtifacts is "mill five cards. You may put up to two artifact cards from among them into your hand". A milled card is among them in whatever public zone
// it went to (701.17c).
func millFiveTakingArtifacts(ctx model.Ctx) {
	var artifacts []model.ObjectID
	for _, id := range model.Became(ctx.Mill(5, ctx.You())) {
		if ctx.Object(id).Types.Has(model.CardTypeArtifact) {
			artifacts = append(artifacts, id)
		}
	}
	ctx.PutIntoHand(ctx.ChooseSome(ctx.You(), model.Purpose{Action: model.ActionPutIntoHand}, 0, 2, artifacts)...)
}
