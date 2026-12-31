package cards

import "mtg-engine/model"

func cmdrTroiOutgoingEmpath() *model.OracleCard {
	return creatureCard(face("Cmdr. Troi, Outgoing Empath", model.CopiableValues{
		Keywords: keywords(model.KeywordVigilance),
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: model.On(model.TargetOpponentWhoseTurnItIs(), letThemCastAndCopy)},
		},
	}))
}

// letThemCastAndCopy is "Target opponent whose turn it is may cast a spell from their hand without paying its mana cost. If they do, you copy that spell.
// You may choose new targets for the copy. If they don't, you draw a card.".
func letThemCastAndCopy(ctx model.Ctx, opponents []model.PlayerID) {
	for _, p := range opponents {
		if spell := ctx.LetCastOneWithoutPaying(p, ctx.Hand(p, model.ObjectFilter{}), model.AnySpell, model.AtLeast(0)); spell != 0 {
			ctx.CopySpellWithNewTargets(spell)
		} else {
			ctx.Draw(1, ctx.You())
		}
	}
}
