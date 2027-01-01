package model

// LanderToken is the Lander token (111.10u): a colorless Lander artifact token with "{2}, {T}, Sacrifice this token: Search your library for a basic land card,
// put it onto the battlefield tapped, then shuffle."
// A card that creates one passes it to [Ctx.CreateTokens].
func LanderToken() Token {
	basicLand := ObjectFilter{Types: NewTypeSet(CardTypeLand), Supertypes: NewSupertypeSet(SupertypeBasic)}
	return NewToken(NewTypeSet(CardTypeArtifact), 0, "Lander").WithAbilities("", ActivatedAbility{
		Cost: Cost{Mana: Generic(2), Tap: true, SacrificeSelf: true},
		Effect: Do(func(ctx Ctx) {
			ctx.PutOntoBattlefield(Entering{Tapped: true}, ctx.Search(ctx.You(), 1, basicLand)...)
			ctx.Shuffle(ctx.You()) // 701.24a: even a search that finds nothing
		}),
	})
}
