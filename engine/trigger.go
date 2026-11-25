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
	// Condition is a short description of the trigger condition of an ability of a card of a [Catalog], for what chooses; empty if it has none.
	Condition string

	triggering *model.Triggering // what this triggering determined; nil for an ability of one of the engine's own cards
}

// Causes returns the events that caused it to trigger (603.2d), which tell from each other the times an ability triggers at once; none for an ability of one of the engine's own cards.
func (t TriggeredAbility) Causes() []model.Event {
	if t.triggering == nil {
		return nil
	}
	return t.triggering.Causes()
}

// pendingTrigger is a triggered ability waiting to be put on the stack, with what it was as it triggered:
// the player who controlled its source then, who controls it (603.3a, 109.4b), and the ability of the source it is.
type pendingTrigger struct {
	TriggeredAbility

	controller PlayerID
	ability    *Ability // points into the source's [CardDef], so it is read-only
}

// Triggered returns the triggered abilities that wait to be put on the stack (603.3), in the order they triggered.
func (g *Game) Triggered() []TriggeredAbility {
	triggered := make([]TriggeredAbility, len(g.pending))
	for i, t := range g.pending {
		triggered[i] = t.TriggeredAbility
	}
	return triggered
}

// putTriggersOnStack puts the triggered abilities waiting to be put on the stack on it, and forgets them:
// each player in APNAP order puts the ones they control (603.3b). It reports whether it put any.
// Every player orders theirs before any goes on the stack, so that each of those choices sees the same game, every ability still waiting.
func (g *Game) putTriggersOnStack() bool {
	type ordered struct {
		player    PlayerID
		triggered []Option
	}
	var orders []ordered
	for i := range g.playerCount() {
		p := (g.active + i) % g.playerCount() // APNAP order (101.4)
		if g.players[p].lost {
			continue // 800.4a: an ability its controller would control after leaving the game ceases to exist
		}
		var theirs []Option
		for _, t := range g.pending {
			if t.controller == p {
				theirs = append(theirs, Option{Kind: OptionKindTriggered, Object: t.Source, Number: t.ID, Text: t.Condition})
			}
		}
		if len(theirs) > 0 {
			c := Choice{Player: p, Purpose: model.Purpose{Action: model.ActionOrderTriggers}, Options: theirs, Least: len(theirs), Most: len(theirs), Ordered: true}
			orders = append(orders, ordered{p, g.choose(c)})
		}
	}
	pending := g.pending
	g.pending = nil
	for _, o := range orders {
		for _, t := range o.triggered {
			i := slices.IndexFunc(pending, func(pt pendingTrigger) bool { return pt.ID == t.Number })
			g.putTrigger(pending[i], o.player)
		}
	}
	return len(orders) > 0
}

// putTrigger puts the triggered ability on the stack under the controller's control (603.3), who chooses its modes, if it is modal (603.3c), then their targets (603.3d);
// an ability for which no mode is chosen, or for which there is no legal choice, is removed from the stack instead.
func (g *Game) putTrigger(t pendingTrigger, controller PlayerID) {
	id := g.putAbility(t.Source, t.ability, controller)
	g.objects[id].triggering = t.triggering
	g.objects[id].x = g.xAsEntered(t)
	modes, targets, ok := g.chooseAnnounced(id, g.options(t.ability.announcement(t.triggering), g.viewOf(id), id), controller)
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
		c.Options = append(c.Options, targetOption(candidate))
	}
	var targets []Target
	for _, o := range g.choose(c) {
		targets = append(targets, o.target())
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
			return g.objects[e.Was].x
		}
	}
	return 0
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
		abilities := g.characteristics(s.id).abilities
		for i := range abilities {
			a := &abilities[i]
			zones, kinds := a.triggersIn()
			if !zones.Has(s.zone) || kinds&b.kinds == 0 { // 113.6
				continue
			}
			t := pendingTrigger{Source: s.id, Ability: i, controller: g.controller(s.id), ability: a}
			if a.triggered == nil {
				found = append(found, g.catalogTriggers(&b, s, t)...)
			} else {
				found = append(found, g.triggers(&b, s, t)...)
			}
		}
	}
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

// catalogTriggers returns the ability, of one of the engine's own cards, once for each event of the batch it triggers on (603.2c).
func (g *Game) catalogTriggers(b *batch, s possibleSource, t pendingTrigger) []foundTrigger {
	var found []foundTrigger
	for i, e := range b.events {
		if g.triggersOn(t.ability.Trigger, s, e) {
			found = append(found, foundTrigger{t, i})
		}
	}
	return found
}

// triggers returns the ability, of a card of a [Catalog], once for each time it triggers on the events of the batch its source sees (603.2c)
// with the condition of its intervening "if" clause holding (603.4).
func (g *Game) triggers(b *batch, s possibleSource, t pendingTrigger) []foundTrigger {
	if s.entered && s.left {
		return nil // it was in its zone neither immediately before nor immediately after the batch
	}
	v := g.view(t.Source, t.controller)
	triggerings := t.ability.triggered.Triggers(v, b.seenBy(s))
	var found []foundTrigger
	for i := range triggerings {
		if triggerings[i].If(v) {
			t.triggering = &triggerings[i]
			t.Condition = t.ability.triggered.String()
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

// saw reports whether the source was in its zone immediately after the batch (603.10).
func (s possibleSource) saw() bool { return !s.left }

// sawLookingBack reports whether the source was in its zone immediately before the batch (603.10a).
func (s possibleSource) sawLookingBack() bool { return !s.entered }

// possibleSources returns the objects with an ability that can trigger on the kinds of events of the batch and that functions in the zone they are in, or left in the batch (113.6),
// in the order they became objects. It looks only through the zones where one of the game's cards has such an ability,
// and not through hands and libraries: [NewCatalog] rejects an ability functioning there, as the engine has nothing yet that shows all players such a card (603.2f).
func (g *Game) possibleSources(b *batch) []possibleSource {
	var sources []possibleSource
	entered := ObjectID(len(g.objects)) // the first object that entered a zone in the batch: the later ones did too
	for _, e := range b.events {
		switch e := e.(type) {
		case model.EnteredZone:
			entered = min(entered, e.Object)
		case model.LeftZone:
			if g.mayTrigger(e.Object, b.kinds) {
				sources = append(sources, possibleSource{id: e.Object, zone: e.From, left: true})
			}
		}
	}
	for _, z := range [...]zone{zoneBattlefield, zoneGraveyard, zoneStack, zoneExile, zoneCommand} {
		if g.triggerKinds[z]&b.kinds == 0 {
			continue
		}
		owners := PlayerID(1) // any owner stands for all in a zone all players share
		if z.IsOwned() {
			owners = g.playerCount()
		}
		for p := range owners {
			for _, id := range *g.zoneList(z, p) {
				if g.mayTrigger(id, b.kinds) {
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

// mayTrigger reports whether a triggered ability printed on the object's card functions in the zone it is in, or last was in, and one can trigger on the kinds of events.
// An ability an effect gives it will count too, once an effect can (613.1f).
func (g *Game) mayTrigger(id ObjectID, kinds model.EventKinds) bool {
	o := &g.objects[id]
	c := &g.cards[o.card]
	return c.triggerKinds&kinds != 0 && c.triggerZones.Has(o.zone)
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
