package model

// TreasureToken is the Treasure token (111.10a): a colorless Treasure artifact token with "{T}, Sacrifice this token: Add one mana of any color."
// A card that creates one passes it to [Ctx.CreateTokens].
func TreasureToken() *OracleCard {
	return Permanent(CopiableValues{
		Name: "Treasure Token", Types: NewTypeSet(CardTypeArtifact), Subtypes: ListOf("Treasure"),
		ManaAbility: ManaAbility{Kind: ManaAbilityKindAnyColor, SacrificeSelf: true},
	})
}
