package special

import (
	"errors"
	"fmt"

	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// ErrNoTurnFaceUp is returned when a player tries to turn face up anything but a permanent they control that is face down and may be turned face up (116.2b, 701.40b).
var ErrNoTurnFaceUp = errors.New("no face-down permanent the player can turn face up")

// TurnFaceUp has player p, who has priority, turn a manifested creature card they control face up by paying its mana cost: a special action, which uses no stack (116.2b, 701.40b).
func TurnFaceUp(w *world.State, g Asks, p model.PlayerID, id model.ObjectID) error {
	if err := g.CheckInGame(p); err != nil {
		return fmt.Errorf("turning %s face up: %w", rules.Label(w, id), err)
	}
	if !g.HasPriority(p) {
		return fmt.Errorf("turning %s face up: %w", rules.Label(w, id), rules.ErrNoPriority)
	}
	mana, ok := faceUpCost(w, p, id)
	if !ok {
		return fmt.Errorf("turning %s face up: %w", rules.Label(w, id), ErrNoTurnFaceUp)
	}
	_, pay := specialCost(w, rules.EffectsInForce(w), p, mana)
	if err := g.CheckAffordable(p, id, pay, 0); err != nil {
		return fmt.Errorf("turning %s face up: %w", rules.Label(w, id), err)
	}
	pay, err := g.ReadyProposal(p, id, pay, 0)
	if err != nil {
		return fmt.Errorf("turning %s face up: %w", rules.Label(w, id), err)
	}
	g.PayCost(p, id, pay, 0)
	turnUp(w, g, id)
	g.RetainPriority() // 117.3c
	return nil
}

// TurnFaceUps calls yield for each permanent among those player p controls that they could turn face up now, were they to pay for it, with that cost and how it is paid, by the rules in force among the effects.
func TurnFaceUps(w *world.State, effects []rules.Effect, p model.PlayerID, permanents []model.ObjectID, yield func(id model.ObjectID, cost model.Cost, pay payment.Payment)) {
	for _, id := range permanents {
		if mana, ok := faceUpCost(w, p, id); ok {
			cost, pay := specialCost(w, effects, p, mana)
			yield(id, cost, pay)
		}
	}
}

// turnUp turns the permanent face up: the same object, which doesn't enter the battlefield and regains its copiable values (708.8), with a new timestamp (613.7f).
func turnUp(w *world.State, g eventbatch.Closing, id model.ObjectID) {
	w.Batch.Begin()
	defer w.End(g)
	defer w.Layers.Changed()
	w.Objects.SetFacing(id, layers.FaceUp)
	w.Objects.SetTimestamp(id, w.Layers.Tick())
}

// faceUpCost returns the mana cost player p pays to turn the permanent face up, if they may: they control it, it was manifested, and its card is a creature card with a mana cost (701.40b).
// A land card has no mana cost (202.1b), which is all that tells apart the printed creature cards without one from those that cost {0}.
func faceUpCost(w *world.State, p model.PlayerID, id model.ObjectID) (model.ManaCost, bool) {
	if !w.Objects.Exists(id) || w.Zone(id) != model.ZoneBattlefield || w.Controller(id) != p || w.Objects.Object(id).Facing != layers.Manifested {
		return model.ManaCost{}, false
	}
	card := &w.Objects.Entry(id).Face
	if !card.Types.Has(model.CardTypeCreature) || card.Types.Has(model.CardTypeLand) {
		return model.ManaCost{}, false
	}
	return card.ManaCost, true
}
