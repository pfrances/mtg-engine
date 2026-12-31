// Package eventbatch keeps the batch of events happening now, what happens at once (603.2, 704.3), checks them for the triggered abilities they trigger as it closes,
// settles the game then: what the rules make of a change at once, which aren't state-based actions, as effects that end (611.2b), control that changed (302.6, 506.4),
// attachments to what left (701.3d) and what a player who left controls (800.4c). Then it has the revealed top cards noted (401.6), the state triggers checked (603.8), and only then returns what was exiled until an event that has occurred (610.3). It reads the game through the interfaces it declares, and asks for each thing that is another's through [Closing].
package eventbatch

import (
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/model"
)

// unwinding is what tells that an act is unwound, for a choice nobody has made, during which nothing closes.
type unwinding interface {
	Unwinding() bool
}

// turnPermanents is how the permanents that entered or left the battlefield this turn are noted, the permanents' own to tell.
type turnPermanents interface {
	NoteEntered(events []model.Event)
	NoteLeft(events []model.Event) []model.ObjectID
}

// triggering is how the events of a batch, then the state of the game, are checked for the triggered abilities they trigger (603.2, 603.8).
type triggering interface {
	CollectTriggered(events []model.Event)
	CollectStateTriggers()
}

// attachments is what becomes of what was attached to a permanent that left (701.3d).
type attachments interface {
	UnattachFrom(hosts []model.ObjectID)
}

// reading is what closing a batch reads of the game: what says whether there is something to settle.
type reading interface {
	Changes() int // how many changes there were to what the layers read ([layers.Layers.Changed])
}

// revealing is how the cards the rules in force show on top of libraries are followed (401.5, 401.6).
type revealing interface {
	NoteShown()
}

// effects is how the effects that no longer hold, or apply to nothing, end as a batch closes (611.2b, 400.7).
type effects interface {
	BatchCloses()
}

// control is how the changes of control are noted, the permanents' own to tell (302.6).
type control interface {
	NoteControlChanges() []objects.Controlled // each permanent whose controller changed, with who controlled it before
}

// combat is how what changed controllers, or stopped being a creature or a planeswalker, leaves combat (506.4).
type combat interface {
	RemoveFromCombat(id model.ObjectID)
	RemoveWhatStoppedBeing()
}

// leaving is how what a player who left would be left controlling is exiled (800.4c).
type leaving interface {
	ExileWhatLeftPlayersControl(changed []objects.Controlled) // changed are the permanents whose controller changed, with who controlled each before
}

// returning is how what was exiled until an event returns once it has occurred (610.3).
type returning interface {
	ReturnWhatLeftUntil()
}

// settlement is what settling the game asks.
type settlement interface {
	effects
	control
	combat
	leaving
}

// observing is how what happens is told to the game's observer.
type observing interface {
	Observe(events []model.Event) // events happened at once (603.2)
}

// Closing is what closing a batch asks: whatever records an event or ends what happens at once passes it on.
type Closing interface {
	unwinding
	observing
	turnPermanents
	triggering
	attachments
	settlement
	returning
	revealing
}

// writer is what the batch writes its state in, for the game's fingerprint.
type writer interface {
	Num(n int)
	Line(part string)
	Event(e model.Event)
	Before(b *replacement.Before)
	Flag(v bool)
}

// Batch is the batch of events happening now, and when the game last settled.
type Batch struct {
	// events lists the batch of events happening now (603.2), in order: those recorded since the outermost simultaneous action began,
	// which simultaneousDepth counts the nesting of (see [Batch.Begin]); empty between batches.
	events            []model.Event
	simultaneousDepth int
	// before is the battlefield as the replacement effects of the batch's zone changes read it, as it was before the event ([replacement.BeforeEvent]); nil before any.
	before *replacement.Before
	// settledAt is how many changes there had been to what the layers read ([layers.Layers.Changes]) as the game last settled ([Batch.settle]). While there have been more,
	// something is left to settle, which the batch that closes next does, whether or not it has an event. Between acts nothing is: the act that made a change closed a batch.
	settledAt int
}

// CopyInto returns a copy of the batch that shares with it no memory changed in place, made in what into holds where it is large enough.
func (b *Batch) CopyInto(into Batch) Batch {
	c := *b // before is shared, as nothing changes it
	into.events = append(into.events[:0], b.events...)
	c.events = into.events
	return c
}

// FingerprintDepth writes how deep in simultaneous actions the batch is. The batch is written in three places of the fingerprint: this, whether something is left to settle and the events.
func (b *Batch) FingerprintDepth(w writer) { w.Num(b.simultaneousDepth) }

// FingerprintEvents writes the events of the batch, and the battlefield as its replacement effects read it.
func (b *Batch) FingerprintEvents(w writer) {
	w.Line("events")
	for _, e := range b.events {
		w.Event(e)
	}
	w.Line("before")
	w.Before(b.before)
}

// FingerprintUnsettled writes whether something is left to settle.
func (b *Batch) FingerprintUnsettled(w writer, changes int) {
	w.Flag(b.Unsettled(changes))
}

// Record adds the event to the batch of events happening now.
// The batch is the event alone, and closes at once, unless it is recorded between [Batch.Begin] and [Batch.End].
// An action that changes the game and then records brackets both, so that the batch closes once the game has changed, and the game settles as it does:
// a mutator that records nothing is a batch of its own, which the same bracket makes, unless it is called inside an action's, which it then joins.
func (b *Batch) Record(w reading, g Closing, e model.Event) {
	b.Begin()
	b.events = append(b.events, e)
	b.End(w, g)
}

// Begin starts a single event (704.3): every event recorded until the matching [Batch.End] is part of one batch,
// so that each triggered ability looking back in time sees them all (603.10a).
// Simultaneous actions begun inside other simultaneous actions are part of the same event.
func (b *Batch) Begin() { b.simultaneousDepth++ }

// End ends the single event the matching [Batch.Begin] started; the batch closes once the outermost one ends.
func (b *Batch) End(w reading, g Closing) {
	b.simultaneousDepth--
	if b.simultaneousDepth == 0 {
		b.close(w, g)
	}
}

// close closes the batch of events that just happened: it checks them for the triggered abilities they trigger (603.2), which wait to be put on the stack, then forgets them;
// what was attached to a permanent that left then becomes unattached (701.3d); then the game settles, which may make another batch of events:
// the batch is closed again until no event is left to check and nothing is left to settle. It closes when the outermost bracket ends: the bracket of an action,
// or of a mutator of what the layers read, which has no event to record (layers.Layers.Changed).
// Checking first, before anything else happens, fixes each ability's controller (603.3a) and the game state its trigger condition reads (603.10),
// and the battlefield immediately before a leaves-the-battlefield event is what an ability that looks back sees (603.10a): an effect that lapses because of the event
// (611.2b) comes after it, so a look-back sees the controllers as they were. The cost is that an ability that doesn't look back and triggers in the batch of a lapse sees
// the controllers from before it, where 603.2 reads them after. TODO(#155): no catalog card reaches it.
// The battlefield as the batch's replacement effects read it ([Batch.KeepBefore]) is the batch's own: a later event reads the battlefield as it is then (614.4).
// What it does belongs to the batch, so brackets opened inside it join it: it ends by the loop alone.
//
// Once settled, the top cards the effects reveal are noted (401.6), and the game is checked for the state triggers (603.8), so that one triggers as soon as its state holds,
// to be put on the stack as the others are.
// What was exiled until an event that has occurred returns immediately after it (610.3), so after that check, which sees the state between the two;
// the game then settles and is checked again.
//
// It does nothing while an act is unwound, for a choice nobody has made: what was in progress is never gone on with, and a close could ask a choice nobody waits for.
func (b *Batch) close(w reading, g Closing) {
	if g.Unwinding() {
		return
	}
	b.simultaneousDepth++
	for {
		changed := false
		for b.pending(w) {
			changed = true
			b.before = nil
			events := b.events
			b.events = nil // a batch of its own for what triggered, which keeps the events
			g.Observe(events)
			g.NoteEntered(events)       // before what triggers on an entry counts it
			hosts := g.NoteLeft(events) // before what triggers on a departure counts it
			g.CollectTriggered(events)
			if len(hosts) > 0 {
				g.UnattachFrom(hosts)
			}
			b.settle(w, g)
		}
		g.NoteShown()            // 401.6: of the settled game, so that nothing lapses inside one event
		g.CollectStateTriggers() // 603.8: read of the settled game, between the instructions of a resolution too
		if changed {             // only a change can be the event something left until
			g.ReturnWhatLeftUntil() // 610.3: a batch of its own, which the loop closes in turn
		}
		if !b.pending(w) {
			break
		}
	}
	b.before = nil // a batch that recorded no event read its replacements too
	b.simultaneousDepth--
}

// pending reports whether an event is left to check or something is left to settle.
func (b *Batch) pending(w reading) bool { return len(b.events) > 0 || b.Unsettled(w.Changes()) }

// Unsettled reports whether something the layers read changed since the game last settled, given how many changes there have been ([layers.Layers.Changes]).
func (b *Batch) Unsettled(changes int) bool { return changes != b.settledAt }

// settle applies what the rules make of a change to the game at once, as a batch of events closes:
//   - the effects whose condition no longer holds end and those of the resolution in progress whose condition now holds begin (611.2b), and those with nothing left to apply to are dropped (400.7);
//   - what changed controllers is noted (permanents.Permanents.NoteControlChanges, 302.6) and leaves combat (506.4);
//   - what a player who left the game is left controlling is exiled (leaving.ExileWhatLeftPlayersControl), 800.4c;
//   - what stopped being a creature or a planeswalker leaves combat (506.4).
//
// [Batch.close] calls it again while it ended or began an effect, which changes the layers again: another effect's condition may depend on that effect.
// Each such pass ends or begins one, and an effect does each at most once, so it ends.
func (b *Batch) settle(w reading, g settlement) {
	b.settledAt = w.Changes() // before anything here makes a change, which is settled in its turn
	g.BatchCloses()
	changed := g.NoteControlChanges()
	for _, c := range changed {
		g.RemoveFromCombat(c.ID()) // 506.4
	}
	g.ExileWhatLeftPlayersControl(changed)
	g.RemoveWhatStoppedBeing()
}

// KeptBefore returns the battlefield as it was before the batch's event, as [Batch.KeepBefore] kept it, or nil.
func (b *Batch) KeptBefore() *replacement.Before { return b.before }

// KeepBefore keeps the battlefield as the first replacement effects of the batch read it, for those of its later zone changes to read the same (614.4).
// An event outside a batch keeps nothing: the next one reads the battlefield as it is then.
func (b *Batch) KeepBefore(x *replacement.Before) {
	if b.simultaneousDepth > 0 {
		b.before = x
	}
}
