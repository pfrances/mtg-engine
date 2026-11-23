package engine

// eventKind is a kind of event the game records for triggered abilities to trigger on (603.2).
type eventKind int

const (
	// eventKindZoneChange is an object leaving its zone: moving to another one, becoming a new object (400.7), or ceasing to exist (800.4a, 608.2n).
	eventKindZoneChange eventKind = iota + 1
	// eventKindStepBegins is a step, or a phase without steps, beginning (603.2b).
	eventKindStepBegins
	// eventKindDamage is damage dealt (120.1).
	eventKindDamage
	// eventKindBecomesTarget is an object becoming the target of a spell or ability (115.1, 601.2c).
	eventKindBecomesTarget
	// eventKindCast is a spell becoming cast (601.2i); object is the spell.
	eventKindCast
	// eventKindProliferate is a player proliferating (701.34a), whatever they chose.
	eventKindProliferate
)

// event is something that happened in the game, as triggered abilities see it (603.2). Which fields mean something depends on its kind.
type event struct {
	kind eventKind

	object    ObjectID // for a zone change, the object that left its zone; for an object becoming a target, the object
	newObject ObjectID // for a zone change, the object it became (400.7); 0 if it ceased to exist
	from, to  zone     // for a zone change, the zone it left and the one it went to; to is 0 if it ceased to exist

	step   Step     // for a step beginning, the step
	active PlayerID // for a step beginning, the player whose turn it is

	damage damage // for damage, the damage dealt

	targeting ObjectID // for an object becoming a target, the spell or ability it is a target of; object is the object

	player PlayerID // for proliferating, the player who proliferated
}

// record adds the event to the batch of events happening now.
// The batch is the event alone, and closes at once, unless it is recorded between [Game.beginSimultaneous] and [Game.endSimultaneous].
func (g *Game) record(e event) {
	g.events = append(g.events, e)
	if g.simultaneousDepth == 0 {
		g.closeBatch()
	}
}

// beginSimultaneous starts a single event (704.3): every event recorded until the matching [Game.endSimultaneous] is part of one batch,
// so that each triggered ability looking back in time sees them all (603.10a).
// Simultaneous actions begun inside other simultaneous actions are part of the same event.
func (g *Game) beginSimultaneous() { g.simultaneousDepth++ }

// endSimultaneous ends the single event the matching [Game.beginSimultaneous] started; the batch closes once the outermost one ends.
func (g *Game) endSimultaneous() {
	g.simultaneousDepth--
	if g.simultaneousDepth == 0 {
		g.closeBatch()
	}
}

// closeBatch checks the batch of events that just happened for the triggered abilities they trigger (603.2), which wait to be put on the stack, then forgets the events.
// Checking as the batch closes, before anything else happens, fixes each ability's controller (603.3a) and the game state its trigger condition reads (603.10).
func (g *Game) closeBatch() {
	g.pending = append(g.pending, g.triggered()...)
	g.events = g.events[:0]
}
