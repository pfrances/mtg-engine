package activating

import (
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// specialPaying is what paying the cost of a special action asks, to turn a permanent face up or to suspend a card (116.2b, 116.2f).
type specialPaying interface {
	CheckAffordable(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) error
	ReadyProposal(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) (payment.Payment, error)
	PayCost(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int)
}

// specialCost returns the cost of a special action that asks the mana, as suspending a card or turning a permanent face up does, and how it is paid.
// It is neither casting a spell nor activating an ability, so no mana restricted to either pays it (106.6).
func specialCost(g ruleViews, effects []rules.Effect, p model.PlayerID, mana model.ManaCost) (cardtext.Cost, payment.Payment) {
	cost := cardtext.Cost{Mana: mana}
	return cost, payment.Of(cost, rules.Spending(rules.Of[model.SpendMana](g, effects), p)) // 609.4b
}
