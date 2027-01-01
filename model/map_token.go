package model

// MapToken is the Map token (111.10s): a colorless Map artifact token with "{1}, {T}, Sacrifice this token: Target creature you control explores.
// Activate only as a sorcery."
// A card that creates one passes it to [Ctx.CreateTokens].
func MapToken() *OracleCard {
	creatureYouControl := ObjectFilter{Types: NewTypeSet(CardTypeCreature), Controller: You()}
	return Permanent(CopiableValues{
		Name: "Map Token", Types: NewTypeSet(CardTypeArtifact), Subtypes: ListOf("Map"),
		Abilities: []Ability{ActivatedAbility{
			Cost:         Cost{Mana: Generic(1), Tap: true, SacrificeSelf: true},
			SorcerySpeed: true,
			Effect:       On(TargetPermanent(creatureYouControl), func(ctx Ctx, targets []ObjectID) { ctx.Explore(targets[0]) }),
		}},
	})
}
