package model

// Dethrone returns dethrone (702.105a), whose words are "Whenever this creature attacks the player with the most life or tied for most life, put a +1/+1 counter on
// it". Each instance triggers on its own (702.105b). The most life is part of the trigger event, which isn't checked again as the ability resolves; a planeswalker
// of that player is not the player (508.1b).
func Dethrone() TriggeredAbility {
	attacks := Attacks(This()).seeingOnly(func(v View, e Event) bool {
		declared, ok := e.(AttackerDeclared)
		if !ok {
			return false
		}
		p, ok := declared.Attacked.Player()
		return ok && HasMostLife(v, p)
	})
	return keywordTrigger(KeywordDethrone, Whenever(attacks, Do(func(ctx Ctx) { ctx.PutCounters(CounterKindPlusOnePlusOne, 1, ctx.Source()) })))
}

// HasMostLife reports whether the player has the most life, or is tied for it, among the players in the game: "the player with the most life or tied for most life". A
// player who has left the game is none of them (800.4), whatever life they left with.
func HasMostLife(v View, p PlayerID) bool {
	if !v.InGame(p) {
		return false
	}
	for _, other := range v.Players() {
		if v.Life(other) > v.Life(p) {
			return false
		}
	}
	return true
}
