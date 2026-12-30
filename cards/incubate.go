package cards

import "mtg-engine/model"

// incubate is "incubate N" (701.53a): create an Incubator token that enters the battlefield with N +1/+1 counters on it.
func incubate(ctx model.Ctx, n int) {
	ctx.CreateTokensAs(model.Entering{Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, n)}, incubatorToken(), 1)
}

// incubatorToken is the double-faced Incubator token (111.10i, 701.53b): a colorless Incubator artifact with "{2}: Transform this token.",
// whose back face is a 0/0 colorless Phyrexian artifact creature.
func incubatorToken() *model.OracleCard {
	incubator := model.Permanent(model.CopiableValues{
		Name: "Incubator Token", Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("Incubator"),
		Abilities: []model.Ability{model.ActivatedAbility{
			Cost:   model.Cost{Mana: model.Generic(2)},
			Effect: model.Do(func(ctx model.Ctx) { ctx.Transform(ctx.Source()) }),
		}},
	})
	phyrexianCreature := model.Permanent(model.CopiableValues{
		Name: "Phyrexian Token", Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Subtypes: model.ListOf(phyrexian),
	})
	return model.NonmodalDoubleFaced(incubator, phyrexianCreature)
}
