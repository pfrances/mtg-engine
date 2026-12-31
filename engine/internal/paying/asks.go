package paying

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// Asks is what paying a cost, and activating the mana abilities it is paid with, ask of the other mechanics, of the game and of the driver.
type Asks interface {
	eventbatch.Closing
	manaAbilities
	permanentUsing
	costActing
	counterPaying
	CheckInGame(p model.PlayerID) error
	Choose(c choices.Choice) []choices.Option
	HasPriority(p model.PlayerID) bool
	RetainPriority()
}

// manaAbilities is what the rules say of activating a mana ability, and what it triggers (605, 603.3) and what spending its mana grants (106.6).
type manaAbilities interface {
	ActivationAllowance(p model.PlayerID) func(model.ObjectID) bool // 602.5, 605.3
	WaitingTriggers() int
	ForgetTriggersBetween(from, to int) // 734.1
	HeldEvents() int                    // how many events wait to be told to the game's observer
	ForgetHeldEvents(from, to int)      // 734.1
	TriggerReflexive(source model.ObjectID, you model.PlayerID, reflexive model.ReflexiveTriggering)
	CreateEffect(source model.ObjectID, you model.PlayerID, until model.Duration, c model.Continuous) // 106.6, 611.2
}

// permanentUsing is what telling whether a permanent pays a cost, and tapping it, ask (107.5, 302.6).
type permanentUsing interface {
	Controls(p model.PlayerID, id model.ObjectID) bool
	IsSummoningSick(id model.ObjectID) bool
	SetTapped(id model.ObjectID, tapped bool)
	SupposeTapped(ids []model.ObjectID, read func()) // reads with the permanents tapped, and the effects that then last no longer ended (611.2b)
}

// costActing is what the parts of a cost that are acts, and the damage of a mana ability, ask (118, 601.2h, 605.3b).
type costActing interface {
	Discard(ids ...model.ObjectID) []model.LeftZone
	Sacrifice(ids ...model.ObjectID)
	ReturnToHand(ids ...model.ObjectID)
	Move(m objects.ZoneChange) model.LeftZone
	LoseLife(p model.PlayerID, n int)
	DealDamage(dealt []model.ProposedDamage)
	WouldPrevent(d model.ProposedDamage) (all bool, shields int) // 615
}

// counterPaying is what a cost that puts or removes counters asks (118.3, 122).
type counterPaying interface {
	Puttable(p model.ProposedCounters) model.Counters
	CounterOptions(ids ...model.ObjectID) []choices.Option
	PutCountersOn(putter model.PlayerID, id model.ObjectID, c model.Counters)
	RemoveCounters(id model.ObjectID, kind model.CounterKind, n int)
	RemoveChosenCounters(chosen []choices.Option)
}
