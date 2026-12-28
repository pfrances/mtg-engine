package model

// Bushido returns "bushido N" (702.45a): "Whenever this creature blocks or becomes blocked, it gets +N/+N until end of turn."
// Each instance triggers on its own (702.45b).
func Bushido(n int) TriggeredAbility {
	return keywordTrigger(KeywordBushido, WheneverThat(BlocksOrBecomesBlocked(This()), DoThat(func(ctx Ctx, _ List[BlockerDeclared]) {
		getsUntilEndOfTurn(ctx, ctx.Source(), n)
	})))
}

// Flanking returns "flanking" (702.25a): "Whenever this creature becomes blocked by a creature without flanking, the blocking creature gets -1/-1 until end of turn."
// Each instance triggers on its own (702.25b), and each creature that blocks it (509.3d).
func Flanking() TriggeredAbility {
	withoutFlanking := ObjectFilter{Types: NewTypeSet(CardTypeCreature), ExcludedKeywords: NewKeywordSet(KeywordFlanking)}
	return keywordTrigger(KeywordFlanking, WheneverThat(BecomesBlocked(This(), A(withoutFlanking)), DoThat(func(ctx Ctx, blocks List[BlockerDeclared]) {
		b, _ := blocks.First()
		getsUntilEndOfTurn(ctx, b.Blocker, -1)
	})))
}

// Rampage returns "rampage N" (702.23a): "Whenever this creature becomes blocked, it gets +N/+N until end of turn for each creature blocking it beyond the first."
// The creatures blocking it are counted as the ability resolves (702.23b). Each instance triggers on its own (702.23c).
func Rampage(n int) TriggeredAbility {
	return keywordTrigger(KeywordRampage, WheneverThat(BecomesBlocked(This()), DoThat(func(ctx Ctx, _ List[BlockerDeclared]) {
		beyondTheFirst := max(len(ctx.Blockers(ctx.Source()))-1, 0)
		getsUntilEndOfTurn(ctx, ctx.Source(), n*beyondTheFirst)
	})))
}

// Afflict returns "afflict N" (702.130a): "Whenever this creature becomes blocked, defending player loses N life."
// The defending player is the one of the creature as it became blocked, even if it has left combat since (508.5). Each instance triggers on its own (702.130b).
func Afflict(n int) TriggeredAbility {
	return keywordTrigger(KeywordAfflict, WheneverThat(BecomesBlocked(This()), DoThat(func(ctx Ctx, blocks List[BlockerDeclared]) {
		b, _ := blocks.First()
		ctx.LoseLife(n, b.Defending)
	})))
}

// getsUntilEndOfTurn gives the creature +n/+n until end of turn.
func getsUntilEndOfTurn(ctx Ctx, creature ObjectID, n int) {
	ctx.Create(UntilEndOfTurn, Continuous{Objects: TheseObjects{creature}, Mods: []Mod{ModifyPT{PT: Fixed(PT{Power: n, Toughness: n})}}})
}
