package cards

import "mtg-engine/model"

// First strike, haste
// Whenever Kellogg attacks, create a Treasure token.
// Sacrifice five Treasures: Gain control of target creature for as long as you control Kellogg. Activate only as a sorcery.
func kelloggDangerousMind() *model.OracleCard {
	return model.Permanent(face("Kellogg, Dangerous Mind", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFirstStrike, model.KeywordHaste),
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(model.TreasureToken(), 1) })).Paragraph(2),
			model.ActivatedAbility{
				Cost:         model.Cost{SacrificeN: model.SacrificeCost{N: 5, Filter: &model.ObjectFilter{Subtypes: model.ListOf("Treasure")}}},
				SorcerySpeed: true,
				Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.Create(model.ForAsLongAs(youControlThis), model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.GainControl{}}})
				}),
			},
		},
	}))
}
