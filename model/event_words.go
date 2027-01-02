package model

// Event is something that happened in the game, as the triggered abilities see it (603.2) and as the game's observer is told of it. It is a fact: nothing changes it once it has happened.
// It holds the IDs of the objects it is about, whose characteristics a [View] gives, as they are or as they last were (608.2h).
// It holds comparable values only, so that a copy shares nothing with it.
//
//sumtype:decl
type Event interface {
	// kind returns its kind, alone in the set.
	kind() EventKinds
}

// StepBegan is a step, or a phase without steps, beginning (603.2b).
type StepBegan struct {
	Step   Step
	Active PlayerID // the player whose turn it is
	// Added is the phase an effect added that the step is in (500.8); 0 in a phase of the turn's own, or in one no effect has to tell apart.
	Added AddedPhase
}

// AddedPhase tells a phase an effect added apart from the others of the game (500.8); 0 is none.
type AddedPhase int

// LeftZone is an object leaving its zone (400.7): the half of a zone change that is about the object that was.
// What looks back in time does so for this half (603.10a): a permanent leaving the battlefield is seen by what was there immediately before.
type LeftZone struct {
	Object   ObjectID // the object that left, which has ceased to exist if it changed zones
	Became   ObjectID // the object it became; 0 if it became none. A card a move keeps in its library is both, and left nothing (400.7)
	From, To Zone     // To is 0 if the object became none
}

// Became returns the object each of those that left became (400.7), for each that became one: "exile it, then you may cast it".
func Became(left []LeftZone) []ObjectID {
	var ids []ObjectID
	for _, l := range left {
		if l.Became != 0 {
			ids = append(ids, l.Became)
		}
	}
	return ids
}

// Dies reports whether the object was put into a graveyard from the battlefield (700.4).
func (e LeftZone) Dies() bool { return e.From == ZoneBattlefield && e.To == ZoneGraveyard }

// EnteredZone is an object entering a zone (400.7): the half of a zone change that is about the object that now is. It is never looked back on,
// even by an ability that triggers when a card is put into a zone from anywhere (603.6a, 603.6c).
type EnteredZone struct {
	Object   ObjectID // the object that entered
	Was      ObjectID // the object it was in the zone it left
	From, To Zone
}

// Transformed is a permanent having transformed (701.27a), which it still is: it has turned over to its other face (701.27c).
type Transformed struct {
	Object ObjectID
}

// Tapped is a permanent becoming tapped, which only an untapped one does (603.2e).
type Tapped struct {
	Object ObjectID
	// First reports whether it is the first time the permanent becomes tapped this turn.
	First bool
}

// Untapped is a permanent becoming untapped, which only a tapped one does (603.2e).
type Untapped struct {
	Object ObjectID
	Step   Step     // the step it happened in
	Active PlayerID // the player whose turn it is
}

// DamageDealt is damage dealt to a player or a permanent (120.1).
type DamageDealt struct {
	Source ObjectID
	Amount int
	To     Recipient // the player or permanent dealt it
	Combat bool      // it is combat damage (510.2)
	// First reports whether the player or permanent hadn't been dealt damage this turn: all the damage dealt to it at the first time is (510.2, 603.2c).
	First bool
}

// BecameTarget is an object becoming the target of a spell or ability (115.1, 601.2c).
type BecameTarget struct {
	Object ObjectID
	Of     ObjectID // the spell or ability it is a target of
}

// SpellCast is a spell becoming cast (601.2i).
type SpellCast struct {
	Spell ObjectID
}

// CardPlayed is a player having played a card: cast it as a spell, as it became cast (601.2i), or played it as a land (305.1, 701.18b). A copy of a card
// is no card (707.12).
type CardPlayed struct {
	Player PlayerID
	Card   ObjectID // the spell or the land it became
	From   Zone
}

// Proliferated is a player having proliferated (701.34a), whatever they chose.
type Proliferated struct {
	Player PlayerID
}

// Connived is a permanent having connived (701.50f) once the process is complete, even if some or all of its actions were impossible: never for connive 0 (701.50e).
// The permanent may have left the battlefield before it connived (701.50b).
type Connived struct {
	Object ObjectID
}

// Scried is a player having scried (701.22a) once the process is complete, even if some or all of its actions were impossible (701.22d): never for scry 0 (701.22b).
type Scried struct {
	Player PlayerID
}

// Surveilled is a player having surveilled (701.25a) once the process is complete, even if some or all of its actions were impossible (701.25d): never for surveil 0 (701.25c).
type Surveilled struct {
	Player PlayerID
}

// AttackerDeclared is a creature being declared as an attacker (508.1m), which happens to all those declared at once.
type AttackerDeclared struct {
	Attacker  ObjectID
	Player    PlayerID  // the attacking player
	Attacked  Recipient // the player, planeswalker or battle it attacks (508.1b)
	Defending PlayerID  // the defending player for it (508.5): the player it attacks, or whose planeswalker or battle it attacks
	Nth       int       // the times the creature has been declared as an attacker this turn, this one included
}

// Exerted is a permanent being exerted (701.43a), by the player who has it not untap during their next untap step.
type Exerted struct {
	Object ObjectID
	Player PlayerID
}

// BlockerDeclared is a creature being declared as a blocker for an attacking creature (509.1a, 509.1g), which happens to all those declared in a combat at once (101.4, 802.4).
type BlockerDeclared struct {
	Blocker  ObjectID
	Attacker ObjectID // the attacking creature it blocks
	// Attacked and Defending are what that creature attacks and the defending player for it, as in [AttackerDeclared] (508.5).
	Attacked  Recipient
	Defending PlayerID
}

// BecameUnblocked is an attacking creature becoming an unblocked creature, no creature being declared as a blocker for it (509.1h),
// which happens as blockers are declared, with [BlockerDeclared].
type BecameUnblocked struct {
	Attacker  ObjectID
	Defending PlayerID // the defending player for it (508.5)
}

// TappedForMana is a permanent being tapped for mana (106.12a): one of its mana abilities, whose cost taps it, has resolved and produced mana (605.3b), for the player who controlled it and activated it.
// The permanent may be gone by then, sacrificed for the same cost as a Treasure is.
type TappedForMana struct {
	Permanent ObjectID
	Player    PlayerID
}

// PlayerLost is a player having lost the game, or left it any other way than by a draw, which abilities that trigger on a player losing the game trigger on alike (603.9).
// It is recorded in no batch of the game's events: what triggers on it is checked as the player is about to leave (603.10f).
type PlayerLost struct {
	Player PlayerID
}

// CountersPut is counters of a kind having been put on an object (122.6), one for each kind put at once, those it entered the battlefield with included.
type CountersPut struct {
	Object ObjectID
	Putter PlayerID // who put them (122.6a)
	Kind   CounterKind
	// Had and Has are the numbers of counters of the kind on it before and after.
	Had, Has int
	// EnteredThisTurn reports whether the object entered its zone this turn, which read ahead asks (702.155a).
	EnteredThisTurn bool
}

// CountersRemoved is counters of a kind having been removed from an object (122.1), one for each removal of a kind.
type CountersRemoved struct {
	Object ObjectID
	Kind   CounterKind
	// Had and Has are the numbers of counters of the kind on it before and after.
	Had, Has int
}

// TokenCreated is a player creating a token (111.2): one for each token that entered. A copy of a permanent spell that becomes a token as it resolves isn't
// created (608.3f).
type TokenCreated struct {
	Player PlayerID
	Token  ObjectID // the permanent it entered as
}

// Cycled is a player cycling a card: discarding it to pay an activation cost of its cycling ability (702.29c). One for each card cycled, after its [Discarded].
type Cycled struct {
	Player PlayerID
	Card   ObjectID // the card where the discard put it, a new object (400.7)
	X      int      // the value of X in the cycling cost (107.3a); 0 for a cost without one
}

// Discarded is a player discarding a card, whatever has them do it (701.9a): one for each card. It follows the card's move from their hand.
type Discarded struct {
	Player PlayerID
	Object ObjectID // the card where it went, a new object (400.7)
	To     Zone     // the graveyard, unless a replacement effect had it put elsewhere
	// ExiledThisWay marks the card as the one its own replacement effect exiled, which its linked ability asks (607.2b): madness's (702.35a).
	ExiledThisWay bool
}

// Drawn is a card having been drawn by a player, one for each card (121.1, 121.2).
type Drawn struct {
	Player PlayerID
	Nth    int      // which of the cards they have drawn this turn it is, from 1
	Card   ObjectID // the card in the hand, a new object (400.7)
}

// GainedLife is a player gaining life (119.9): one event for each source that has them gain it, however much it is; gaining 0 is none.
type GainedLife struct {
	Player PlayerID
	Amount int
	Nth    int // which of the player's life gains of the turn it is, from 1
}

// LostLife is a player losing life (119.3), by damage (120.3a), by paying it (119.4) or by an effect: one event for each time they lose it, however much it is; losing 0 is none.
type LostLife struct {
	Player PlayerID
	Amount int
}

// Sacrificed is a player sacrificing a permanent (701.21a): one for each, following its move from the battlefield, wherever a replacement effect has it go.
type Sacrificed struct {
	Player PlayerID // who controlled it
	Object ObjectID // the permanent, as it was on the battlefield
}

// Resolved is a spell or ability on the stack having resolved, once it has left the stack or become a permanent (608.2n, 608.3). Nothing triggers on it.
// One that doesn't resolve leaves the stack without it (608.2a, 608.2b, 608.3b).
type Resolved struct {
	Object ObjectID // the spell or ability as it was on the stack
}

// Countered is a spell or ability on the stack having been countered, as it was removed from the stack (701.6a). Nothing triggers on it.
type Countered struct {
	Object ObjectID // the spell or ability as it was on the stack
}

// ManaSpent is mana a player spent from their mana pool to pay a cost (106.4, 118.10, 601.2h): one for each payment that has mana. Nothing triggers on it.
type ManaSpent struct {
	Player PlayerID
	// Object is what the cost is of: the spell, the permanent or card whose ability or special action it is, or the spell or ability resolving that asks for it;
	// 0 for a declaration of attackers or blockers.
	Object ObjectID
	Mana   Mana
}

// EventKinds is a set of the kinds of events, one for each type of event that an ability triggers on, and [EventKindState]; its zero value is the empty set.
type EventKinds uint32

const (
	eventKindStepBegan EventKinds = 1 << iota
	eventKindLeftZone
	eventKindEnteredZone
	eventKindDamageDealt
	eventKindBecameTarget
	eventKindSpellCast
	eventKindProliferated
	eventKindAttackerDeclared
	eventKindTransformed
	eventKindTappedForMana
	eventKindScried
	eventKindSurveilled
	eventKindPlayerLost
	eventKindBlockerDeclared
	eventKindBecameUnblocked
	eventKindCountersPut
	eventKindDiscarded
	eventKindUntapped
	eventKindDrawn
	eventKindGainedLife
	eventKindSacrificed
	eventKindTapped
	eventKindExerted
	eventKindCountersRemoved
	eventKindConnived
	eventKindLostLife
	eventKindCycled
	eventKindTokenCreated
	eventKindCardPlayed
	// EventKindState is what a state trigger triggers on (603.8), which no event is of: a game state, checked rather than waited for.
	EventKindState
)

func (StepBegan) kind() EventKinds        { return eventKindStepBegan }
func (LeftZone) kind() EventKinds         { return eventKindLeftZone }
func (EnteredZone) kind() EventKinds      { return eventKindEnteredZone }
func (DamageDealt) kind() EventKinds      { return eventKindDamageDealt }
func (BecameTarget) kind() EventKinds     { return eventKindBecameTarget }
func (SpellCast) kind() EventKinds        { return eventKindSpellCast }
func (CardPlayed) kind() EventKinds       { return eventKindCardPlayed }
func (Proliferated) kind() EventKinds     { return eventKindProliferated }
func (Connived) kind() EventKinds         { return eventKindConnived }
func (AttackerDeclared) kind() EventKinds { return eventKindAttackerDeclared }

func (Transformed) kind() EventKinds     { return eventKindTransformed }
func (TappedForMana) kind() EventKinds   { return eventKindTappedForMana }
func (Scried) kind() EventKinds          { return eventKindScried }
func (Surveilled) kind() EventKinds      { return eventKindSurveilled }
func (PlayerLost) kind() EventKinds      { return eventKindPlayerLost }
func (BlockerDeclared) kind() EventKinds { return eventKindBlockerDeclared }
func (BecameUnblocked) kind() EventKinds { return eventKindBecameUnblocked }
func (CountersPut) kind() EventKinds     { return eventKindCountersPut }
func (Discarded) kind() EventKinds       { return eventKindDiscarded }
func (Cycled) kind() EventKinds          { return eventKindCycled }
func (TokenCreated) kind() EventKinds    { return eventKindTokenCreated }
func (Untapped) kind() EventKinds        { return eventKindUntapped }
func (Drawn) kind() EventKinds           { return eventKindDrawn }
func (GainedLife) kind() EventKinds      { return eventKindGainedLife }
func (LostLife) kind() EventKinds        { return eventKindLostLife }
func (Sacrificed) kind() EventKinds      { return eventKindSacrificed }
func (Tapped) kind() EventKinds          { return eventKindTapped }
func (Exerted) kind() EventKinds         { return eventKindExerted }
func (CountersRemoved) kind() EventKinds { return eventKindCountersRemoved }

// Nothing triggers on these.
func (Resolved) kind() EventKinds  { return 0 }
func (Countered) kind() EventKinds { return 0 }
func (ManaSpent) kind() EventKinds { return 0 }

// KindsOf returns the kinds of the events.
func KindsOf(events ...Event) EventKinds {
	var kinds EventKinds
	for _, e := range events {
		kinds |= e.kind()
	}
	return kinds
}
