package cards

import "mtg-engine/model"

// The basic land types, as subtypes (205.3i).
const (
	plainsType   = "Plains"
	islandType   = "Island"
	swampType    = "Swamp"
	mountainType = "Mountain"
	forestType   = "Forest"
)

// landscape is a land that taps for colorless mana, is sacrificed to fetch a basic land of one of three types tapped, and has cycling for three colors.
func landscape(name string, types [3]string, cycling [3]model.Color) *model.OracleCard {
	wanted := basicLand()
	wanted.Subtypes = model.ListOf(types[:]...)
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			model.ActivatedAbility{
				Cost: model.Cost{Tap: true, SacrificeSelf: true},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.PutOntoBattlefield(model.Entering{Tapped: true}, ctx.Search(ctx.You(), 1, wanted)...)
					ctx.Shuffle(ctx.You()) // 701.24a: even a search that finds nothing
				}),
			},
			model.Cycling(model.Cost{Mana: cost(0, cycling[:]...)}),
		},
	}))
}

func shatteredLandscape() *model.OracleCard {
	return landscape("Shattered Landscape", [3]string{mountainType, plainsType, swampType}, [3]model.Color{red, white, black})
}

func tranquilLandscape() *model.OracleCard {
	return landscape("Tranquil Landscape", [3]string{forestType, plainsType, islandType}, [3]model.Color{green, white, blue})
}

func perilousLandscape() *model.OracleCard {
	return landscape("Perilous Landscape", [3]string{islandType, mountainType, plainsType}, [3]model.Color{blue, red, white})
}

func contaminatedLandscape() *model.OracleCard {
	return landscape("Contaminated Landscape", [3]string{plainsType, islandType, swampType}, [3]model.Color{white, blue, black})
}
