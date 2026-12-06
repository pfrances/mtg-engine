package cards

import "mtg-engine/model"

// Lifelink.
// Whenever one or more creatures you control deal combat damage to a player, you draw a card and lose 1 life.
// Void — At the beginning of your end step, if a nonland permanent left the battlefield this turn or a spell was warped this turn,
// create a 2/2 colorless Robot artifact creature token. (Left out: the engine doesn't record what left the battlefield or was warped this turn.)
func elegyAcolyte() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Elegy Acolyte", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 2}, Generic: 2},
		Oracle: "Lifelink\nWhenever one or more creatures you control deal combat damage to a player, you draw a card and lose 1 life.\nVoid — At the beginning of your end step, if a nonland permanent left the battlefield this turn or a spell was warped this turn, create a 2/2 colorless Robot artifact creature token.",
		Types:  model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human, "Cleric"),
		Keywords: model.NewKeywordSet(model.KeywordLifelink), Power: 4, Toughness: 4,
		Triggered: []model.TriggeredAbility{
			model.Whenever(model.DealCombatDamage(model.OneOrMore(creature()).ControlledBy(model.You()), model.APlayer()), model.Do(func(ctx model.Ctx) {
				ctx.Draw(1, ctx.You())
				ctx.LoseLife(1, ctx.You())
			})).Paragraph(2),
		},
	})
}
