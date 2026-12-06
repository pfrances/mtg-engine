package cards

// PROTOTYPE (explore/disturb): nonmodal double-faced cards with disturb (712.2, 702.146), each with the Oracle text of its faces.

import "mtg-engine/model"

// Lunarch Veteran {W} (Creature — Human Cleric, 1/1): Whenever another creature you control enters, you gain 1 life. Disturb {1}{W}.
// Luminous Phantom (white; Creature — Spirit Cleric, 1/1): Flying. Whenever another creature you control leaves the battlefield, you gain 1 life.
// If Luminous Phantom would be put into a graveyard from anywhere, exile it instead.
func lunarchVeteran() *model.OracleCard {
	veteran := model.Permanent(model.CopiableValues{
		Name: "Lunarch Veteran", ManaCost: mana(0, model.ColorWhite),
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human, cleric), Power: 1, Toughness: 1,
		Triggered: []model.TriggeredAbility{model.Whenever(model.A(another(creatureYouControl())).Enters(), gainOneLife())},
		Own:       model.CastRules{Permissions: []model.CastPermission{model.Disturb(model.Cost{Mana: mana(1, model.ColorWhite)})}},
	})
	phantom := model.Permanent(model.CopiableValues{
		Name: "Luminous Phantom", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Spirit", cleric), Power: 1, Toughness: 1,
		Keywords: model.NewKeywordSet(model.KeywordFlying), ColorIndicator: model.NewColors(model.ColorWhite),
		Triggered:    []model.TriggeredAbility{model.Whenever(model.A(another(creatureYouControl())).LeavesTheBattlefield(), gainOneLife())},
		Replacements: []model.Replacement{model.ExileInsteadOfGraveyard()},
	})
	return model.NonmodalDFC(veteran, phantom)
}

const cleric = "Cleric"

// gainOneLife is "you gain 1 life".
func gainOneLife() model.Effect { return model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }) }
