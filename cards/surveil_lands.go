package cards

import "mtg-engine/model"

// surveilLand is a land that enters tapped, taps for either color and has "{2}{first}{second}, {T}: Surveil 1.".
func surveilLand(name string, first, second model.Color) *model.OracleCard {
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.AddsMana(one(first)),
			model.AddsMana(one(second)),
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(2, first, second), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Surveil(ctx.You(), 1) }),
			},
		},
	}))
}

func fieldsOfStrife() *model.OracleCard { return surveilLand("Fields of Strife", red, white) }

func forumOfAmity() *model.OracleCard { return surveilLand("Forum of Amity", white, black) }

func paradoxGardens() *model.OracleCard { return surveilLand("Paradox Gardens", green, blue) }

func spectacleSummit() *model.OracleCard { return surveilLand("Spectacle Summit", blue, red) }

func titansGrave() *model.OracleCard { return surveilLand("Titan's Grave", black, green) }
