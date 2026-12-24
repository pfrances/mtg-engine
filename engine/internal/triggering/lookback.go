package triggering

import (
	"slices"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// sourceReading is what reading the abilities of a source, and who controls it, asks.
type sourceReading interface {
	Abilities(id model.ObjectID) []cardtext.Ability // as the layers have them (613.1f)
	Controller(id model.ObjectID) model.PlayerID
}

// lookBackReading is what reading the permanents as they are before players leave the game asks.
type lookBackReading interface {
	sourceReading
	Listed(z model.Zone, owner model.PlayerID) []model.ObjectID // the objects in the zone, of the owner for a zone each player has their own of
}

// lookBack is the permanents as they are immediately before players leave the game (603.10a), until the batch of their departure is collected.
// The departure ends effects that give a permanent that stays its controller and abilities (800.4a), so the game as the batch closes no longer tells them.
type lookBack struct {
	permanents []permanentBefore
	// exiled are the permanents the leaving players still controlled once their effects had ended, exiled in a later step (800.4a, "then").
	exiled []model.ObjectID
}

// permanentBefore is a permanent as it was immediately before players left the game.
type permanentBefore struct {
	id         model.ObjectID
	controller model.PlayerID
	abilities  []cardtext.Ability
}

// LookBackAtPermanents reads the permanents as players are about to leave the game (603.10a): the next [Abilities.CollectTriggered] has each
// see what leaves a zone then, and is looked back on, with the abilities and the controller it has at this call (603.3a).
func (ta *Abilities) LookBackAtPermanents(g lookBackReading) {
	ids := g.Listed(model.ZoneBattlefield, 0)
	permanents := make([]permanentBefore, len(ids))
	for i, id := range ids {
		permanents[i] = permanentBefore{id: id, controller: g.Controller(id), abilities: g.Abilities(id)}
	}
	ta.lookBack = lookBack{permanents: permanents}
}

// ExiledAfterwards has the permanents the leaving players still control once their effects have ended leave as any permanent does:
// they are exiled after the players' objects have left (800.4a), so what triggers on it is read of the game then.
//
// TODO(#155): what triggers on their exile is read after it, not immediately before it (603.10a), so an ability one of them removed, as Humility's does, is there again.
func (ta *Abilities) ExiledAfterwards(permanents []model.ObjectID) { ta.lookBack.exiled = permanents }

// exiles reports whether the event is the exile of one of [lookBack.exiled].
func (l *lookBack) exiles(e model.Event) bool {
	left, ok := e.(model.LeftZone)
	return ok && slices.Contains(l.exiled, left.Object)
}

// covers reports whether the permanents see the event as they were before the players left.
func (l *lookBack) covers(e model.Event) bool {
	left, ok := e.(model.LeftZone)
	return ok && leftLooksBack(left) && !l.exiles(e)
}

// split returns the sources of the batch with each permanent read before the players left seeing the events [lookBack.covers] as it was then,
// and the others as it is. A permanent that left the battlefield before those the leaving players still controlled were exiled doesn't see their exile (603.10a, 800.4a).
func (l *lookBack) split(b *batch, sources []possibleSource) []possibleSource {
	if len(l.permanents) == 0 {
		return sources
	}
	b.hideCovered, b.hideUncovered = make([]bool, len(b.events)), make([]bool, len(b.events))
	b.hideExiled = make([]bool, len(b.events))
	for i, e := range b.events {
		b.hideExiled[i] = l.exiles(e)
		b.hideCovered[i] = l.covers(e)
		b.hideUncovered[i] = !b.hideCovered[i]
	}
	for i := range sources {
		sources[i].readBefore = slices.ContainsFunc(l.permanents, func(p permanentBefore) bool { return p.id == sources[i].id })
		sources[i].goneBeforeExile = sources[i].left && !slices.Contains(l.exiled, sources[i].id)
	}
	for i := range l.permanents {
		sources = append(sources, possibleSource{id: l.permanents[i].id, zone: model.ZoneBattlefield, before: &l.permanents[i]})
	}
	slices.SortStableFunc(sources, bySource)
	return sources
}

// fingerprint writes what was read before the players left, but not the abilities of the permanents, as a waiting triggered ability's isn't written.
func (l *lookBack) fingerprint(w writer) {
	for i, p := range l.permanents {
		w.LineOf("before", i)
		w.Num(int(p.id))
		w.Num(int(p.controller))
	}
	for i, id := range l.exiled {
		w.LineOf("exiledAfterwards", i)
		w.Num(int(id))
	}
}
