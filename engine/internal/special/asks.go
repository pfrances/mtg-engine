package special

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

// Asks is what taking a special action, or playing a land as instructed, asks of the other mechanics, of the game and of the driver.
type Asks interface {
	eventbatch.Closing
	landPermitting
	costPaying
	CheckInGame(p model.PlayerID) error
	Chosen(c choices.Choice) []int
	HasPriority(p model.PlayerID) bool
	RetainPriority()
	Move(m objects.ZoneChange) model.LeftZone
	PutCountersInExile(id model.ObjectID, kind model.CounterKind, n int) // 702.62a
}

// landPermitting is what telling whether a card may be played or cast from where it is asks (116.2a, 305.1, 702.62a).
type landPermitting interface {
	FormsFrom(id model.ObjectID) []model.Form // the forms it may be cast in from the zone it is in (601.3e)
	MayPlayLand(p model.PlayerID, id model.ObjectID, face model.Form, effects []rules.Effect) bool
	CanBeginFromHand(p model.PlayerID, id model.ObjectID) error // 601.3
	HiddenFrom(p model.PlayerID, id model.ObjectID) bool        // face down in exile, where p may not look (406.3b)
}

// costPaying is what paying the cost of a special action asks, to turn a permanent face up or to suspend a card (116.2b, 116.2f).
type costPaying interface {
	CheckAffordable(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) error
	ReadyProposal(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) (payment.Payment, error)
	PayCost(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int)
}
