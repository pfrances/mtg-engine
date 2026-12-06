package cards

import "mtg-engine/model"

// Flying, haste
// When this creature enters, it deals 1 damage to target creature an opponent controls.
// Warp {2}{R}.
func novaHellkite() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Nova Hellkite", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorRed: 2}, Generic: 3},
		Oracle: "Flying, haste\nWhen this creature enters, it deals 1 damage to target creature an opponent controls.\nWarp {2}{R} (You may cast this card from your hand for its warp cost. Exile this creature at the beginning of the next end step, then you may cast it from exile on a later turn.)",
		Types:  model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Dragon"), Power: 4, Toughness: 5,
		Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordHaste),
		Own:      model.CastRules{Permissions: []model.CastPermission{model.Warp(model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorRed: 1}, Generic: 2}})}},
		Triggered: []model.TriggeredAbility{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(anOpponentControls(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Damage(ctx.Source(), 1, model.RecipientObject(targets[0]))
			})).Paragraph(2),
		},
	})
}
