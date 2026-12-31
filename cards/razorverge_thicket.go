package cards

import "mtg-engine/model"

func razorvergeThicket() *model.OracleCard {
	return model.Permanent(face("Razorverge Thicket", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTappedUnlessYouControlAtMost("This land enters tapped unless you control two or fewer other lands.", 2, land()),
			model.AddsMana(one(green)),
			model.AddsMana(one(white)),
		},
	}))
}
