// Package lifechange is the gain and loss of life (119.3): what the rules in force forbid (119.7, 119.8) and what the replacement effects make of the rest (614.1).
// It keeps nothing of its own: it writes the shared state. It reads the game from it and asks for what is another's through [Asks].
package lifechange

import (
	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// Asks is what the gain and loss of life ask of the other mechanics, of the game and of the driver.
type Asks interface {
	eventbatch.Closing
	replacement.Asks
}

// Gain has player p gain n life (119.3) as the replacement effects make it (614.1), and returns the life they gained: none if a rule in force says they can't gain life (119.7), which no replacement effect sees (614.17c).
// Every gain of life goes through it, and records it.
func Gain(w *world.State, g Asks, p model.PlayerID, n int) int {
	if n <= 0 || rules.AppliesTo[model.CantGainLife](w, p) {
		return 0
	}
	n = replacement.LifeGain(w, g, model.ProposedLifeGain{Player: p, Amount: n}).Amount
	if n <= 0 {
		return 0 // a gain replaced by none is no life gain event (119.9, 119.10)
	}
	nth := w.Players.GainLife(p, n)
	w.Layers.ChangedIfRead(layers.LifeTotals)
	w.Record(model.GainedLife{Player: p, Amount: n, Nth: nth}, g) // 119.9
	return n
}

// Lose has player p lose n life (119.3), and returns the life they lost: none if a rule in force says they can't lose life (119.8). Every loss of life goes through it, and records it.
// They lose what the replacement effects make of n (614.1), which see no loss that can't happen (614.17c).
func Lose(w *world.State, g Asks, p model.PlayerID, n int) int {
	if n <= 0 || rules.AppliesTo[model.CantLoseLife](w, p) {
		return 0
	}
	n = replacement.LifeLoss(w, g, model.ProposedLifeLoss{Player: p, Amount: n}).Amount
	if n <= 0 {
		return 0 // a loss replaced by none doesn't happen (614.7)
	}
	w.Players.LoseLife(p, n)
	w.Layers.ChangedIfRead(layers.LifeTotals)
	w.Record(model.LostLife{Player: p, Amount: n}, g) // 119.3
	return n
}
