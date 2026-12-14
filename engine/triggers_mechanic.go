package engine

import (
	"cmp"
	"fmt"
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Abilities trigger on what happens, wait, and are put on the stack the next time a player would receive priority (603).
// It asks the game for each thing that is another's, through the interfaces below.

// triggerChecking is what telling of a card's mistake asks, which no catalog could check ([Checks.Cards]).
type triggerChecking interface {
	ChecksCards() bool
	Name(id ObjectID) string
	Report(err error)
}

// triggerViewing is what reading what a source's ability triggers on asks.
type triggerViewing interface {
	triggerChecking
	View(source ObjectID, you PlayerID) model.View // the game as the source sees it for the player
}

// triggersWriter is what writing the triggered abilities for the fingerprint asks (see [Game.fingerprint]).
type triggersWriter interface {
	Num(n int)
	Bits(s uint64)
	LineOf(part string, index int)
	Pending(p *pendingTrigger)
	Delayed(d *delayedTriggeredAbility)
}

// sourceTraits is what telling whether an object may have an ability that triggers asks.
type sourceTraits interface {
	Zone(id ObjectID) model.Zone
	CardTriggers(id ObjectID) (model.ZoneSet, model.EventKinds) // where the abilities of its card function (113.6), and what they can trigger on
	LastKnown(id ObjectID) *layers.Characteristics              // nil for an object that hasn't left its zone
}

// sourceRecomputing is what comparing the sources found with every permanent that could be one asks ([Checks.RecomputeEvery]).
type sourceRecomputing interface {
	Table() []layers.Row // the characteristics of each permanent (613)
	Report(err error)
}

// sourceScanning is what looking for the objects whose abilities can trigger on a batch of events asks.
type sourceScanning interface {
	sourceTraits
	sourceRecomputing
	IDs() ObjectID // how many IDs objects have had
	GrantedTriggers() model.EventKinds
	Count() PlayerID
	Listed(z model.Zone, owner PlayerID) []ObjectID // the objects in the zone, of the owner for a zone each player has their own of
	Recomputes() bool                               // whether [Checks.RecomputeEvery] samples this search
}

// triggerCollecting is what collecting the abilities a batch of events triggers asks.
type triggerCollecting interface {
	sourceScanning
	triggerViewing
	Abilities(id ObjectID) []cardtext.Held // as the layers have them (613.1f)
	Controller(id ObjectID) PlayerID
}

// enteringX is what reading the value of X of the spell that became a permanent asks (107.3m).
type enteringX interface {
	XOf(id ObjectID) int
}

// triggerPutting is what putting one triggered ability on the stack asks (603.3c-d).
type triggerPutting interface {
	enteringX
	PutAbility(source ObjectID, ability objects.OnStack, controller PlayerID) ObjectID
	SetTriggered(id ObjectID, t *model.Triggering, x int) // what the ability on the stack was triggered by, and its X
	Options(id ObjectID, a model.Announcement) Options    // the modes and targets that can be chosen for it, as it sees the game
	ChooseAnnounced(id ObjectID, o Options, p PlayerID) (modes []int, targets [][]Target, ok bool)
	SetChoices(id ObjectID, modes []int, targets [][]Target)
	RemoveObject(id ObjectID)
}

// triggerOrdering is what having the players put their abilities on the stack in order asks (603.3b).
type triggerOrdering interface {
	InGame(p PlayerID) bool
	Choose(c Choice) []Option
}

// triggerStacking is what putting the waiting abilities on the stack asks.
type triggerStacking interface {
	triggerOrdering
	triggerPutting
}

// triggeredAbilities are the triggered abilities that wait, and the delayed ones that haven't triggered yet.
type triggeredAbilities struct {
	// pending lists the triggered abilities that have triggered and wait to be put on the stack (603.3), in the order they triggered.
	pending []pendingTrigger
	// delayed are the delayed triggered abilities that were created and haven't triggered yet (603.7), in the order they were created.
	delayed []delayedTriggeredAbility
	// triggerKinds are the kinds of events a triggered ability of one of the game's cards that functions in the zone (113.6) can trigger on, by zone;
	// not those an effect grants a permanent, which the [layers.Summary] of each generation counts.
	triggerKinds [model.ZoneCommand + 1]model.EventKinds
	// triggerings counts the abilities that have triggered, each of which it gives its ID.
	triggerings int
}

// copyInto returns a copy of the triggered abilities for a clone, using what the other holds when it is large enough.
func (ta *triggeredAbilities) copyInto(into triggeredAbilities) triggeredAbilities {
	c := *ta
	c.pending = refill(into.pending, ta.pending)
	c.delayed = refill(into.delayed, ta.delayed)
	return c
}

// fingerprintTriggerings writes how many abilities have triggered.
// The mechanic is written in three places of the fingerprint: this, the kinds of events that can trigger, and the abilities.
func (ta *triggeredAbilities) fingerprintTriggerings(w triggersWriter) { w.Num(ta.triggerings) }

// fingerprintKinds writes the kinds of events a card's ability can trigger on, by zone.
func (ta *triggeredAbilities) fingerprintKinds(w triggersWriter) {
	for _, kinds := range ta.triggerKinds {
		w.Bits(uint64(kinds))
	}
}

// fingerprint writes the abilities that wait and the delayed ones.
func (ta *triggeredAbilities) fingerprint(w triggersWriter) {
	for i := range ta.pending {
		w.LineOf("pending", i)
		w.Pending(&ta.pending[i])
	}
	for i := range ta.delayed {
		w.LineOf("delayed", i)
		w.Delayed(&ta.delayed[i])
	}
}

// waiting returns the triggered abilities that wait to be put on the stack (603.3), in the order they triggered.
func (ta *triggeredAbilities) waiting() []TriggeredAbility {
	triggered := make([]TriggeredAbility, len(ta.pending))
	for i, t := range ta.pending {
		triggered[i] = t.TriggeredAbility
	}
	return triggered
}

// waitingCount returns how many triggered abilities wait to be put on the stack.
func (ta *triggeredAbilities) waitingCount() int { return len(ta.pending) }

// forgetSince forgets those that triggered since n of them waited, as the game returns to the moment before a cast that turns out illegal (601.2e, 734).
func (ta *triggeredAbilities) forgetSince(n int) { ta.pending = ta.pending[:n] }

// noteTriggers notes where the triggered abilities of the face may trigger, for the card that may have it up, or be a copy of it (707.5).
// Those an effect grants a permanent are counted by the [layers.Summary] of each generation instead.
func (ta *triggeredAbilities) noteTriggers(c *objects.Card, f *cardtext.Face) {
	for _, h := range f.Abilities {
		a, ok := h.Def.(*cardtext.TriggeredDef)
		if !ok {
			continue
		}
		zones, kinds := a.Zones, a.Ability.Kinds()
		c.NoteTriggers(zones, kinds)
		for z := range model.Zone(len(ta.triggerKinds)) {
			if zones.Has(z) {
				ta.triggerKinds[z] |= kinds
			}
		}
	}
}

// putTriggersOnStack puts the triggered abilities waiting to be put on the stack on it:
// each player of order, the players in APNAP order, puts the ones they control (603.3b), in the order they choose, knowing what the players before them chose (101.4b).
// Those that trigger as it does go on waiting. It reports whether it put any.
func (ta *triggeredAbilities) putTriggersOnStack(g triggerStacking, order []PlayerID) (put bool) {
	if len(ta.pending) == 0 {
		return false
	}
	triggered := ta.triggerings // those with a later ID trigger meanwhile
	for _, p := range order {
		c := Choice{Player: p, Purpose: model.Purpose{Action: model.ActionOrderTriggers}, Ordered: true}
		for _, t := range ta.pending {
			if t.controller == p && t.ID <= triggered {
				c.Options = append(c.Options, Option{Kind: OptionKindTriggered, Object: t.Source, Number: t.ID, Text: t.Condition})
			}
		}
		c.Least, c.Most = len(c.Options), len(c.Options)
		for _, o := range g.Choose(c) {
			i := slices.IndexFunc(ta.pending, func(t pendingTrigger) bool { return t.ID == o.Number })
			t := ta.pending[i]
			ta.pending = slices.Delete(ta.pending, i, i+1)
			ta.putTrigger(g, t, p)
			put = true
		}
	}
	// 800.4a: an ability its controller would control after leaving the game ceases to exist.
	ta.pending = slices.DeleteFunc(ta.pending, func(t pendingTrigger) bool { return !g.InGame(t.controller) })
	return put
}

// putTrigger puts the triggered ability on the stack under the controller's control (603.3), who chooses its modes, if it is modal (603.3c), then their targets (603.3d);
// an ability for which no mode is chosen, or for which there is no legal choice, is removed from the stack instead.
func (ta *triggeredAbilities) putTrigger(g triggerPutting, t pendingTrigger, controller PlayerID) {
	id := g.PutAbility(t.Source, t.ability, controller)
	g.SetTriggered(id, t.triggering, ta.xAsEntered(g, t))
	modes, targets, ok := g.ChooseAnnounced(id, g.Options(id, t.ability.Announcement(t.triggering)), controller)
	if !ok {
		g.RemoveObject(id) // 603.3c-d
		return
	}
	g.SetChoices(id, modes, targets)
}

// xAsEntered returns X for a triggered ability that triggered as its source entered: the value announced for the spell that became it (107.3m); 0 for any other.
func (ta *triggeredAbilities) xAsEntered(g enteringX, t pendingTrigger) int {
	if t.triggering == nil {
		return 0
	}
	for _, e := range t.triggering.Causes() {
		if e, ok := e.(model.EnteredZone); ok && e.Object == t.Source && e.To == zoneBattlefield && e.From == zoneStack {
			return g.XOf(e.Was)
		}
	}
	return 0
}

// triggerReflexive has the reflexive triggered ability of the source, controlled by you, wait to be put on the stack, if it triggered (603.12).
func (ta *triggeredAbilities) triggerReflexive(g triggerChecking, source ObjectID, you PlayerID, reflexive model.ReflexiveTriggering) {
	t, ok := reflexive.Triggering()
	if !ok {
		return
	}
	ta.checkTriggering(g, source, t)
	ta.triggerings++
	ta.pending = append(ta.pending, pendingTrigger{
		Source: source, Ability: noAbilityIndex, ID: ta.triggerings, Condition: reflexive.String(), triggering: t,
		controller: you, ability: cardtext.NoAbility{},
	})
}

// createDelayed creates the delayed triggered ability (603.7a): events that happened before it was created don't trigger it, as it is checked only against the batches that close later.
func (ta *triggeredAbilities) createDelayed(g triggerChecking, source ObjectID, controller PlayerID, a model.TriggeredAbility) {
	if !ta.checkDelayed(g, source, a) {
		return
	}
	ta.delayed = append(ta.delayed, delayedTriggeredAbility{source: source, controller: controller, ability: a})
}

// checkDelayed reports whether the delayed triggered ability the source creates as it resolves is one, which no catalog could check, and the game creates it only if it is (603.7),
// checked or not; if the game checks cards ([Checks.Cards]), it tells why one isn't.
func (ta *triggeredAbilities) checkDelayed(g triggerChecking, source ObjectID, a model.TriggeredAbility) bool {
	err := a.Check()
	if err != nil && g.ChecksCards() {
		g.Report(fmt.Errorf("creating a delayed triggered ability of %s: %w", g.Name(source), err))
	}
	return err == nil
}

// checkTriggering tells, if the game checks cards ([Checks.Cards]), why the effect of the triggered ability of the source isn't one that fits it, which no catalog could check.
func (ta *triggeredAbilities) checkTriggering(g triggerChecking, source ObjectID, t *model.Triggering) {
	if !g.ChecksCards() {
		return
	}
	if err := t.Check(); err != nil {
		g.Report(fmt.Errorf("checking a triggered ability of %s: %w", g.Name(source), err))
	}
}

// collectTriggered has the triggered abilities the events trigger wait to be put on the stack (603.3).
func (ta *triggeredAbilities) collectTriggered(g triggerCollecting, events []model.Event) {
	ta.pending = append(ta.pending, ta.triggered(g, events)...)
}

// triggered returns the triggered abilities the batch of events that just happened triggers, in the order the events happened, then by source.
// The sources checked are the objects that exist immediately after the batch (603.10),
// and also immediately before it for an ability that looks back in time (603.10a), using their last known information.
// It runs as the batch closes, so each source's controller and abilities, and the state its trigger condition reads, are those of that moment.
func (ta *triggeredAbilities) triggered(g triggerCollecting, events []model.Event) []pendingTrigger {
	if len(events) == 0 {
		return nil
	}
	var found []foundTrigger
	b := batch{events: events, kinds: model.KindsOf(events...)}
	for _, s := range ta.possibleSources(g, &b) {
		for i, h := range g.Abilities(s.id) {
			a, ok := h.Def.(*cardtext.TriggeredDef)
			if !ok || !a.Zones.Has(s.zone) || a.Ability.Kinds()&b.kinds == 0 { // 113.6
				continue
			}
			t := pendingTrigger{Source: s.id, Ability: i, controller: g.Controller(s.id), ability: a}
			found = append(found, ta.triggers(g, &b, s, t, a.Ability)...)
		}
	}
	found = append(found, ta.triggerDelayed(g, &b)...)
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
		ta.triggerings++
		triggered[i].ID = ta.triggerings
	}
	return triggered
}

// triggers returns the ability of a card, a, once for each time it triggers on the events of the batch its source sees (603.2c)
// with the condition of its intervening "if" clause holding (603.4).
func (ta *triggeredAbilities) triggers(g triggerViewing, b *batch, s possibleSource, t pendingTrigger, a *model.TriggeredAbility) []foundTrigger {
	if s.entered && s.left {
		return nil // it was in its zone neither immediately before nor immediately after the batch
	}
	return ta.triggersOn(g, t, *a, b.seenBy(s))
}

// triggersOn returns the triggerings of the ability on the events its source sees, in the order of their first events, with the condition of the intervening "if" clause holding (603.4).
// t is the pending trigger each one is, but for what it determined.
func (ta *triggeredAbilities) triggersOn(g triggerViewing, t pendingTrigger, a model.TriggeredAbility, seen model.Batch) []foundTrigger {
	v := g.View(t.Source, t.controller)
	triggerings := a.Triggers(v, seen)
	var found []foundTrigger
	for i := range triggerings {
		if triggerings[i].If(v) {
			t.triggering = &triggerings[i]
			ta.checkTriggering(g, t.Source, t.triggering)
			t.Condition = a.String()
			found = append(found, foundTrigger{t, t.triggering.First()})
		}
	}
	return found
}

// triggerDelayed returns the delayed triggered abilities the batch triggers, each at its first triggering only (603.7b), and forgets them.
func (ta *triggeredAbilities) triggerDelayed(g triggerViewing, b *batch) []foundTrigger {
	var found []foundTrigger
	remaining := ta.delayed[:0]
	for _, d := range ta.delayed {
		if d.ability.Kinds()&b.kinds == 0 {
			remaining = append(remaining, d)
			continue
		}
		triggered := ta.triggersOn(g, d.pending(), d.ability, model.Batch{Events: b.events})
		if len(triggered) == 0 {
			remaining = append(remaining, d)
			continue
		}
		found = append(found, triggered[0]) // 603.7b
	}
	clear(ta.delayed[len(remaining):])
	ta.delayed = remaining
	return found
}

// possibleSources returns the objects with an ability that can trigger on the kinds of events of the batch and that functions in the zone they are in, or left in the batch (113.6),
// in the order they became objects. It looks only through the zones where one of the game's cards has such an ability,
// and not through hands and libraries: [NewCatalog] rejects an ability functioning there, as the engine has nothing yet that shows all players such a card (603.2f).
// On the battlefield, it also looks through the permanents if an effect may grant one such an ability now, as the [layers.Summary] of the generation counts them (613.1f).
//
// TODO(#155): a permanent that stays on the battlefield doesn't look back at an ability that a permanent that left in the batch granted it, such as a "dies" ability (603.10a), for two reasons:
// the summary is the one after the batch, so the pre-filter doesn't look for it, and [triggeredAbilities.triggered] reads the abilities such a source has after the batch, which no longer include it.
// Both need the table from before the batch. No card grants one.
func (ta *triggeredAbilities) possibleSources(g sourceScanning, b *batch) []possibleSource {
	var sources []possibleSource
	entered := g.IDs() // the first object that entered a zone in the batch: the later ones did too
	for _, e := range b.events {
		switch e := e.(type) { //nolint:gochecksumtype // only the zone changes tell which objects may trigger
		case model.EnteredZone:
			entered = min(entered, e.Object)
		case model.LeftZone:
			var granted model.EventKinds
			if e.From == zoneBattlefield {
				granted = ta.lastKnownTriggerKinds(g, e.Object)
			}
			if ta.mayTrigger(g, e.Object, b.kinds, granted) {
				sources = append(sources, possibleSource{id: e.Object, zone: e.From, left: true})
			}
		default: // the other events move no object
		}
	}
	granted := g.GrantedTriggers()
	for _, z := range [...]zone{zoneBattlefield, zoneGraveyard, zoneStack, zoneExile, zoneCommand} {
		kinds := ta.triggerKinds[z]
		if z == zoneBattlefield {
			kinds |= granted
		}
		if kinds&b.kinds == 0 {
			continue
		}
		owners := PlayerID(1) // any owner stands for all in a zone all players share
		if objects.ListedByOwner(z) {
			owners = g.Count()
		}
		for p := range owners {
			for _, id := range g.Listed(z, p) {
				if ta.mayTrigger(g, id, b.kinds, granted) {
					sources = append(sources, possibleSource{id: id, zone: z})
				}
			}
		}
	}
	for i := range sources {
		sources[i].entered = sources[i].id >= entered
	}
	slices.SortFunc(sources, func(a, b possibleSource) int { return cmp.Compare(a.id, b.id) })
	if g.Recomputes() {
		ta.recomputeSources(g, b, sources)
	}
	return sources
}

// mayTrigger reports whether the object may have a triggered ability that functions in the zone it is in, or last was in, and can trigger on the kinds of events:
// one printed on its card, or, for a permanent, one an effect may grant it (613.1f), of the granted kinds. A permanent that left the battlefield was last there,
// so a granted "dies" ability counts.
func (ta *triggeredAbilities) mayTrigger(g sourceTraits, id ObjectID, kinds, granted model.EventKinds) bool {
	zone := g.Zone(id)
	zones, printed := g.CardTriggers(id)
	return printed&kinds != 0 && zones.Has(zone) || zone == zoneBattlefield && granted&kinds != 0
}

// lastKnownTriggerKinds returns the kinds of events the triggered abilities the permanent had as it left the battlefield can trigger on, granted ones included (603.10a, 608.2h):
// what it had immediately before the event, but for what another move of the same event had already taken from it ([zoneChanges.takeOut]).
//
// TODO(#155): that is a known gap, not intended behavior: when two permanents leave together and one grants the other a "dies" ability, the grantee can lose it to the earlier move before its own
// last known information is taken (603.10a).
func (ta *triggeredAbilities) lastKnownTriggerKinds(g sourceTraits, id ObjectID) model.EventKinds {
	var kinds model.EventKinds
	if c := g.LastKnown(id); c != nil {
		for _, h := range c.Abilities {
			if a, ok := h.Def.(*cardtext.TriggeredDef); ok {
				kinds |= a.Ability.Kinds()
			}
		}
	}
	return kinds
}

// recomputeSources compares the possible sources of a batch's triggered abilities, which [triggeredAbilities.possibleSources] looks for among the permanents only where the catalog
// or the summary counts an ability on the batch's kinds of events, with every permanent that has one functioning on the battlefield, as the layers give them (603.2, 613.1f):
// a static ability that grants a triggered ability the catalog doesn't count ([cardtext.Face].GrantsTriggers) leaves a permanent out.
func (ta *triggeredAbilities) recomputeSources(g sourceRecomputing, b *batch, sources []possibleSource) {
	for _, r := range g.Table() {
		if slices.ContainsFunc(sources, func(s possibleSource) bool { return s.id == r.ID }) {
			continue
		}
		for _, h := range r.Characteristics.Abilities {
			if a, ok := h.Def.(*cardtext.TriggeredDef); ok && a.Zones.Has(zoneBattlefield) && a.Ability.Kinds()&b.kinds != 0 {
				g.Report(fmt.Errorf("%w: possible sources: object %d (%s) has a triggered ability on the batch's events and isn't one", errRecomputed, r.ID, r.Characteristics.Name))
				return
			}
		}
	}
}
