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
)

// event is something that happened in the game, as triggered abilities see it (603.2). Which fields mean something depends on its kind.
type event struct {
	kind eventKind
	// batch numbers the events in the order they happened; events that happened simultaneously, such as state-based actions (704.3) or damage dealt at once (120.2), share it.
	batch int

	object    ObjectID // for a zone change, the object that left its zone
	newObject ObjectID // for a zone change, the object it became (400.7); 0 if it ceased to exist
	from, to  zone     // for a zone change, the zone it left and the one it went to; to is 0 if it ceased to exist

	step   Step     // for a step beginning, the step
	active PlayerID // for a step beginning, the player whose turn it is

	damage damage // for damage, the damage dealt
}

// record adds the event to the events since triggered abilities were last checked (603.2).
// It happens on its own, as a batch of its own, unless it is recorded between [Game.beginSimultaneous] and [Game.endSimultaneous].
func (g *Game) record(e event) {
	e.batch = g.batch
	g.events = append(g.events, e)
	if g.simultaneousDepth == 0 {
		g.batch++
	}
}

// beginSimultaneous starts a single event (704.3): every event recorded until the matching [Game.endSimultaneous] shares one batch,
// so that each triggered ability looking back in time sees them all (603.10a).
// Simultaneous actions begun inside other simultaneous actions are part of the same event.
func (g *Game) beginSimultaneous() { g.simultaneousDepth++ }

// endSimultaneous ends the single event the matching [Game.beginSimultaneous] started; the batch closes once the outermost one ends.
func (g *Game) endSimultaneous() {
	g.simultaneousDepth--
	if g.simultaneousDepth == 0 {
		g.batch++
	}
}
