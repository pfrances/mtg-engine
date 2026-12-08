package cards

import "mtg-engine/model"

// As an additional cost to cast this spell, sacrifice an artifact or creature.
// Destroy target creature or Spacecraft.
func embraceOblivion() *model.OracleCard {
	sacrifice := artifactOrCreature()
	return model.Sorcery(model.CopiableValues{
		Name: "Embrace Oblivion", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}},
		AdditionalCost: model.Cost{Sacrifice: &sacrifice},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(where(model.ObjectFilter{}, func(_ model.View, o model.Object) bool {
				return o.Types.Has(model.CardTypeCreature) || o.Subtypes.Has("Spacecraft")
			})), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })},
		},
	})
}
