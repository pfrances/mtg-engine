package cards

import "mtg-engine/model"

// gainUntilEndOfTurn is "[those objects] gain [a keyword] until end of turn".
func gainUntilEndOfTurn(ctx model.Ctx, keyword model.Keyword, ids ...model.ObjectID) {
	ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(ids), Mods: []model.Mod{model.AddKeywords{Keywords: keywords(keyword)}}})
}
