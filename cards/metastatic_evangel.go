package cards

import "mtg-engine/model"

// Whenever another nontoken creature you control enters, proliferate.
func metastaticEvangel() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Metastatic Evangel", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 1},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, human, "Cleric"), Power: 3, Toughness: 1,
		Triggered: []model.TriggeredAbility{
			model.Whenever(each(func(v model.View, e model.EnteredZone) bool {
				entering := v.Object(e.Object)
				return e.Object != v.Source() && entering.Is(model.CardTypeCreature) && !entering.Token && entering.Controller == v.You()
			}), func(ctx model.Ctx, _ model.EnteredZone) { ctx.Proliferate() }),
		},
	})
}
