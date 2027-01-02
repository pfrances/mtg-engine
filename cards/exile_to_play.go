package cards

import "mtg-engine/model"

// exileTopToPlay is "exile the top [n] cards of your library. [For the duration], you may play those cards.": cast the spells, and play the lands.
func exileTopToPlay(ctx model.Ctx, n int, duration model.Duration) {
	those := model.TheseObjects(model.Became(ctx.ExileTop(n, ctx.You())))
	ctx.Create(duration, model.Continuous{Rules: playFromExile(those)})
}

// playFromExile lets you play the cards while they are exiled: cast the spells, and play the lands.
func playFromExile(those model.TheseObjects) []model.ScopedRulesMod {
	return []model.ScopedRulesMod{
		{Scope: those, Mod: model.CastPermission{From: model.ZoneExile, Spells: model.AnySpell}},
		{Scope: those, Mod: model.LandPermission{From: model.ZoneExile, Lands: model.AnyCard}},
	}
}

// playWithoutPayingFromExile is [playFromExile] for cards you cast without paying their mana costs.
func playWithoutPayingFromExile(those model.TheseObjects) []model.ScopedRulesMod {
	return []model.ScopedRulesMod{
		{Scope: those, Mod: model.CastPermission{From: model.ZoneExile, Spells: model.AnySpell, Instead: model.WithoutPayingManaCost()}},
		{Scope: those, Mod: model.LandPermission{From: model.ZoneExile, Lands: model.AnyCard}},
	}
}

// lookAndExileTopFaceDown is "look at the top card of [their] library, then exile it face down", for each of the players: you alone see the cards (406.3).
func lookAndExileTopFaceDown(ctx model.Ctx, players ...model.PlayerID) model.TheseObjects {
	var tops []model.ObjectID
	for _, p := range players {
		top := ctx.UnseenTopCards(p, 1)
		ctx.Look(top...) // one library at a time, so that an owner who knew their own card still does
		tops = append(tops, top...)
	}
	return model.TheseObjects(model.Became(ctx.ExileFaceDown(tops...)))
}
