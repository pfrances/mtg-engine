package activating

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/model"
)

// Asks is what activating an ability asks of the other mechanics, of the game and of the driver.
type Asks interface {
	announcing
	costPaying
	CheckInGame(p model.PlayerID) error
	ChooseX(p model.PlayerID, id model.ObjectID, values []int, least int) int
	HasPriority(p model.PlayerID) bool
	RetainPriority()
	PutAbility(source model.ObjectID, ability objects.OnStack, controller model.PlayerID) model.ObjectID // 602.2a
}

// announcing is what choosing the modes, targets and division of an ability asks (602.2b, 601.2b-d).
type announcing interface {
	// AnnounceTargets checks the modes, targets and division of the source's ability, and returns the modes as kept.
	AnnounceTargets(id model.ObjectID, as layers.ObjectState, ability objects.OnStack, x int, modes []int, targets [][]model.Target, division [][]int, p model.PlayerID) ([]int, error)
	TargetOptions(a model.Announcement, source model.ObjectID, as layers.ObjectState, you model.PlayerID, x int) choices.Options
	ChooseAnnounced(id model.ObjectID, o choices.Options, p model.PlayerID) (modes []int, targets [][]model.Target, division [][]int, ok bool)
	SetChoices(id model.ObjectID, modes []int, targets [][]model.Target, division [][]int)
}

// costPaying is what the cost of an activation asks of its payment (602.2b, 601.2f-h).
type costPaying interface {
	AffordingUpTo(p model.PlayerID) (affords func(id model.ObjectID, pay payment.Payment, x int) bool, mana int)
	NameableToPay(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) []model.ObjectID
	AnnounceNamedToPay(p model.PlayerID, id model.ObjectID, pay payment.Payment, x int, about model.ObjectID) []model.ObjectID
	AnnounceCounters(p model.PlayerID, id model.ObjectID, cost payment.Payment) payment.Payment
	CheckTap(id model.ObjectID) error // 107.5, 302.6
	CheckAffordable(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) error
	ReadyProposal(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) (payment.Payment, error)
	PayCost(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int)
	CommanderIdentity(p model.PlayerID) (colors model.Colors, defined bool) // 903.4, 903.4f
}
