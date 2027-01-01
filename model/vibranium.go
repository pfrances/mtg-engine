package model

// VibraniumToken is the Vibranium token (111.10w): a colorless Vibranium artifact token with indestructible and
// "{T}: Add {C}. This mana can't be spent to cast a nonartifact spell."
// A card that creates one passes it to [Ctx.CreateTokens].
func VibraniumToken() *OracleCard {
	return Permanent(CopiableValues{
		Name: "Vibranium Token", Types: NewTypeSet(CardTypeArtifact), Subtypes: ListOf("Vibranium"),
		Keywords: NewKeywordSet(KeywordIndestructible),
		Abilities: []Ability{ManaAbility{
			Cost: Cost{Tap: true}, Kind: ManaAbilityKindFixed, Mana: Mana{ColorColorless: 1},
			Terms: ManaTerms{Only: anythingButNonartifactSpells},
		}},
	})
}

// anythingButNonartifactSpells is the restriction "This mana can't be spent to cast a nonartifact spell".
func anythingButNonartifactSpells(_ View, use ManaUse) bool {
	return use.Spell == nil || use.Spell.Types.Has(CardTypeArtifact)
}
