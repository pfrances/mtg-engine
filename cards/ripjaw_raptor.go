package cards

import "mtg-engine/model"

func ripjawRaptor() *model.OracleCard {
	// "is dealt damage" is once for the damage dealt to it at one time, however many sources deal it (603.2c).
	dealtDamage := model.OncePer(func(v model.View, e model.DamageDealt) (struct{}, bool) {
		id, ok := e.To.Object()
		return struct{}{}, ok && id == v.Source()
	})
	return creatureCard(face("Ripjaw Raptor", model.CopiableValues{
		Abilities: []model.Ability{model.Whenever(dealtDamage, model.Do(drawACard)).Paragraph(1)},
	}))
}
