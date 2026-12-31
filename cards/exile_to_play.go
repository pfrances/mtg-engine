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
