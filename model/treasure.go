package model

// TreasureToken is the Treasure token (111.10a): a colorless Treasure artifact token with "{T}, Sacrifice this token: Add one mana of any color."
// A card that creates one passes it to [Ctx.CreateTokens].
func TreasureToken() Token {
	return NewToken(NewTypeSet(CardTypeArtifact), 0, "Treasure").
		WithAbilities("", ManaAbility{Cost: Cost{Tap: true, SacrificeSelf: true}, Kind: ManaAbilityKindAnyColor})
}
