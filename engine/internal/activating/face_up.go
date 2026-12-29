package activating

import (
	"errors"
	"fmt"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// ErrNoTurnFaceUp is returned when a player tries to turn face up anything but a permanent they control that is face down and may be turned face up (116.2b, 701.40b).
var ErrNoTurnFaceUp = errors.New("no face-down permanent the player can turn face up")

// faceDownReading is what finding whether a permanent may be turned face up asks (701.40b).
type faceDownReading interface {
	ruleViews // of how the player may spend mana (609.4b)
	Exists(id model.ObjectID) bool
	Zone(id model.ObjectID) model.Zone
	Controller(id model.ObjectID) model.PlayerID
	Facing(id model.ObjectID) layers.Facing
	CardFace(id model.ObjectID) *cardtext.Face // the card's own, whatever its face-down permanent is
}

// turningUp is what turning a permanent face up changes (708.8, 613.7f).
type turningUp interface {
	BeginSimultaneous()
	EndSimultaneous()
	SetFacing(id model.ObjectID, f layers.Facing)
	Tick() cardtext.Timestamp
	SetTimestamp(id model.ObjectID, at cardtext.Timestamp)
	LayersChanged()
}

// facingUp is what validating and performing the special action of turning a permanent face up asks (116.2b, 117.3c).
type facingUp interface {
	faceDownReading
	RulesEffects() []rules.Effect
	specialPaying
	turningUp
	CheckInGame(p model.PlayerID) error
	HasPriority(p model.PlayerID) bool
	Label(id model.ObjectID) string
	RetainPriority()
}

// TurnFaceUp has player p, who has priority, turn a manifested creature card they control face up by paying its mana cost: a special action, which uses no stack (116.2b, 701.40b).
func TurnFaceUp(g facingUp, p model.PlayerID, id model.ObjectID) error {
	if err := g.CheckInGame(p); err != nil {
		return fmt.Errorf("turning %s face up: %w", g.Label(id), err)
	}
	if !g.HasPriority(p) {
		return fmt.Errorf("turning %s face up: %w", g.Label(id), rules.ErrNoPriority)
	}
	mana, ok := faceUpCost(g, p, id)
	if !ok {
		return fmt.Errorf("turning %s face up: %w", g.Label(id), ErrNoTurnFaceUp)
	}
	_, pay := specialCost(g, g.RulesEffects(), p, mana)
	if err := g.CheckAffordable(p, id, pay, 0); err != nil {
		return fmt.Errorf("turning %s face up: %w", g.Label(id), err)
	}
	pay, err := g.ReadyProposal(p, id, pay, 0)
	if err != nil {
		return fmt.Errorf("turning %s face up: %w", g.Label(id), err)
	}
	g.PayCost(p, id, pay, 0)
	turnUp(g, id)
	g.RetainPriority() // 117.3c
	return nil
}

// TurnFaceUps calls yield for each permanent among those player p controls that they could turn face up now, were they to pay for it, with that cost and how it is paid, by the rules in force among the effects.
func TurnFaceUps(g faceDownReading, effects []rules.Effect, p model.PlayerID, permanents []model.ObjectID, yield func(id model.ObjectID, cost cardtext.Cost, pay payment.Payment)) {
	for _, id := range permanents {
		if mana, ok := faceUpCost(g, p, id); ok {
			cost, pay := specialCost(g, effects, p, mana)
			yield(id, cost, pay)
		}
	}
}

// turnUp turns the permanent face up: the same object, which doesn't enter the battlefield and regains its copiable values (708.8), with a new timestamp (613.7f).
func turnUp(g turningUp, id model.ObjectID) {
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	defer g.LayersChanged()
	g.SetFacing(id, layers.FaceUp)
	g.SetTimestamp(id, g.Tick())
}

// faceUpCost returns the mana cost player p pays to turn the permanent face up, if they may: they control it, it was manifested, and its card is a creature card with a mana cost (701.40b).
// A land card has no mana cost (202.1b), which is all that tells apart the printed creature cards without one from those that cost {0}.
func faceUpCost(g faceDownReading, p model.PlayerID, id model.ObjectID) (model.ManaCost, bool) {
	if !g.Exists(id) || g.Zone(id) != model.ZoneBattlefield || g.Controller(id) != p || g.Facing(id) != layers.Manifested {
		return model.ManaCost{}, false
	}
	card := g.CardFace(id)
	if !card.Types.Has(model.CardTypeCreature) || card.Types.Has(model.CardTypeLand) {
		return model.ManaCost{}, false
	}
	return card.ManaCost, true
}
