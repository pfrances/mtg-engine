package cards

import "mtg-engine/model"

// When this Equipment enters, attach it to target creature you control.
// Equipped creature gets +1/+2 and has "Whenever this creature attacks, you gain 2 life."
// Equip {2}.
func infinityFormula() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Infinity Formula", ManaCost: mana(2, model.ColorWhite),
		Oracle: "When this Equipment enters, attach it to target creature you control.\n" +
			"Equipped creature gets +1/+2 and has \"Whenever this creature attacks, you gain 2 life.\"\n" +
			"Equip {2} ({2}: Attach to target creature you control. Equip only as a sorcery.)",
		Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf(model.SubtypeEquipment),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(creatureYouControl()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Attach(ctx.Source(), targets[0])
			})).Paragraph(1),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods: []model.Mod{
					model.ModifyPT{PT: model.PT{Power: 1, Toughness: 2}},
					model.GrantAbility{Ability: model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) { ctx.GainLife(2, ctx.You()) }))},
				},
			}},
			model.Equip(model.Cost{Mana: mana(2)}),
		},
	})
}
