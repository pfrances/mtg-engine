package special

import (
	"errors"
	"fmt"

	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// ErrNoTurnFaceUp is returned when a player tries to turn face up anything but a permanent they control that is face down and may be turned face up that way (116.2b, 701.40b, 702.37e).
var ErrNoTurnFaceUp = errors.New("no face-down permanent the player can turn face up")

// Procedure is what a player pays to turn a face-down permanent face up: its mana cost or its morph cost. A manifested card with morph has both (701.40c).
type Procedure uint8

const (
	ProcedureByManaCost  Procedure = iota // the zero value: the mana cost of a manifested creature card (701.40b)
	ProcedureByMorphCost                  // the morph cost the permanent would have face up (702.37e)
)

// TurnFaceUp has player p, who has priority, turn a face-down permanent they control face up by paying what the procedure says: a special action, which uses no stack (116.2b).
func TurnFaceUp(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, by Procedure) error {
	if err := g.CheckInGame(p); err != nil {
		return fmt.Errorf("turning %s face up: %w", rules.Label(w, id), err)
	}
	if !g.HasPriority(p) {
		return fmt.Errorf("turning %s face up: %w", rules.Label(w, id), rules.ErrNoPriority)
	}
	mana, ok := faceUpCost(w, p, id, by)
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

// TurnFaceUps calls yield for each way among those of the permanents player p controls that they could turn one face up now, were they to pay for it, with that cost and how it is paid, by the rules in force among the effects.
func TurnFaceUps(w *world.State, effects []rules.Effect, p model.PlayerID, permanents []model.ObjectID, yield func(id model.ObjectID, by Procedure, cost model.Cost, pay payment.Payment)) {
	for _, id := range permanents {
		for _, by := range [...]Procedure{ProcedureByManaCost, ProcedureByMorphCost} {
			if mana, ok := faceUpCost(w, p, id, by); ok {
				cost, pay := specialCost(w, effects, p, mana)
				yield(id, by, cost, pay)
			}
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

// faceUpCost returns what player p pays to turn the permanent face up by the procedure, if they may: they control it, it is face down, and the procedure has a cost for it.
func faceUpCost(w *world.State, p model.PlayerID, id model.ObjectID, by Procedure) (model.ManaCost, bool) {
	if !w.Objects.Exists(id) || w.Zone(id) != model.ZoneBattlefield || w.Controller(id) != p || w.Objects.Object(id).Facing == layers.FaceUp {
		return model.ManaCost{}, false
	}
	switch by {
	case ProcedureByManaCost:
		return manifestedCost(w, id)
	case ProcedureByMorphCost:
		return morphCost(w, id)
	}
	return model.ManaCost{}, false
}

// manifestedCost returns the mana cost of the card of the permanent, if it was manifested and its card is a creature card with a mana cost (701.40b).
// A land card has no mana cost (202.1b), which is all that tells apart the printed creature cards without one from those that cost {0}.
func manifestedCost(w *world.State, id model.ObjectID) (model.ManaCost, bool) {
	card := &w.Objects.Entry(id).Face
	if w.Objects.Object(id).Facing != layers.Manifested || !card.Types.Has(model.CardTypeCreature) || card.Types.Has(model.CardTypeLand) {
		return model.ManaCost{}, false
	}
	return card.ManaCost, true
}

// morphCost returns the morph cost the face-down permanent would have if it were face up, whatever turned it face down, if it would have one (702.37e).
func morphCost(w *world.State, id model.ObjectID) (model.ManaCost, bool) {
	up := w.Objects.Object(id).ObjectState
	up.Facing = layers.FaceUp
	for _, ab := range w.CharacteristicsIn(id, up).Abilities {
		if d, ok := ab.Def.(*cardtext.ParameterizedDef); ok && d.Keyword == model.KeywordMorph {
			return d.Cost, true
		}
	}
	return model.ManaCost{}, false
}
