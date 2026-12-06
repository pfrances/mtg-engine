package cards

import "mtg-engine/model"

// Trample
// When this creature enters, discover 5. (Exile cards from the top of your library until you exile a nonland card with mana value 5 or less. Cast it without paying its mana cost or put it into your hand. Put the rest on the bottom in a random order.)
// {2}{R}, Discard this card: It deals 3 damage to target creature or planeswalker. (left out: the engine has no ability activated from the hand).
func trumpetingCarnosaur() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Trumpeting Carnosaur", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorRed: 2}, Generic: 4},
		Oracle: "Trample\nWhen this creature enters, discover 5.\n{2}{R}, Discard this card: It deals 3 damage to target creature or planeswalker.",
		Types:  model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Dinosaur"), Power: 7, Toughness: 6,
		Keywords:  model.NewKeywordSet(model.KeywordTrample),
		Triggered: []model.TriggeredAbility{model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { discover(ctx, 5) })).Paragraph(2)},
	})
}
