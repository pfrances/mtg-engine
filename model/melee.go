package model

// Melee returns melee (702.121a), whose words are "Whenever this creature attacks, it gets +1/+1 until end of turn for each opponent you attacked with a creature this combat".
func Melee() TriggeredAbility {
	return keywordTrigger(KeywordMelee, Whenever(Attacks(This()), Do(func(ctx Ctx) {
		getsUntilEndOfTurn(ctx, ctx.Source(), ctx.PlayersAttackedThisCombat(ctx.You()))
	})))
}
