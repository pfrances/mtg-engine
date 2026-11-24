package model

// Event is something that happened in the game, as the triggered abilities see it (603.2). It is a fact: nothing changes it once it has happened.
// It holds the IDs of the objects it is about, whose characteristics a [View] gives, as they are or as they last were (608.2h).
// Events are compared with ==, so each kind of event holds comparable values only, which the assertions below check.
type Event interface {
	event()
}

// StepBegan is a step, or a phase without steps, beginning (603.2b).
type StepBegan struct {
	Step   Step
	Active PlayerID // the player whose turn it is
}

// LeftZone is an object leaving its zone (400.7): the half of a zone change that is about the object that was.
// What looks back in time does so for this half (603.10a): a permanent leaving the battlefield is seen by what was there immediately before.
type LeftZone struct {
	Object   ObjectID // the object that left, which has ceased to exist
	Became   ObjectID // the object it became; 0 if it became none
	From, To Zone     // To is 0 if the object became none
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

// DamageDealt is damage dealt to a player or a permanent (120.1).
type DamageDealt struct {
	Source    ObjectID
	Amount    int
	Permanent ObjectID // the permanent dealt it; 0 for damage dealt to a player
	Player    PlayerID // the player dealt it, if no permanent is
	Combat    bool     // it is combat damage (510.2)
}

// ToPlayer reports whether the damage is dealt to a player.
func (e DamageDealt) ToPlayer() bool { return e.Permanent == 0 }

// BecameTarget is an object becoming the target of a spell or ability (115.1, 601.2c).
type BecameTarget struct {
	Object ObjectID
	Of     ObjectID // the spell or ability it is a target of
}

// SpellCast is a spell becoming cast (601.2i).
type SpellCast struct {
	Spell ObjectID
}

// Proliferated is a player having proliferated (701.34a), whatever they chose.
type Proliferated struct {
	Player PlayerID
}

// AttackerDeclared is a creature being declared as an attacker (508.1m), which happens to all those declared at once.
type AttackerDeclared struct {
	Attacker ObjectID
	Player   PlayerID // the attacking player
	Attacked PlayerID // the player it attacks (508.1b)
}

func (StepBegan) event()        {}
func (LeftZone) event()         {}
func (EnteredZone) event()      {}
func (DamageDealt) event()      {}
func (BecameTarget) event()     {}
func (SpellCast) event()        {}
func (Proliferated) event()     {}
func (AttackerDeclared) event() {}

var (
	_ comparison[StepBegan]
	_ comparison[LeftZone]
	_ comparison[EnteredZone]
	_ comparison[DamageDealt]
	_ comparison[BecameTarget]
	_ comparison[SpellCast]
	_ comparison[Proliferated]
	_ comparison[AttackerDeclared]
)

// comparison is declared for each kind of event, which must be comparable for it to compile.
type comparison[E interface {
	Event
	comparable
}] struct{}
