package engine

import (
	"cmp"
	"slices"

	"mtg-engine/model"
)

// TriggeredAbility is a triggered ability that has triggered and waits to be put on the stack (603.3).
// It is controlled by the player who controlled its source as it triggered (603.3a).
type TriggeredAbility struct {
	Source  ObjectID // the object whose ability triggered (113.7), which may have ceased to exist since (603.10a)
	Ability int      // the index of the ability among the source's abilities
	// ID identifies this triggering in the game: an ability can trigger several times at once (603.2c), on different events.
	ID int
}

// pendingTrigger is a triggered ability waiting to be put on the stack, with what it was as it triggered:
// the player who controlled its source then, who controls it (603.3a, 109.4b), and the ability of the source it is.
type pendingTrigger struct {
	TriggeredAbility

	controller PlayerID
	ability    *Ability         // points into the source's [CardDef], so it is read-only
	triggering model.Triggering // what this triggering determined; nil for an ability of one of the engine's own cards
}

// putTriggersOnStack puts the triggered abilities waiting to be put on the stack on it, and forgets them:
// each player in APNAP order puts the ones they control (603.3b). It reports whether it put any.
// Every player orders theirs before any goes on the stack, so that each [Chooser.OrderTriggers] call sees the same game, every ability still waiting.
func (g *Game) putTriggersOnStack() bool {
	type ordered struct {
		player    PlayerID
		triggered []TriggeredAbility
	}
	var orders []ordered
	for i := range g.playerCount() {
		p := (g.active + i) % g.playerCount() // APNAP order (101.4)
		if g.players[p].lost {
			continue // 800.4a: an ability its controller would control after leaving the game ceases to exist
		}
		var theirs []TriggeredAbility
		for _, t := range g.pending {
			if t.controller == p {
				theirs = append(theirs, t.TriggeredAbility)
			}
		}
		if len(theirs) > 0 {
			orders = append(orders, ordered{p, g.chooser.OrderTriggers(g, p, theirs)})
		}
	}
	pending := g.pending
	g.pending = nil
	for _, o := range orders {
		for _, t := range o.triggered {
			i := slices.IndexFunc(pending, func(pt pendingTrigger) bool { return pt.ID == t.ID })
			g.putTrigger(pending[i], o.player)
		}
	}
	return len(orders) > 0
}

// putTrigger puts the triggered ability on the stack under the controller's control (603.3), who chooses its targets, if it has any (603.3d);
// an ability for one of whose targets there is no legal choice is removed from the stack instead, and so is one for which the [Chooser] returns targets that aren't legal.
func (g *Game) putTrigger(t pendingTrigger, controller PlayerID) {
	ability := t.ability
	id := g.putAbility(t.Source, ability, controller)
	g.objects[id].triggering = t.triggering
	if len(ability.Targets) == 0 {
		return
	}
	v := g.view(t.Source, controller)
	candidates := g.targetCandidates(ability.Targets, v)
	if slices.ContainsFunc(candidates, func(legal []Target) bool { return len(legal) == 0 }) {
		g.removeObject(id) // 603.3d
		return
	}
	targets := g.chooser.Targets(g, controller, id, candidates)
	if g.checkTargets(ability.Targets, targets, v) != nil {
		g.removeObject(id)
		return
	}
	g.setTargets(id, targets)
}

// triggered returns the triggered abilities the batch of events that just happened triggers, in the order the events happened, then by source.
// The sources checked are the objects that exist immediately after the batch (603.10),
// and also immediately before it for an ability that looks back in time (603.10a), using their last known information.
// It runs as the batch closes, so each source's controller and abilities, and the state its trigger condition reads, are those of that moment.
func (g *Game) triggered() []pendingTrigger {
	if len(g.events) == 0 {
		return nil
	}
	var found []foundTrigger
	b := batch{all: g.events}
	for _, s := range g.possibleSources() {
		abilities := g.characteristics(s.id).abilities
		for i := range abilities {
			a := &abilities[i]
			t := pendingTrigger{Source: s.id, Ability: i, controller: g.controller(s.id), ability: a}
			switch {
			case !a.triggerZones().Has(s.zone): // 113.6
			case a.triggered == nil:
				found = append(found, g.catalogTriggers(s, t)...)
			default:
				found = append(found, g.triggers(b.seenBy(s), t)...)
			}
		}
	}
	if len(found) == 0 {
		return nil
	}
	slices.SortStableFunc(found, func(a, b foundTrigger) int { return cmp.Compare(a.event, b.event) })
	triggered := make([]pendingTrigger, len(found))
	for i, f := range found {
		g.triggerings++
		triggered[i] = f.pendingTrigger
		triggered[i].ID = g.triggerings
	}
	return triggered
}

// foundTrigger is an ability that triggered, with the index in the batch of the first event that triggered it.
type foundTrigger struct {
	pendingTrigger

	event int
}

// catalogTriggers returns the ability, of one of the engine's own cards, once for each event of the batch it triggers on (603.2c).
func (g *Game) catalogTriggers(s possibleSource, t pendingTrigger) []foundTrigger {
	var found []foundTrigger
	for i, e := range g.events {
		if g.triggersOn(t.ability.Trigger, s, e) {
			found = append(found, foundTrigger{t, i})
		}
	}
	return found
}

// triggers returns the ability, of a card of a [Catalog], once for each time it triggers on the events of the batch its source sees (603.2c)
// with the condition of its intervening "if" clause holding (603.4).
func (g *Game) triggers(seen model.List[model.Event], t pendingTrigger) []foundTrigger {
	if seen.Len() == 0 {
		return nil
	}
	v := g.view(t.Source, t.controller)
	var found []foundTrigger
	event := 0
	for _, tr := range t.ability.triggered.Triggers(v, seen) {
		if tr.If(v) {
			t.triggering = tr
			event = g.indexOfFirst(tr.Events(), event)
			found = append(found, foundTrigger{t, event})
		}
	}
	return found
}

// indexOfFirst returns the index in the batch of the first of the events; one past the last if none of them is in it.
// It looks from the index on first, as a trigger condition goes through the batch in order.
func (g *Game) indexOfFirst(events []model.Event, from int) int {
	if len(events) == 0 {
		return len(g.events)
	}
	from = min(from, len(g.events))
	if i := slices.Index(g.events[from:], events[0]); i >= 0 {
		return from + i
	}
	if i := slices.Index(g.events[:from], events[0]); i >= 0 {
		return i
	}
	return len(g.events)
}

// batch is the events that happened at once, as each source sees them. Sources share what they see.
type batch struct {
	all         []model.Event
	split       bool          // ahead and back are worked out
	ahead, back []model.Event // what a source that entered its zone in the batch sees, and what one that left it sees
}

// seenBy returns the events the source sees: all of them if it is in its zone immediately before and after the batch,
// or else those that are looked back on (603.10a) or the others (603.10).
func (b *batch) seenBy(s possibleSource) model.List[model.Event] {
	if !s.entered && !s.left {
		return model.ListOf(b.all...)
	}
	if !b.split {
		for _, e := range b.all {
			if left, ok := e.(model.LeftZone); ok && looksBack(left) {
				b.back = append(b.back, e)
			} else {
				b.ahead = append(b.ahead, e)
			}
		}
		b.split = true
	}
	switch {
	case s.sawLookingBack():
		return model.ListOf(b.back...)
	case s.saw():
		return model.ListOf(b.ahead...)
	default: // it entered and left in the batch
		return model.List[model.Event]{}
	}
}

// possibleSource is an object with a triggered ability functioning in the zone it was in immediately before or immediately after the batch of events.
type possibleSource struct {
	id   ObjectID
	zone zone // the zone it is in, or was in as it left
	// entered and left report whether it entered or left its zone in the batch.
	entered, left bool
}

// looksBack reports whether the abilities that trigger on the object leaving its zone look back in time (603.10a): it left the battlefield or a graveyard,
// or was put into a hand or library from a zone whose objects all players can see (400.2).
func looksBack(e model.LeftZone) bool {
	switch e.From {
	case zoneBattlefield, zoneGraveyard:
		return true
	case zoneStack, zoneExile, zoneCommand:
		return e.To == zoneHand || e.To == zoneLibrary
	case zoneLibrary, zoneHand:
		return false
	default:
		return false
	}
}

// saw reports whether the source was in its zone immediately after the batch (603.10).
func (s possibleSource) saw() bool { return !s.left }

// sawLookingBack reports whether the source was in its zone immediately before the batch (603.10a).
func (s possibleSource) sawLookingBack() bool { return !s.entered }

// possibleSources returns the objects with a triggered ability functioning in the zone they are in, or left in the batch (113.6), in the order they became objects.
// It looks only through the zones where one of the game's cards has such an ability, and not through hands and libraries, whose cards aren't visible to all players (603.2f):
// [NewCatalog] rejects an ability functioning there.
func (g *Game) possibleSources() []possibleSource {
	var sources []possibleSource
	entered := ObjectID(len(g.objects)) // the first object that entered a zone in the batch: the later ones did too
	for _, e := range g.events {
		switch e := e.(type) {
		case model.EnteredZone:
			entered = min(entered, e.Object)
		case model.LeftZone:
			if g.mayTrigger(e.Object) {
				sources = append(sources, possibleSource{id: e.Object, zone: e.From, left: true})
			}
		}
	}
	for _, z := range [...]zone{zoneBattlefield, zoneGraveyard, zoneStack, zoneExile, zoneCommand} {
		if !g.triggerZones.Has(z) {
			continue
		}
		owners := PlayerID(1) // any owner stands for all in a zone all players share
		if z.IsOwned() {
			owners = g.playerCount()
		}
		for p := range owners {
			for _, id := range *g.zoneList(z, p) {
				if g.mayTrigger(id) {
					sources = append(sources, possibleSource{id: id, zone: z})
				}
			}
		}
	}
	for i := range sources {
		sources[i].entered = sources[i].id >= entered
	}
	slices.SortFunc(sources, func(a, b possibleSource) int { return cmp.Compare(a.id, b.id) })
	return sources
}

// mayTrigger reports whether the object has a triggered ability printed on its card that functions in the zone it is in, or last was in.
// An ability an effect gives it will count too, once an effect can (613.1f).
func (g *Game) mayTrigger(id ObjectID) bool {
	o := &g.objects[id]
	return g.cards[o.card].triggerZones.Has(o.zone)
}

// triggersOn reports whether the trigger condition of the source's ability is met by the event (603.2).
func (g *Game) triggersOn(t Trigger, s possibleSource, e model.Event) bool {
	switch e := e.(type) {
	case model.LeftZone:
		return t.Kind == TriggerKindCreatureYouControlDies && e.Dies() && s.sawLookingBack() && g.isCreature(e.Object) && g.controller(e.Object) == g.controller(s.id)
	case model.EnteredZone:
		return t.Kind == TriggerKindEnters && e.To == zoneBattlefield && g.entersFor(t, s, e.Object)
	case model.DamageDealt:
		return t.Kind == TriggerKindDealsCombatDamageToAPlayer && e.Combat && isPlayer(e.To) && e.Source == s.id && s.saw()
	case model.BecameTarget:
		return t.Kind == TriggerKindBecomesTargetOfSpell && g.becameTargetOfSpell(t, s, e)
	case model.SpellCast:
		return t.Kind == TriggerKindYouCastSpell && g.controller(e.Spell) == g.controller(s.id) && g.view(s.id, g.controller(s.id)).matches(&t.Filter, e.Spell) && s.saw()
	case model.Proliferated:
		return t.Kind == TriggerKindYouProliferate && e.Player == g.controller(s.id) && s.saw()
	case model.StepBegan:
		return t.Kind == TriggerKindBeginningOfYourStep && e.Step == t.Step && e.Active == g.controller(s.id) && s.saw()
	default:
		return false
	}
}

// entersFor reports whether the permanent entering is one the trigger is about: the source itself, or one matching the trigger's filter, relative to the source's controller.
func (g *Game) entersFor(t Trigger, s possibleSource, entering ObjectID) bool {
	if t.Self {
		return entering == s.id
	}
	return s.saw() && g.view(s.id, g.controller(s.id)).matches(&t.Filter, entering)
}

// becameTargetOfSpell reports whether the event is a permanent matching the trigger's filter, relative to the source's controller, becoming the target of a spell,
// with the source on the battlefield (603.2e). A creature spell isn't a creature (109.2), so it doesn't count.
func (g *Game) becameTargetOfSpell(t Trigger, s possibleSource, e model.BecameTarget) bool {
	return !g.isAbility(e.Of) && g.permanent(e.Object) != nil && g.view(s.id, g.controller(s.id)).matches(&t.Filter, e.Object) && s.saw()
}

func isPlayer(r model.Recipient) bool {
	_, ok := r.Player()
	return ok
}
