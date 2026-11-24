package cards

import "mtg-engine/model"

// Deathtouch. Whenever a creature you control with deathtouch deals combat damage to a player, that player gets two poison counters.
func fynnTheFangbearer() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Fynn, the Fangbearer", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, Generic: 1},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature), Subtypes: []string{"Human", "Warrior"},
		Keywords: model.NewKeywordSet(model.KeywordDeathtouch), Power: 1, Toughness: 3,
		Triggered: []model.TriggeredAbility{fangbite{}},
	})
}

type fangbite struct{ model.TriggeredDefaults }

func (fangbite) Triggers(v model.View, batch []model.Event) []int {
	return each(batch, func(e model.DamageDealt) bool {
		if !e.Combat || !e.ToPlayer() {
			return false
		}
		source := v.Object(e.Source)
		return source.Types.Has(model.CardTypeCreature) && source.Controller == v.You() && source.Keywords.Has(model.KeywordDeathtouch)
	})
}

func (fangbite) Resolve(ctx model.Ctx) {
	if e, ok := ctx.Event().(model.DamageDealt); ok {
		ctx.GetCounters(e.Player, model.CounterKindPoison, 2)
	}
}
