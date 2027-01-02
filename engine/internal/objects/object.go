package objects

import (
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Card is a physical card in the game, or a token or an emblem, which aren't one (111.6, 114.5), indexed by its ID in the [Table].
type Card struct {
	entry     *cardtext.Entry
	owner     model.PlayerID // the player who owns it (108.3)
	commander bool           // it is its owner's commander (903.3)
	// token reports whether it is a token (111.1), which an effect creates and which ceases to exist anywhere but on the battlefield (704.5d).
	token bool
	// copy reports whether it is a copy of a card (707.12) or of a spell (707.10), which an effect creates and which ceases to exist in a zone other than the stack and the battlefield (704.5e, 707.10a);
	// as a permanent spell resolves, it becomes a token (608.3f).
	copy bool
	// emblem reports whether it is an emblem's (114.1), which an effect puts into the command zone and nothing moves.
	emblem bool
	// triggerZones are the zones its triggered abilities function in (113.6), and triggerKinds the kinds of events they can trigger on.
	triggerZones model.ZoneSet
	triggerKinds model.EventKinds
	// commandZoneCasts is the number of times its owner cast it from the command zone this game, for the commander tax (903.8).
	commandZoneCasts int
}

// Entry returns the card's definition.
func (c *Card) Entry() *cardtext.Entry { return c.entry }

// Owner returns the player who owns the card (108.3).
func (c *Card) Owner() model.PlayerID { return c.owner }

// IsCommander reports whether the card is its owner's commander (903.3).
func (c *Card) IsCommander() bool { return c.commander }

// IsToken reports whether the card is a token's (111.1).
func (c *Card) IsToken() bool { return c.token }

// IsCopy reports whether the card is a copy of a card (707.12) or of a spell (707.10).
func (c *Card) IsCopy() bool { return c.copy }

// CommandZoneCasts returns the number of times its owner cast it from the command zone this game (903.8).
func (c *Card) CommandZoneCasts() int { return c.commandZoneCasts }

// CastRecord is what was chosen and paid as a spell was cast (601.2b-h), or an ability activated (602.2b) or put on the stack (603.3c-d): its modes, targets,
// division and X, the alternative cost paid and what was sacrificed, returned, discarded or chosen to pay, and the replacement effects that came with it as it was cast. It isn't read
// by the layers, so it is no part of the [layers.ObjectState]. The permanent a spell becomes keeps only who cast it and the costs paid (400.7d): its X is 0 (107.3m), and it has
// no modes or targets; a copy of a spell copies the choices (707.10, [Object.CopiedCast]). Its slices are read-only once chosen, so shared by clones.
type CastRecord struct {
	// From is the zone the spell was cast from (601.2a); none for what isn't cast.
	From model.Zone
	// CastBy is who cast the spell (601.2a), which the permanent it becomes remembers (400.7d); nobody for what isn't cast.
	CastBy model.Caster
	// Modes are the modes chosen (601.2b, 603.3c), by index and in the order printed (700.2d), and Targets the targets chosen for each instance of the word
	// "target" in them (601.2c, 603.3d), in order (115.1).
	Modes   []int
	Targets [][]model.Target
	// Division is what each target receives of the amount divided among those of its instance (601.2d), as Targets are listed, with no share for an instance
	// that divides nothing; nil if nothing is divided.
	Division [][]int
	X        int // the value announced for X (107.3a)
	// AlternativeCost is the alternative cost paid to cast the spell (118.9a, 601.2b); 0 for none.
	AlternativeCost model.AlternativeCostKind
	// OptionalPaid is the optional additional costs the caster declared they would pay (601.2b).
	OptionalPaid model.OptionalPaid
	// Replicates is what was paid for each instance of replicate paid, which OptionalPaid doesn't count: each triggers for its own payments alone (702.56b).
	Replicates []ReplicatePayment
	// Paid are the objects sacrificed, returned, discarded or chosen as an additional or alternative cost (601.2b, 601.2h).
	Paid []model.ObjectID
	// LifeSymbols is the number of Phyrexian mana symbols of its cost its caster paid life for (107.4f), which a permanent with compleated reads (702.150a, 400.7d).
	LifeSymbols int
	// ColorsSpent is the colors of the mana its caster spent to cast the spell (601.2h), which converge counts (207.2c).
	ColorsSpent model.Colors
	// Convoked is the creatures tapped to pay mana of the spell with convoke (702.51c).
	Convoked []model.ObjectID
	// Replacements are the replacement effects that came with the spell as it was cast, which apply to it while it is that spell (614.1): flashback's, Kess's.
	Replacements []replacement.Of[model.ProposedZoneChange]
}

// ReplicatePayment is how many times the cost of one instance of replicate was paid for a spell (702.56a, 702.56b).
type ReplicatePayment struct {
	Instance cardtext.AbilityKey
	Times    int
}

// ReplicatePaid returns how many times the cost of the instance of replicate was paid (702.56b).
func (r *CastRecord) ReplicatePaid(instance cardtext.AbilityKey) int {
	if i := slices.IndexFunc(r.Replicates, func(p ReplicatePayment) bool { return p.Instance == instance }); i >= 0 {
		return r.Replicates[i].Times
	}
	return 0
}

// OnStack is what an ability on the stack is (113.1c), or what a spell targets as it is cast and resolves: what is chosen of it as it is put on the stack, and what it does
// as it resolves (608.2). An activated, triggered or spell ability is one, as are an Aura spell's enchant ability and [cardtext.NoAbility].
type OnStack interface {
	// Announcement returns what is chosen of it as it is put on the stack (601.2b-c, 603.3c-d), the triggering being the time it triggered, for a triggered ability.
	Announcement(t *model.Triggering) model.Announcement
	// Effect returns what it does as it resolves; nil for what does nothing the engine doesn't do itself, or for a triggered ability, whose triggering has its effect.
	Effect() *model.Effect
}

// PhasedOutStatus is what a phased-out permanent keeps of how it phased out (702.26a, 702.26g); the zero value for any other object.
type PhasedOutStatus struct {
	// Under is the player who controlled it as it phased out (702.26d).
	Under model.PlayerID
	// InUntapStepOf is the player during whose untap step it phases in (502.1): Under, until that player leaves the game and passes it on to the player whose untap step
	// comes next after their turn would have begun (702.26n).
	InUntapStepOf model.PlayerID
	// Indirectly reports whether it phased out with the permanent it is attached to, with which alone it phases in (702.26g-h). One whose host has left the game stays
	// phased out, as 702.26g has it phase in with its host alone.
	Indirectly bool
}

// Object is an object in the game (109.1), indexed by its ID in the [Table].
// An object stays in the table once it has ceased to exist, so that what it last was can still be read (last known information, 608.2h).
type Object struct {
	layers.Object

	cast CastRecord

	card model.CardID // 0, no card, for an ability on the stack (405.1)
	// ability is what an ability on the stack is (113.1c): an ability of its source, or [cardtext.NoAbility]; nil for a card. It is shared, so read-only.
	ability OnStack
	// triggering is the time a triggered ability on the stack triggered (603.2c), with what that determined; nil for anything else, and for an ability the engine itself puts on the stack, such as warp's.
	triggering *model.Triggering
	// triggeredAt is the last timestamp of the game's clock as that ability triggered; 0 for anything else.
	triggeredAt cardtext.Timestamp
	// warped reports whether the card in exile is a warped card (702.185b).
	warped bool
	tapped bool
	// loyaltyActivatedTurn is the turn a loyalty ability of the permanent was last activated (606.3); 0 if none has been.
	loyaltyActivatedTurn int
	uses                 abilityUses
	memory               turnMemory
	// exertedTurn is the turn the permanent was last exerted (701.43a); 0 if it never was.
	exertedTurn int
	// monstrous is the designation of a permanent that has become monstrous (701.37b), which is no part of its copiable values.
	monstrous bool
	// discardedTurn is the turn in which the card was discarded (701.9a), for the object the discard made (400.7); 0 for any other.
	discardedTurn int
	damage        int // the damage marked on it (120.3e), until the cleanup step (120.6)
	// deathtouched reports whether a source with deathtouch has dealt it damage since state-based actions were last checked (704.5h).
	deathtouched bool
	// stayedOutOfCommandZone reports whether the owner of this commander chose to leave it in the graveyard or exile it was put into (903.9a).
	stayedOutOfCommandZone bool
	// controlledSinceTurn is the turn it came under its controller's control, which a change of control resets;
	// 0 for a permanent set up as there since before the game began, that a start says isn't summoning sick, or that the starting player began the game with (103.6a).
	controlledSinceTurn int
	// enteredTurn is the turn the object entered its zone, which no change of control resets (400.7); 0 for before the game.
	enteredTurn int
	// died reports whether it was put into its graveyard from the battlefield (700.4).
	died bool
	// became is the object it became as it left its zone (400.7); 0 while it is there, and for one that became none.
	became model.ObjectID
	// turnedOver counts the times the permanent has transformed (701.27g); sourceTurnedOver is, for an ability on the stack, the number its source had when it was put there,
	// or, for a delayed or reflexive triggered ability, when it was created; a copy of an ability has the original's.
	turnedOver, sourceTurnedOver int
	// linkedTo is the object one of whose linked abilities exiled the object, or acted on it, so that another of them refers to it (607.2a, 701.72c); 0 for none.
	// It goes with the object as it changes zones (400.7).
	linkedTo model.ObjectID
	// until is what the object in exile returns after (610.3); the zero value for any other.
	until Until
	// phased is how the permanent phased out, while it is phased out ([ZonePhasedOut]).
	phased PhasedOutStatus
}

// Cast returns what was chosen and paid as the object was cast, activated or put on the stack.
func (o *Object) Cast() CastRecord { return o.cast }

// CopiedCast returns the record a copy of the spell or ability has (707.10): every choice and cost paid, but no mana, as none was spent on the copy, nor the zone it was cast from or who cast it, the copy not being cast,
// nor the replacement effects that came with the spell as it was cast, such as flashback's, which are no copiable values and apply to that spell alone.
func (o *Object) CopiedCast() CastRecord {
	r := o.cast
	r.From, r.CastBy, r.ColorsSpent, r.Replacements = 0, 0, 0, nil
	return r
}

// Card returns the card the object is of; 0 for an ability on the stack (405.1).
func (o *Object) Card() model.CardID { return o.card }

// Ability returns what the ability on the stack is; nil for a card.
func (o *Object) Ability() OnStack { return o.ability }

// Triggering returns the time the triggered ability on the stack triggered (603.2c); nil for anything else.
func (o *Object) Triggering() *model.Triggering { return o.triggering }

// EventsSince returns the timestamp after which an event counts for an effect of the spell or ability on the stack that lasts until that event:
// when it was put onto the stack (610.3a), or, for a triggered ability, when it triggered (610.3b).
func (o *Object) EventsSince() cardtext.Timestamp {
	if o.triggeredAt != 0 {
		return o.triggeredAt
	}
	return o.Timestamp
}

// Tapped reports whether the permanent is tapped (110.5).
func (o *Object) Tapped() bool { return o.tapped }

// LoyaltyActivatedTurn returns the turn a loyalty ability of the permanent was last activated (606.3); 0 if none has been.
func (o *Object) LoyaltyActivatedTurn() int { return o.loyaltyActivatedTurn }

// Damage returns the damage marked on the permanent (120.3e).
func (o *Object) Damage() int { return o.damage }

// Deathtouched reports whether a source with deathtouch has dealt the permanent damage since state-based actions were last checked (704.5h).
func (o *Object) Deathtouched() bool { return o.deathtouched }

// StayedOutOfCommandZone reports whether the owner of this commander chose to leave it where it is (903.9a).
func (o *Object) StayedOutOfCommandZone() bool { return o.stayedOutOfCommandZone }

// ControlledSinceTurn returns the turn the permanent came under its controller's control (302.6).
func (o *Object) ControlledSinceTurn() int { return o.controlledSinceTurn }

// TurnedOver returns the number of times the permanent has transformed (701.27g).
func (o *Object) TurnedOver() int { return o.turnedOver }

// SourceTurnedOver returns, for an ability on the stack, the number of times its source had transformed when it was put there,
// or, for a delayed or reflexive triggered ability, when it was created (701.27g).
func (o *Object) SourceTurnedOver() int { return o.sourceTurnedOver }

// Until returns what has the object in exile return (610.3); the zero value for one that nothing does.
func (o *Object) Until() Until { return o.until }

// Phased returns how the permanent phased out; the zero value if it isn't phased out.
func (o *Object) Phased() PhasedOutStatus { return o.phased }
