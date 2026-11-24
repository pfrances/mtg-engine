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
	triggering model.Triggering // what this triggering determined; nil for an ability of the catalog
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
	candidates := g.targetCandidates(ability.Targets, controller)
	if slices.ContainsFunc(candidates, func(legal []Target) bool { return len(legal) == 0 }) {
		g.removeObject(id) // 603.3d
		return
	}
	targets := g.chooser.Targets(g, controller, id, candidates)
	if g.checkTargets(ability.Targets, targets, controller) != nil {
		g.removeObject(id)
		return
	}
	g.setTargets(id, targets)
}

// triggered returns the triggered abilities the batch of events that just happened triggers, in the order the events happened, then by source.
// The sources checked are the permanents on the battlefield immediately after the batch (603.10),
// and also immediately before it for an ability that looks back in time (603.10a), using their last known information.
// It runs as the batch closes, so each source's controller and abilities, and the state its trigger condition reads, are those of that moment.
func (g *Game) triggered() []pendingTrigger {
	if len(g.events) == 0 {
		return nil
	}
	var found []foundTrigger
	for _, s := range g.possibleSources() {
		abilities := g.characteristics(s.id).abilities
		for i := range abilities {
			a := &abilities[i]
			t := pendingTrigger{Source: s.id, Ability: i, controller: g.controller(s.id), ability: a}
			if a.triggered == nil {
				found = append(found, g.catalogTriggers(s, t)...)
			} else if a.zones.Has(s.zone) { // 113.6
				found = append(found, g.triggers(s, t)...)
			}
		}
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

// catalogTriggers returns the ability, of the engine's own catalog, once for each event of the batch it triggers on (603.2c).
func (g *Game) catalogTriggers(s possibleSource, t pendingTrigger) []foundTrigger {
	if s.zone != zoneBattlefield {
		return nil
	}
	var found []foundTrigger
	for i, e := range g.events {
		if g.triggersOn(t.ability.Trigger, s, e) {
			found = append(found, foundTrigger{t, i})
		}
	}
	return found
}

// triggers returns the ability, of a card of the [Config], once for each time it triggers on the events of the batch its source sees (603.2c)
// with the condition of its intervening "if" clause holding (603.4).
func (g *Game) triggers(s possibleSource, t pendingTrigger) []foundTrigger {
	var seen []model.Event
	for _, e := range g.events {
		if s.sees(e) {
			seen = append(seen, e)
		}
	}
	v := &view{g: g, source: s.id, you: t.controller}
	var found []foundTrigger
	for _, tr := range t.ability.triggered.Triggers(v, model.ListOf(seen...)) {
		if tr.If(v) {
			t.triggering = tr
			found = append(found, foundTrigger{t, g.indexOfFirst(tr.Events())})
		}
	}
	return found
}

// indexOfFirst returns the index in the batch of the first of the events; one past the last if none of them is in it.
func (g *Game) indexOfFirst(events []model.Event) int {
	i := slices.IndexFunc(g.events, func(e model.Event) bool { return slices.Contains(events, e) })
	if i < 0 {
		return len(g.events)
	}
	return i
}

// possibleSource is an object that was on the battlefield or in a graveyard immediately before or immediately after the batch of events.
type possibleSource struct {
	id   ObjectID
	zone zone // the zone it is in, or was in as it left
	// entered and left report whether it entered or left its zone in the batch.
	entered, left bool
}

// sees reports whether the source sees the event: whether it was in its zone immediately after the batch (603.10),
// or immediately before for an event that is looked back on (603.10a).
func (s possibleSource) sees(e model.Event) bool {
	if e, ok := e.(model.LeftZone); ok && looksBack(e) {
		return s.sawLookingBack()
	}
	return s.saw()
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

// saw reports whether the permanent was on the battlefield immediately after the batch (603.10).
func (s possibleSource) saw() bool { return !s.left }

// sawLookingBack reports whether the permanent was on the battlefield immediately before the batch (603.10a).
func (s possibleSource) sawLookingBack() bool { return !s.entered }

// possibleSources returns the objects on the battlefield or in a graveyard now, or that left one in the batch, in the order they became objects.
func (g *Game) possibleSources() []possibleSource {
	ids := slices.Clone(g.battlefield)
	for p := range g.players {
		ids = append(ids, g.players[p].graveyard...)
	}
	entered, left := map[ObjectID]bool{}, map[ObjectID]bool{}
	for _, e := range g.events {
		switch e := e.(type) {
		case model.EnteredZone:
			entered[e.Object] = true
		case model.LeftZone:
			left[e.Object] = true
			if e.From == zoneBattlefield || e.From == zoneGraveyard {
				ids = append(ids, e.Object)
			}
		}
	}
	slices.Sort(ids)
	sources := make([]possibleSource, 0, len(ids))
	for _, id := range ids {
		sources = append(sources, possibleSource{id: id, zone: g.objects[id].zone, entered: entered[id], left: left[id]})
	}
	return sources
}

// triggersOn reports whether the trigger condition of the source's ability is met by the event (603.2).
func (g *Game) triggersOn(t Trigger, s possibleSource, e model.Event) bool {
	switch e := e.(type) {
	case model.LeftZone:
		return t.Kind == TriggerKindCreatureYouControlDies && e.Dies() && s.sawLookingBack() && g.isCreature(e.Object) && g.controller(e.Object) == g.controller(s.id)
	case model.EnteredZone:
		return t.Kind == TriggerKindEnters && e.To == zoneBattlefield && g.entersFor(t, s, e.Object)
	case model.DamageDealt:
		return t.Kind == TriggerKindDealsCombatDamageToAPlayer && e.Combat && e.ToPlayer() && e.Source == s.id && s.saw()
	case model.BecameTarget:
		return t.Kind == TriggerKindBecomesTargetOfSpell && g.becameTargetOfSpell(t, s, e)
	case model.SpellCast:
		return t.Kind == TriggerKindYouCastSpell && g.controller(e.Spell) == g.controller(s.id) && g.matches(t.Filter, e.Spell, g.controller(s.id)) && s.saw()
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
	return s.saw() && g.matches(t.Filter, entering, g.controller(s.id))
}

// becameTargetOfSpell reports whether the event is a permanent matching the trigger's filter, relative to the source's controller, becoming the target of a spell,
// with the source on the battlefield (603.2e). A creature spell isn't a creature (109.2), so it doesn't count.
func (g *Game) becameTargetOfSpell(t Trigger, s possibleSource, e model.BecameTarget) bool {
	return !g.isAbility(e.Of) && g.permanent(e.Object) != nil && g.matches(t.Filter, e.Object, g.controller(s.id)) && s.saw()
}
