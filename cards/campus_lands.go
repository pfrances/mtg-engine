package cards

import "mtg-engine/model"

// campusLand is a land that enters tapped, taps for either color and has "{4}, {T}: Scry 1.".
func campusLand(name string, first, second model.Color) *model.OracleCard {
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.AddsMana(one(first)),
			model.AddsMana(one(second)),
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(4), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Scry(ctx.You(), 1) }),
			},
		},
	}))
}

func loreholdCampus() *model.OracleCard { return campusLand("Lorehold Campus", red, white) }

func prismariCampus() *model.OracleCard { return campusLand("Prismari Campus", blue, red) }

func quandrixCampus() *model.OracleCard { return campusLand("Quandrix Campus", green, blue) }

func silverquillCampus() *model.OracleCard { return campusLand("Silverquill Campus", white, black) }

func witherbloomCampus() *model.OracleCard { return campusLand("Witherbloom Campus", black, green) }
