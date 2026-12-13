package engine

import (
	"cmp"
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// TriggeredAbility is a triggered ability that has triggered and waits to be put on the stack (603.3).
// It is controlled by the player who controlled its source as it triggered (603.3a).
type TriggeredAbility struct {
	Source  ObjectID // the object whose ability triggered (113.7), which may have ceased to exist since (603.10a)
	Ability int      // the index of the ability among the source's abilities as it triggered, static ones included
	// ID identifies this triggering in the game: an ability can trigger several times at once (603.2c), on different events.
	ID int
	// Condition is a short description of the trigger condition of an ability of a card of a [Catalog], for what chooses; empty if it has none.
	Condition string

	triggering *model.Triggering // what this triggering determined; nil for an ability the engine itself puts on the stack
}

// Causes returns the events that caused it to trigger (603.2d), which tell from each other the times an ability triggers at once; none for an ability the engine itself puts on the stack.
func (t TriggeredAbility) Causes() []model.Event {
	if t.triggering == nil {
		return nil
	}
	return t.triggering.Causes()
}

// noAbilityIndex is the index of the ability of a triggered ability that isn't one of the abilities of its source: a reflexive (603.12) or a delayed (603.7) one.
const noAbilityIndex = -1

// pendingTrigger is a triggered ability waiting to be put on the stack, with what it was as it triggered:
// the player who controlled its source then, who controls it (603.3a, 109.4b), and the ability of the source it is.
type pendingTrigger struct {
	TriggeredAbility

	controller PlayerID
	// ability is what it is on the stack: its source's triggered ability, or [noAbility].
	ability onStack
}

// Triggered returns the triggered abilities that wait to be put on the stack (603.3), in the order they triggered.
func (g *Game) Triggered() []TriggeredAbility {
	triggered := make([]TriggeredAbility, len(g.pending))
	for i, t := range g.pending {
		triggered[i] = t.TriggeredAbility
	}
	return triggered
}

// putTriggersOnStack puts the triggered abilities waiting to be put on the stack on it:
// each player in APNAP order puts the ones they control (603.3b), in the order they choose, knowing what the players before them chose (101.4b).
// Those that trigger as it does go on waiting. It reports whether it put any.
func (g *Game) putTriggersOnStack() (put bool) {
	if len(g.pending) == 0 {
		return false
	}
	triggered := g.triggerings // those with a later ID trigger meanwhile
	for _, p := range g.players.InAPNAPOrder(g.turn.Active()) {
		c := Choice{Player: p, Purpose: model.Purpose{Action: model.ActionOrderTriggers}, Ordered: true}
		for _, t := range g.pending {
			if t.controller == p && t.ID <= triggered {
				c.Options = append(c.Options, Option{Kind: OptionKindTriggered, Object: t.Source, Number: t.ID, Text: t.Condition})
			}
		}
		c.Least, c.Most = len(c.Options), len(c.Options)
		for _, o := range g.choose(c) {
			i := slices.IndexFunc(g.pending, func(t pendingTrigger) bool { return t.ID == o.Number })
			t := g.pending[i]
			g.pending = slices.Delete(g.pending, i, i+1)
			g.putTrigger(t, p)
			put = true
		}
	}
	// 800.4a: an ability its controller would control after leaving the game ceases to exist.
	g.pending = slices.DeleteFunc(g.pending, func(t pendingTrigger) bool { return !g.players.InGame(t.controller) })
	return put
}

// putTrigger puts the triggered ability on the stack under the controller's control (603.3), who chooses its modes, if it is modal (603.3c), then their targets (603.3d);
// an ability for which no mode is chosen, or for which there is no legal choice, is removed from the stack instead.
func (g *Game) putTrigger(t pendingTrigger, controller PlayerID) {
	id := g.putAbility(t.Source, t.ability, controller)
	g.objects.byID[id].triggering = t.triggering
	g.objects.byID[id].x = g.xAsEntered(t)
	modes, targets, ok := g.chooseAnnounced(id, g.options(t.ability.Announcement(t.triggering), g.viewOf(id), id), controller)
	if !ok {
		g.removeObject(id) // 603.3c-d
		return
	}
	g.setChoices(id, modes, targets)
}

// chooseAnnounced has the player choose, among the options, the modes and targets of the triggered ability they put on the stack (603.3c-d);
// ok is false if no mode is chosen, or none can be.
func (g *Game) chooseAnnounced(id ObjectID, o Options, p PlayerID) (modes []int, targets [][]Target, ok bool) {
	if len(o.Modes) == 0 || (!o.MoreThanOnce && len(o.Modes) < o.Least) {
		return nil, nil, false
	}
	most := o.Most
	if !o.MoreThanOnce {
		most = min(most, len(o.Modes))
	}
	chosen := []Option{{}}
	if len(o.Modes) > 1 || o.Least != 1 || most != 1 {
		c := Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionChooseMode}, Least: o.Least, Most: most, MoreThanOnce: o.MoreThanOnce}
		for i, m := range o.Modes {
			c.Options = append(c.Options, Option{Kind: OptionKindText, Number: i, Text: m.Text})
		}
		chosen = g.choose(c)
	}
	slices.SortFunc(chosen, func(a, b Option) int { return cmp.Compare(a.Number, b.Number) }) // the order printed
	for _, m := range chosen {
		mode := o.Modes[m.Number]
		modes = append(modes, mode.Mode)
		for _, t := range mode.Targets {
			targets = append(targets, g.chooseTargets(id, t, mode.Text, p))
		}
	}
	return modes, targets, len(modes) > 0
}

// chooseTargets has the player choose the targets for an instance of the word "target" of the triggered ability they put on the stack, in the mode with the text.
func (g *Game) chooseTargets(id ObjectID, t TargetOptions, text string, p PlayerID) []Target {
	c := Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionTarget}, Text: text, Least: t.Least, Most: min(t.Most, len(t.Candidates))}
	for _, candidate := range t.Candidates {
		c.Options = append(c.Options, choosing.TargetOption(candidate))
	}
	var targets []Target
	for _, o := range g.choose(c) {
		targets = append(targets, choosing.TargetOf(o))
	}
	return targets
}

// xAsEntered returns X for a triggered ability that triggered as its source entered: the value announced for the spell that became it (107.3m); 0 for any other.
func (g *Game) xAsEntered(t pendingTrigger) int {
	if t.triggering == nil {
		return 0
	}
	for _, e := range t.triggering.Causes() {
		if e, ok := e.(model.EnteredZone); ok && e.Object == t.Source && e.To == zoneBattlefield && e.From == zoneStack {
			return g.objects.byID[e.Was].x
		}
	}
	return 0
}

// collectTriggered has the triggered abilities the events trigger wait to be put on the stack (603.3).
func (g *Game) collectTriggered(events []model.Event) {
	g.pending = append(g.pending, g.triggered(events)...)
}

// triggered returns the triggered abilities the batch of events that just happened triggers, in the order the events happened, then by source.
// The sources checked are the objects that exist immediately after the batch (603.10),
// and also immediately before it for an ability that looks back in time (603.10a), using their last known information.
// It runs as the batch closes, so each source's controller and abilities, and the state its trigger condition reads, are those of that moment.
func (g *Game) triggered(events []model.Event) []pendingTrigger {
	if len(events) == 0 {
		return nil
	}
	var found []foundTrigger
	b := batch{events: events, kinds: model.KindsOf(events...)}
	for _, s := range g.possibleSources(&b) {
		for i, h := range g.characteristics(s.id).Abilities {
			a, ok := h.Def.(*cardtext.TriggeredDef)
			if !ok || !a.Zones.Has(s.zone) || a.Ability.Kinds()&b.kinds == 0 { // 113.6
				continue
			}
			t := pendingTrigger{Source: s.id, Ability: i, controller: g.controller(s.id), ability: a}
			found = append(found, g.triggers(&b, s, t, a.Ability)...)
		}
	}
	found = append(found, g.triggerDelayed(&b)...)
	if len(found) == 0 {
		return nil
	}
	next := make([]int, len(events)+1) // where the next ability each event triggers goes, once the abilities of the events before it are counted
	for _, f := range found {
		next[f.event+1]++
	}
	for e := range events {
		next[e+1] += next[e]
	}
	triggered := make([]pendingTrigger, len(found))
	for _, f := range found {
		triggered[next[f.event]] = f.pendingTrigger
		next[f.event]++
	}
	for i := range triggered {
		g.triggerings++
		triggered[i].ID = g.triggerings
	}
	return triggered
}

// foundTrigger is an ability that triggered, with the index in the batch of the first event that triggered it.
type foundTrigger struct {
	pendingTrigger

	event int
}

// triggers returns the ability of a card, a, once for each time it triggers on the events of the batch its source sees (603.2c)
// with the condition of its intervening "if" clause holding (603.4).
func (g *Game) triggers(b *batch, s possibleSource, t pendingTrigger, a *model.TriggeredAbility) []foundTrigger {
	if s.entered && s.left {
		return nil // it was in its zone neither immediately before nor immediately after the batch
	}
	return g.triggersOn(t, *a, b.seenBy(s))
}

// triggersOn returns the triggerings of the ability on the events its source sees, in the order of their first events, with the condition of the intervening "if" clause holding (603.4).
// t is the pending trigger each one is, but for what it determined.
func (g *Game) triggersOn(t pendingTrigger, a model.TriggeredAbility, seen model.Batch) []foundTrigger {
	v := g.view(t.Source, t.controller)
	triggerings := a.Triggers(v, seen)
	var found []foundTrigger
	for i := range triggerings {
		if triggerings[i].If(v) {
			t.triggering = &triggerings[i]
			g.checkTriggering(t.Source, t.triggering)
			t.Condition = a.String()
			found = append(found, foundTrigger{t, t.triggering.First()})
		}
	}
	return found
}

// batch is the events that happened at once, as each source sees them. Sources share what they see.
type batch struct {
	events []model.Event
	kinds  model.EventKinds
	// hiddenAhead are the events a source that entered its zone in the batch doesn't see, and hiddenBack those that one that left it doesn't; nil until a source needs them.
	hiddenAhead, hiddenBack []bool
}

// seenBy returns the events the source sees: all of them if it is in its zone immediately before and after the batch,
// or else those that are looked back on if it left (603.10a), or the others if it entered (603.10).
func (b *batch) seenBy(s possibleSource) model.Batch {
	if !s.entered && !s.left {
		return model.Batch{Events: b.events}
	}
	if b.hiddenAhead == nil {
		b.hiddenAhead, b.hiddenBack = make([]bool, len(b.events)), make([]bool, len(b.events))
		for i, e := range b.events {
			left, ok := e.(model.LeftZone)
			b.hiddenAhead[i] = ok && looksBack(left)
			b.hiddenBack[i] = !b.hiddenAhead[i]
		}
	}
	if s.left {
		return model.Batch{Events: b.events, Hidden: b.hiddenBack}
	}
	return model.Batch{Events: b.events, Hidden: b.hiddenAhead}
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

// possibleSources returns the objects with an ability that can trigger on the kinds of events of the batch and that functions in the zone they are in, or left in the batch (113.6),
// in the order they became objects. It looks only through the zones where one of the game's cards has such an ability,
// and not through hands and libraries: [NewCatalog] rejects an ability functioning there, as the engine has nothing yet that shows all players such a card (603.2f).
// On the battlefield, it also looks through the permanents if an effect may grant one such an ability now, as the [layers.Summary] of the generation counts them (613.1f).
//
// TODO(#155): a permanent that stays on the battlefield doesn't look back at an ability that a permanent that left in the batch granted it, such as a "dies" ability (603.10a), for two reasons:
// the summary is the one after the batch, so the pre-filter doesn't look for it, and [Game.triggered] reads the abilities such a source has after the batch, which no longer include it.
// Both need the table from before the batch. No card grants one.
func (g *Game) possibleSources(b *batch) []possibleSource {
	var sources []possibleSource
	entered := ObjectID(len(g.objects.byID)) // the first object that entered a zone in the batch: the later ones did too
	for _, e := range b.events {
		switch e := e.(type) { //nolint:gochecksumtype // only the zone changes tell which objects may trigger
		case model.EnteredZone:
			entered = min(entered, e.Object)
		case model.LeftZone:
			var granted model.EventKinds
			if e.From == zoneBattlefield {
				granted = g.lastKnownTriggerKinds(e.Object)
			}
			if g.mayTrigger(e.Object, b.kinds, granted) {
				sources = append(sources, possibleSource{id: e.Object, zone: e.From, left: true})
			}
		default: // the other events move no object
		}
	}
	granted := g.layers.Summary((*layerInput)(g)).GrantedTriggers
	for _, z := range [...]zone{zoneBattlefield, zoneGraveyard, zoneStack, zoneExile, zoneCommand} {
		kinds := g.triggerKinds[z]
		if z == zoneBattlefield {
			kinds |= granted
		}
		if kinds&b.kinds == 0 {
			continue
		}
		owners := PlayerID(1) // any owner stands for all in a zone all players share
		if listedByOwner(z) {
			owners = g.players.Count()
		}
		for p := range owners {
			for _, id := range *g.objects.zoneList(z, p) {
				if g.mayTrigger(id, b.kinds, granted) {
					sources = append(sources, possibleSource{id: id, zone: z})
				}
			}
		}
	}
	for i := range sources {
		sources[i].entered = sources[i].id >= entered
	}
	slices.SortFunc(sources, func(a, b possibleSource) int { return cmp.Compare(a.id, b.id) })
	if g.recomputes(&g.sampled.sources) {
		g.recomputeSources(b, sources)
	}
	return sources
}

// mayTrigger reports whether the object may have a triggered ability that functions in the zone it is in, or last was in, and can trigger on the kinds of events:
// one printed on its card, or, for a permanent, one an effect may grant it (613.1f), of the granted kinds. A permanent that left the battlefield was last there,
// so a granted "dies" ability counts.
func (g *Game) mayTrigger(id ObjectID, kinds, granted model.EventKinds) bool {
	o := &g.objects.byID[id]
	c := &g.objects.cards[o.card]
	return c.triggerKinds&kinds != 0 && c.triggerZones.Has(o.Zone) || o.Zone == zoneBattlefield && granted&kinds != 0
}

// lastKnownTriggerKinds returns the kinds of events the triggered abilities the permanent had as it left the battlefield can trigger on, granted ones included (603.10a, 608.2h):
// what it had immediately before the event, but for what another move of the same event had already taken from it ([Game.takeOut]).
//
// TODO(#155): that is a known gap, not intended behavior: when two permanents leave together and one grants the other a "dies" ability, the grantee can lose it to the earlier move before its own
// last known information is taken (603.10a).
func (g *Game) lastKnownTriggerKinds(id ObjectID) model.EventKinds {
	var kinds model.EventKinds
	if c := g.objects.byID[id].LastKnown; c != nil {
		for _, h := range c.Abilities {
			if a, ok := h.Def.(*cardtext.TriggeredDef); ok {
				kinds |= a.Ability.Kinds()
			}
		}
	}
	return kinds
}

// delayedTriggeredAbility is a delayed triggered ability (603.7) that was created and hasn't triggered yet, with what it was as it was created:
// its source and its controller, the player who controlled what created it as it resolved (603.7d-e). It is not an ability of any object.
type delayedTriggeredAbility struct {
	source     ObjectID
	controller PlayerID
	ability    model.TriggeredAbility
}

// pending returns what the delayed triggered ability is as it triggers: an ability of no object ([noAbility]), controlled by the player who controlled what created it.
func (d delayedTriggeredAbility) pending() pendingTrigger {
	return pendingTrigger{Source: d.source, Ability: noAbilityIndex, controller: d.controller, ability: noAbility{}}
}

// createDelayed creates the delayed triggered ability (603.7a): events that happened before it was created don't trigger it, as it is checked only against the batches that close later.
func (g *Game) createDelayed(source ObjectID, controller PlayerID, a model.TriggeredAbility) {
	if !g.checkDelayed(source, a) {
		return
	}
	g.delayed = append(g.delayed, delayedTriggeredAbility{source: source, controller: controller, ability: a})
}

// triggerDelayed returns the delayed triggered abilities the batch triggers, each at its first triggering only (603.7b), and forgets them.
func (g *Game) triggerDelayed(b *batch) []foundTrigger {
	var found []foundTrigger
	remaining := g.delayed[:0]
	for _, d := range g.delayed {
		if d.ability.Kinds()&b.kinds == 0 {
			remaining = append(remaining, d)
			continue
		}
		triggered := g.triggersOn(d.pending(), d.ability, model.Batch{Events: b.events})
		if len(triggered) == 0 {
			remaining = append(remaining, d)
			continue
		}
		found = append(found, triggered[0]) // 603.7b
	}
	clear(g.delayed[len(remaining):])
	g.delayed = remaining
	return found
}
