package model

// ClueToken is the Clue token (111.10f): a colorless Clue artifact token with "{2}, Sacrifice this token: Draw a card."
// A card that creates one passes it to [Ctx.CreateTokens].
func ClueToken() Token {
	return NewToken(NewTypeSet(CardTypeArtifact), 0, "Clue").WithAbilities("", ActivatedAbility{
		Cost:   Cost{Mana: Generic(2), SacrificeSelf: true},
		Effect: Do(func(ctx Ctx) { ctx.Draw(1, ctx.You()) }),
	})
}
