package cards

import "mtg-engine/model"

// The first ability is not implemented: Planechase is out of scope.
func susanForeman() *model.OracleCard {
	return model.Permanent(face("Susan Foreman", model.CopiableValues{
		Partners: []model.PartnerAbility{model.DoctorsCompanion()},
		Abilities: []model.Ability{
			model.AddsMana(one(green)),
		},
	}))
}

func theNinthDoctor() *model.OracleCard {
	return model.PartlyWired(creatureCard(face("The Ninth Doctor", model.CopiableValues{
		Keywords: keywords(model.KeywordHaste),
	})), "Into the TARDIS: nothing triggers on a permanent becoming untapped, and the engine adds no step (#458)")
}
