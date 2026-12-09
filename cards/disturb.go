package cards

// PROTOTYPE (explore/disturb): nonmodal double-faced cards with disturb (712.2, 702.146), each with the Oracle text of its faces.

import "mtg-engine/model"

// Lunarch Veteran: Whenever another creature you control enters, you gain 1 life. Disturb {1}{W}.
// Luminous Phantom: Flying. Whenever another creature you control leaves the battlefield, you gain 1 life.
// If Luminous Phantom would be put into a graveyard from anywhere, exile it instead.
func lunarchVeteran() *model.OracleCard {
	veteran := model.Permanent(face("Lunarch Veteran", model.CopiableValues{
		Own: model.CastRules{Permissions: []model.CastPermission{model.Disturb(model.Cost{Mana: mana(1, model.ColorWhite)})}},
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(another(creatureYouControl()))), gainOneLife()).Paragraph(1),
		},
	}))
	phantom := model.Permanent(face("Luminous Phantom", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.LeavesTheBattlefield(model.A(another(creatureYouControl()))), gainOneLife()).Paragraph(2),
			model.ExileInsteadOfGraveyard(),
		},
	}))
	return model.NonmodalDFC(veteran, phantom)
}

// gainOneLife is "you gain 1 life".
func gainOneLife() model.Effect { return model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }) }
