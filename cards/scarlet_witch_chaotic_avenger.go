package cards

import "mtg-engine/model"

func scarletWitchChaoticAvenger() *model.OracleCard {
	return model.Permanent(face("Scarlet Witch, Chaotic Avenger", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.DealCombatDamage(model.This(), model.APlayer()), model.Do(func(ctx model.Ctx) {
				ctx.Link(model.Became(ctx.ExileFaceDown(ctx.LookAtTop(ctx.You(), 2)...))...)
				exiled := linked(ctx, func(o model.Object) bool { return o.Zone == model.ZoneExile })
				ctx.MayCastOneWithoutPaying(exiled, heroOrNoncreature, model.AtLeast(0))
			})).Paragraph(2),
		},
	}))
}

// heroOrNoncreature is the filter of "a Hero or noncreature spell".
func heroOrNoncreature(_ model.View, c model.Casting) bool {
	return c.Spell.Subtypes.Has(subtypeHero) || !c.Spell.Types.Has(model.CardTypeCreature)
}
