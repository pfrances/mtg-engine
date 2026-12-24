package cards

import "mtg-engine/model"

// opponentsAttacked is "the number of opponents you attacked this turn", which the battlefront abilities count.
func opponentsAttacked(v model.View) int { return v.PlayersAttackedThisTurn(v.You()) }
