package model

import "slices"

// Myriad returns myriad (702.116a), whose words are "Whenever this creature attacks, for each opponent other than defending player, you may create a token that's
// a copy of this creature that's tapped and attacking that player or a planeswalker they control. If one or more tokens are created this way, exile the tokens at
// end of combat". Each instance triggers on its own (702.116b).
func Myriad() TriggeredAbility {
	return keywordTrigger(KeywordMyriad, Whenever(Attacks(This()), Do(myriad)))
}

// myriad creates the tokens for the opponents you choose, other than the defending player, whom the creature has, as it attacked this combat (508.5).
func myriad(ctx Ctx) {
	defending, _ := ctx.DefendingPlayer(ctx.Source())
	others := slices.DeleteFunc(ctx.Opponents(), func(p PlayerID) bool { return p == defending })
	chosen := ctx.ChooseSomePlayers(ctx.You(), Purpose{Action: ActionCreateTokenFor}, 0, len(others), others)
	tokens := ctx.CreateTokenCopiesAttacking(ctx.Source(), chosen...)
	if len(tokens) == 0 {
		return
	}
	exile := Do(func(ctx Ctx) { ctx.Exile(tokens...) })
	ctx.CreateDelayedTrigger(Whenever(BeginningOf(APlayer(), StepEndOfCombat), exile))
}
