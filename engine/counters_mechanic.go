package engine

import (
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Counters are put on objects and players, removed from them and proliferated (122, 701.34). The mechanic keeps nothing: the counters are their object's or their player's.
// It asks the game for each thing that is another's, through the interfaces below.

// countersObjects is what counters ask of the objects, which keep the counters on them (122.1).
type countersObjects interface {
	CountersOn(id ObjectID) model.Counters
	SetCounters(id ObjectID, kind CounterKind, n int)                          // none of the kind for n at 0 or less
	StampKeywordCounters(id ObjectID, kind CounterKind, at cardtext.Timestamp) // the timestamp of the kind's counters (613.7c)
	UnstampKeywordCounters(id ObjectID, kind CounterKind)
}

// countersReading is what reading the counters on objects asks (122.1).
type countersReading interface {
	CountersOn(id ObjectID) model.Counters
}

// countersKnown is what reading the counters on an ID, which may be no object's, asks (122.1).
type countersKnown interface {
	Known(id ObjectID) bool
	CountersOn(id ObjectID) model.Counters
}

// countersHeld is what reading the counters of an ID, which may be no player's, asks (122.1).
type countersHeld interface {
	IsPlayer(p PlayerID) bool
	Counters(p PlayerID) model.Counters
}

// countersBattlefield is where the permanents a player may proliferate are (701.34a).
type countersBattlefield interface {
	Battlefield() []ObjectID // in the order they entered it
}

// countersPlayers is how a player gets the counters they keep (122.1).
type countersPlayers interface {
	AddCounters(p PlayerID, kind CounterKind, n int)
}

// countersSeats is what tells the players who may be proliferated, and their counters (701.34a).
type countersSeats interface {
	Count() PlayerID
	InGame(p PlayerID) bool
	Counters(p PlayerID) model.Counters
}

// countersClock is what counters ask for a timestamp (613.7).
type countersClock interface {
	Tick() cardtext.Timestamp
}

// countersBatch is how what happens at once is bracketed (603.2).
type countersBatch interface { //nolint:iface // each mechanic declares what it asks, for the package it moves to
	BeginSimultaneous()
	EndSimultaneous()
}

// countersChanges is how a change of counters, which the layers read (613.1f, 613.4c), is told to them as it happens.
type countersChanges interface {
	countersBatch
	LayersChanged()
}

// countersRecording is how counters record what happens (603.2).
type countersRecording interface {
	Record(e model.Event)
}

// countersReplacements is what may replace the counters that would be put (614.1a).
type countersReplacements interface {
	Replacements(p model.ProposedCounters) []replacement.Of[model.ProposedCounters]
}

// countersReplacing is how the counters that would be put on one permanent or player are replaced (616.1).
type countersReplacing interface {
	Replace(r replacement.Process[model.ProposedCounters]) model.ProposedCounters
}

// countersReplacingAll is how the counters that would be put on several at once are replaced, the choices for all of them in APNAP order (616.1, 101.4).
type countersReplacingAll interface {
	ReplaceAll(rs []replacement.Process[model.ProposedCounters])
}

// proliferateReplacing is how a proliferating that would happen is replaced (614.1a).
type proliferateReplacing interface {
	ProliferateReplacements(p model.ProposedProliferate) []replacement.Of[model.ProposedProliferate]
	ReplaceProliferate(r replacement.Process[model.ProposedProliferate]) model.ProposedProliferate
}

// countersRuling is what counters ask of the rules in force (613.11).
type countersRuling interface {
	CantGetCountersRules() []rules.Rule[model.CantGetCounters]
	CantHaveCountersPutRules() []rules.Rule[model.CantHaveCountersPut]
	// Object returns the object as a card sees it, which the rules in force match.
	Object(id ObjectID) model.Object
}

// countersChoosing is how a player chooses what to proliferate (701.34a).
type countersChoosing interface { //nolint:iface // each mechanic declares what it asks, for the package it moves to
	Choose(c Choice) []Option
}

// countersChanging is what changing the counters on an object asks.
type countersChanging interface {
	countersObjects
	countersChanges
}

// countersAdding is what putting counters on an object or giving them to a player asks, once nothing is left to replace.
type countersAdding interface {
	countersChanging
	countersPlayers
	countersClock
}

// countersFiltering is what finding what of the counters can be put, and what may replace them, asks before they are put.
type countersFiltering interface {
	countersAdding
	countersRuling
	countersReplacements
}

// countersPutting is what putting counters on one permanent or player asks, from what would be put.
type countersPutting interface {
	countersFiltering
	countersReplacing
}

// countersPuttingAtOnce is what putting counters on several objects and players at once asks.
type countersPuttingAtOnce interface {
	countersFiltering
	countersReplacingAll
}

// countersEntering is what putting on a permanent the counters it enters with asks (614.1c, 122.6).
type countersEntering interface {
	countersPutting
	FaceUp(id ObjectID) *cardtext.Face
	HasKeyword(id ObjectID, k Keyword) bool
	LifeSymbols(id ObjectID) int // the Phyrexian mana symbols of its cost paid with life (107.4f)
	Controller(id ObjectID) PlayerID
}

// countersProliferating is what a proliferating asks.
type countersProliferating interface {
	countersPuttingAtOnce
	countersBattlefield
	countersSeats
	countersRecording
	countersChoosing
}

// counters is the putting, removing and proliferating of counters.
type counters struct{}

// onObject returns the number of counters of the kind on the object, as it last had them if it has ceased to exist; 0 for an ID no object has had.
func (counters) onObject(g countersKnown, id ObjectID, kind CounterKind) int {
	if !g.Known(id) {
		return 0
	}
	return g.CountersOn(id).Of(kind)
}

// poison returns the number of poison counters the player has (122.1f), whether or not they have left the game; 0 for an ID no player has.
func (counters) poison(g countersHeld, p PlayerID) int {
	if !g.IsPlayer(p) {
		return 0
	}
	return g.Counters(p).Of(CounterKindPoison)
}

// enterWithCounters has the permanent that entered put on itself the counters it enters with (614.1c, 122.6), at once, through the replacement effects that apply
// to counters put on it (122.6a): its controller puts them. They are those the replacement effects of its entering gave it, and, for a planeswalker, as many loyalty counters
// as its printed loyalty (306.5b); with compleated, two fewer for each Phyrexian mana symbol of its cost its caster paid life for (702.150a).
func (cs counters) enterWithCounters(g countersEntering, id ObjectID, c model.Counters) {
	if f := g.FaceUp(id); f.Types.Has(CardTypePlaneswalker) {
		n := f.Loyalty
		if g.HasKeyword(id, KeywordCompleated) {
			n -= compleatedLoyalty * g.LifeSymbols(id)
		}
		c = c.With(CounterKindLoyalty, c.Of(CounterKindLoyalty)+n)
	}
	if !c.IsZero() {
		cs.putCountersOn(g, g.Controller(id), id, c)
	}
}

// compleatedLoyalty is the loyalty a Phyrexian mana symbol paid with life takes from what a planeswalker with compleated enters with (702.150a).
const compleatedLoyalty = 2

// putCountersOn has the putter put the counters on the permanent (122.6), through the replacement effects that apply to it (614.1a).
// It is the one path of counters put on a permanent: [counters.addCounters] is the step it ends in.
func (cs counters) putCountersOn(g countersPutting, putter PlayerID, id ObjectID, c model.Counters) {
	cs.putCounters(g, model.ProposedCounters{Putter: putter, Object: id, Counters: c})
}

// giveCounters has the putter give the player the counters (122.6), through the replacement effects that apply to it (614.1a).
// It is the one path of counters a player gets: the players' AddCounters is the step it ends in.
func (cs counters) giveCounters(g countersPutting, putter, p PlayerID, c model.Counters) {
	cs.putCounters(g, model.ProposedCounters{Putter: putter, Player: p, Counters: c})
}

// putCounters puts the counters that would be put, as the replacement effects that apply to them make them (614.1a, 616.1): those in force before the event (614.4, [replacement.For]).
// The one who orders them is the affected player, or the controller of the affected permanent (616.1). No counter put is no event: nothing happens if none is left.
// The counters of a kind a rule in force says the player can't get, or the permanent can't have put on it, aren't put (122.1, 122.6): no replacement effect sees them (614.17c).
// It is the lone-event form of [counters.putCountersAll], with its steps: the counters that can be put, replaced, then put; it saves the allocations of a batch of one.
func (cs counters) putCounters(g countersPutting, p model.ProposedCounters) {
	if p.Counters = cs.puttable(g, p); !p.Counters.IsZero() {
		cs.addProposedCounters(g, g.Replace(replacement.NewProcess(p, g.Replacements(p))))
	}
}

// putCountersAll puts the counters on each permanent or player at once, as [counters.putCounters] puts them on one: the replacement effects of all of them are applied
// before any is put, the choices players make for them in APNAP order (616.1, 101.4), as a proliferating puts counters on permanents of several players.
func (cs counters) putCountersAll(g countersPuttingAtOnce, ps []model.ProposedCounters) {
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	events := make([]replacement.Process[model.ProposedCounters], 0, len(ps))
	for _, p := range ps {
		if p.Counters = cs.puttable(g, p); !p.Counters.IsZero() {
			events = append(events, replacement.NewProcess(p, g.Replacements(p)))
		}
	}
	g.ReplaceAll(events)
	for i := range events {
		cs.addProposedCounters(g, events[i].Event)
	}
}

// addProposedCounters puts the counters as the replacement effects have modified them (614.6).
func (cs counters) addProposedCounters(g countersAdding, p model.ProposedCounters) {
	for kind, n := range p.Counters.All() {
		if p.Object != 0 {
			cs.addCounters(g, p.Object, kind, n)
		} else {
			g.AddCounters(p.Player, kind, n)
		}
	}
}

// puttable returns the counters that would be put but those of the kinds a rule in force keeps from being put: [model.CantGetCounters] about the player who would get them,
// or [model.CantHaveCountersPut] whose scope covers the permanent they would be put on (Melira, Sylvok Outcast). It reads the rules in force only for counters to put.
func (counters) puttable(g countersRuling, p model.ProposedCounters) model.Counters {
	c := p.Counters
	if c.IsZero() {
		return c
	}
	if p.Object != 0 {
		cant := g.CantHaveCountersPutRules()
		if len(cant) == 0 {
			return c
		}
		obj := g.Object(p.Object)
		for i := range cant {
			if r := &cant[i]; r.Covers(obj) {
				c = c.With(r.Mod.Kind, 0)
			}
		}
		return c
	}
	cant := g.CantGetCountersRules()
	for i := range cant {
		if r := &cant[i]; r.Mod.About(r.View, p.Player) {
			c = c.With(r.Mod.Kind, 0)
		}
	}
	return c
}

// addCounters puts n counters of the kind on the object, the last step of putting them (122.6), after the replacement effects:
// only [counters.addProposedCounters], [NewGameAt]'s build and the setup of a test call it.
// It puts none for n at 0 or less (107.1b), which gives no counter a timestamp.
func (counters) addCounters(g interface {
	countersChanging
	countersClock
}, id ObjectID, kind CounterKind, n int) {
	if n <= 0 {
		return
	}
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	defer g.LayersChanged() // 613.4c, 613.1f: before the batch closes
	g.SetCounters(id, kind, g.CountersOn(id).Of(kind)+n)
	at := g.Tick()
	if _, ok := kind.Keyword(); ok {
		g.StampKeywordCounters(id, kind, at) // 613.7c: every counter of the kind has the timestamp of the new one
	}
}

// removeCounters removes n counters of the kind from the object (122.1, 704.5q); every removal goes through it.
// A kind of keyword counter none is left of takes its timestamp with it, and its keyword (122.1b).
func (counters) removeCounters(g countersChanging, id ObjectID, kind CounterKind, n int) {
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	defer g.LayersChanged() // 613.4c, 613.1f: before the batch closes
	g.SetCounters(id, kind, g.CountersOn(id).Of(kind)-n)
	if g.CountersOn(id).Of(kind) == 0 {
		g.UnstampKeywordCounters(id, kind)
	}
}

// options returns one option of [OptionKindCounter] for each counter on the objects, for a player to choose those to remove, as a cost (118.3) or as a spell or ability resolves.
func (counters) options(g countersReading, ids ...ObjectID) []Option {
	var options []Option
	for _, id := range ids {
		for kind, n := range g.CountersOn(id).All() {
			for range n {
				options = append(options, Option{Kind: OptionKindCounter, Object: id, Counter: kind})
			}
		}
	}
	return options
}

// removeChosen removes the counters of the options ([counters.options]), one each, all at once (122.1, 603.10a).
func (cs counters) removeChosen(g countersChanging, chosen []Option) {
	g.BeginSimultaneous()
	for _, o := range chosen {
		cs.removeCounters(g, o.Object, o.Counter, 1)
	}
	g.EndSimultaneous()
}

// proliferate has player p proliferate (701.34), as the spell or ability resolving directs, as many times as the replacement effects that apply to it make it: once, or twice with Tekuthal (614.1a).
// Each time is a proliferating of its own, with its own choices (701.34a), which "whenever you proliferate" triggers on.
func (cs counters) proliferate(g interface {
	countersProliferating
	proliferateReplacing
}, p PlayerID, resolving ObjectID) {
	proliferating := model.ProposedProliferate{Player: p, Times: 1}
	e := g.ReplaceProliferate(replacement.NewProcess(proliferating, g.ProliferateReplacements(proliferating)))
	for range e.Times {
		cs.proliferateOnce(g, p, resolving)
	}
}

// proliferateOnce has player p choose any number of permanents and players that have a counter, then gives each one more counter of each kind it has (701.34a),
// which the player puts (122.6a): through the replacement effects of counters put on each.
func (cs counters) proliferateOnce(g countersProliferating, p PlayerID, resolving ObjectID) {
	c := Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: model.ActionProliferate}}
	for _, id := range g.Battlefield() {
		if !g.CountersOn(id).IsZero() {
			c.Options = append(c.Options, Option{Kind: OptionKindObject, Object: id})
		}
	}
	for q := range g.Count() {
		if g.InGame(q) && !g.Counters(q).IsZero() {
			c.Options = append(c.Options, Option{Kind: OptionKindPlayer, Player: q})
		}
	}
	c.Most = len(c.Options)
	chosen := g.Choose(c)
	proposed := make([]model.ProposedCounters, len(chosen))
	for i, o := range chosen {
		if o.Kind == OptionKindPlayer {
			proposed[i] = model.ProposedCounters{Putter: p, Player: o.Player, Counters: g.Counters(o.Player).OneOfEach()}
		} else {
			proposed[i] = model.ProposedCounters{Putter: p, Object: o.Object, Counters: g.CountersOn(o.Object).OneOfEach()}
		}
	}
	g.BeginSimultaneous()
	cs.putCountersAll(g, proposed)
	g.Record(model.Proliferated{Player: p})
	g.EndSimultaneous()
}
