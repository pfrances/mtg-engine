package casting

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Asks is what casting a spell and playing a land's permission ask of the other mechanics, of the game and of the driver.
type Asks interface {
	eventbatch.Closing
	targetAnnouncing
	costPaying
	prioritizing
	ChecksCards() bool
	Choose(c choices.Choice) []choices.Option
	ChooseX(p model.PlayerID, id model.ObjectID, values []int, least int) int
	Move(m objects.ZoneChange) model.LeftZone
	effecting
}

// effecting is what casting asks of the continuous effects.
type effecting interface {
	UseUp(effect cardtext.EffectID) // 611.2c
	// CreateEffect has the spell cast gain what its permission gives it (611.3d, 400.7b).
	CreateEffect(source model.ObjectID, you model.PlayerID, until model.Duration, c model.Continuous)
}

// prioritizing is what casting asks of its caster: that they are in the game and have priority, which they keep (117.1, 117.3c), and which cards face down in
// exile they may look at.
type prioritizing interface {
	Looking
	CheckInGame(p model.PlayerID) error
	HasPriority(p model.PlayerID) bool
	RetainPriority()
}

// targetAnnouncing is what choosing the modes, targets and division of a spell asks (601.2b-d, 115).
type targetAnnouncing interface {
	// AnnounceTargets checks the modes, targets and division of the object in the state, and returns the modes as kept.
	AnnounceTargets(id model.ObjectID, as layers.ObjectState, ability objects.OnStack, x int, modes []int, targets [][]model.Target, division [][]int, p model.PlayerID) ([]int, error)
	TargetOptions(a model.Announcement, source model.ObjectID, as layers.ObjectState, you model.PlayerID, x int) choices.Options
	TargetingIn(c layers.Characteristics) objects.OnStack
	ChooseAnnounced(id model.ObjectID, o choices.Options, p model.PlayerID) (modes []int, targets [][]model.Target, division [][]int, ok bool)
	RecordTargeted(id model.ObjectID)
}

// costPaying is what the total cost of a spell asks of its payment (601.2f-h).
type costPaying interface {
	Affording(p model.PlayerID) func(id model.ObjectID, pay payment.Payment, x int) bool
	AffordingUpTo(p model.PlayerID) (affords func(id model.ObjectID, pay payment.Payment, x int) bool, mana int)
	NameableToPay(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) []model.ObjectID
	AnnounceNamedToPay(p model.PlayerID, id model.ObjectID, pay payment.Payment, x int, about model.ObjectID) []model.ObjectID
	CheckAffordable(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) error
	ReadyProposal(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) (payment.Payment, error)
	PaySpellCost(p model.PlayerID, id model.ObjectID, cost payment.Payment, x int)
	Helpers(p model.PlayerID, t payment.Tapping) []payment.Helper // 702.51a, 702.126a
}

// Looking is what telling whether a player may play a card face down in exile asks (406.3b).
type Looking interface {
	// MayLookAt reports whether the player may look at the card exiled face down (406.3).
	MayLookAt(p model.PlayerID, id model.ObjectID) bool
}
