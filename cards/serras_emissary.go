package cards

import "mtg-engine/model"

func serrasEmissary() *model.OracleCard {
	chosenType := where(model.ObjectFilter{}, func(v model.View, o model.Object) bool { return o.Types.Has(v.Object(v.Source()).Chosen.CardType) })
	protection := model.PlayerProtectionFrom(model.You(), chosenType)
	protection.Objects = model.Matching{Filter: creatureYouControl()}
	protection.Mods = []model.Mod{model.ProtectionFromChosenCardType{}}
	return creatureCard(face("Serra's Emissary", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.ChooseCardTypeAsEnters("As this creature enters, choose a card type."),
			model.Static{Effect: protection},
		},
	}))
}
