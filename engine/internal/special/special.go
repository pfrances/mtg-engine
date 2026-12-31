package special

import (
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// specialCost returns the cost of a special action that asks the mana, as suspending a card or turning a permanent face up does, and how it is paid.
// It is neither casting a spell nor activating an ability, so no mana restricted to either pays it (106.6).
func specialCost(w *world.State, effects []rules.Effect, p model.PlayerID, mana model.ManaCost) (model.Cost, payment.Payment) {
	cost := model.Cost{Mana: mana}
	return cost, payment.Of(cost, rules.Spending(rules.Of[model.SpendMana](w, effects), p)) // 609.4b
}
