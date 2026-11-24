package cards

import "mtg-engine/model"

// Whenever Zulaport Cutthroat or another creature you control dies, each opponent loses 1 life and you gain 1 life.
func zulaportCutthroat() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Zulaport Cutthroat", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}, Generic: 1},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: []string{"Human", "Rogue", "Ally"}, Power: 1, Toughness: 1,
		Triggered: []model.TriggeredAbility{drainOnDeath{}},
	})
}

type drainOnDeath struct{ model.TriggeredDefaults }

func (drainOnDeath) Triggers(v model.View, batch []model.Event) []int {
	return each(batch, func(e model.LeftZone) bool {
		if !e.Dies() {
			return false
		}
		creature := v.Object(e.Object) // as it last was on the battlefield
		return creature.Types.Has(model.CardTypeCreature) && creature.Controller == v.You()
	})
}

func (drainOnDeath) Resolve(ctx model.Ctx) {
	for _, p := range ctx.Opponents() {
		ctx.LoseLife(p, 1)
	}
	ctx.GainLife(ctx.You(), 1)
}
