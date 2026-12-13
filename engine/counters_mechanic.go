package engine

import (
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Counters are put on objects and players, removed from them and proliferated (122, 701.34). The mechanic keeps nothing: the counters are their object's or their player's.
// It asks the game for each thing that is another's, through the interfaces below.

// countersObjects is what counters ask of the objects, which keep the counters on them (122.1).
type countersObjects interface {
	Battlefield() []ObjectID // in the order they entered it
	CountersOn(id ObjectID) model.Counters
	SetCounters(id ObjectID, kind CounterKind, n int)                          // none of the kind for n at 0 or less
	StampKeywordCounters(id ObjectID, kind CounterKind, at cardtext.Timestamp) // the timestamp of the kind's counters (613.7c)
	UnstampKeywordCounters(id ObjectID, kind CounterKind)
}

// countersPlayers is what counters ask of the players, who keep their own (122.1).
type countersPlayers interface {
	Count() PlayerID
	InGame(p PlayerID) bool
	Counters(p PlayerID) model.Counters
	AddCounters(p PlayerID, kind CounterKind, n int)
}

// countersClock is what counters ask for a timestamp (613.7).
type countersClock interface {
	Tick() cardtext.Timestamp
}

// countersChanges brackets a change of counters, which the layers read (613.1f, 613.4c): the function it returns ends it.
type countersChanges interface {
	ChangingLayers() func()
}

// countersEvents is how counters record what happens, and what happens at once (603.2).
type countersEvents interface { //nolint:iface // each mechanic declares what it asks, for the package it moves to
	BeginSimultaneous()
	EndSimultaneous()
	Record(e model.Event)
}

// countersReplacing is how the counters that would be put are replaced (614.1a, 616.1).
type countersReplacing interface {
	Replacements(p model.ProposedCounters) []replacementOf[model.ProposedCounters]
	Replace(r replacementProcess[model.ProposedCounters]) model.ProposedCounters
	ReplaceAll(rs []replacementProcess[model.ProposedCounters]) // the choices for all of them in APNAP order (101.4)
}

// proliferateReplacing is how a proliferating that would happen is replaced (614.1a).
type proliferateReplacing interface {
	ProliferateReplacements(p model.ProposedProliferate) []replacementOf[model.ProposedProliferate]
	ReplaceProliferate(r replacementProcess[model.ProposedProliferate]) model.ProposedProliferate
}

// countersRuling is what counters ask of the rules in force (613.11).
type countersRuling interface {
	RulesEffectsInto(dst []rulesEffect) []rulesEffect
	CantGetCountersRules(effects []rulesEffect) []rule[model.CantGetCounters]
	CantHaveCountersPutRules(effects []rulesEffect) []rule[model.CantHaveCountersPut]
	// Object returns the object as a card sees it, which the rules in force match.
	Object(id ObjectID) model.Object
}

// countersChoosing is how a player chooses what to proliferate (701.34a).
type countersChoosing interface {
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

// countersPutting is what putting counters asks, from what would be put.
type countersPutting interface {
	countersAdding
	countersReplacing
	countersRuling
}

// countersPuttingAtOnce is what putting counters on several objects and players at once asks.
type countersPuttingAtOnce interface {
	countersPutting
	countersEvents
}

// countersProliferating is what a proliferating asks.
type countersProliferating interface {
	countersPuttingAtOnce
	countersChoosing
}

// counters is the putting, removing and proliferating of counters.
type counters struct{}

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

// putCounters puts the counters that would be put, as the replacement effects that apply to them make them (614.1a, 616.1): those in force before the event (614.4).
// The one who orders them is the affected player, or the controller of the affected permanent (616.1). No counter put is no event: nothing happens if none is left.
// The counters of a kind a rule in force says the player can't get, or the permanent can't have put on it, aren't put (122.1, 122.6): no replacement effect sees them (614.17c).
// It is the lone-event form of [counters.putCountersAll], with its steps: the counters that can be put, replaced, then put; it saves the allocations of a batch of one.
func (cs counters) putCounters(g countersPutting, p model.ProposedCounters) {
	if p.Counters = cs.puttable(g, p); !p.Counters.IsZero() {
		cs.addProposedCounters(g, g.Replace(newReplacementProcess(p, g.Replacements(p))))
	}
}

// putCountersAll puts the counters on each permanent or player at once, as [counters.putCounters] puts them on one: the replacement effects of all of them are applied
// before any is put, the choices players make for them in APNAP order (616.1, 101.4), as a proliferating puts counters on permanents of several players.
func (cs counters) putCountersAll(g countersPuttingAtOnce, ps []model.ProposedCounters) {
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	events := make([]replacementProcess[model.ProposedCounters], 0, len(ps))
	for _, p := range ps {
		if p.Counters = cs.puttable(g, p); !p.Counters.IsZero() {
			events = append(events, newReplacementProcess(p, g.Replacements(p)))
		}
	}
	g.ReplaceAll(events)
	for i := range events {
		cs.addProposedCounters(g, events[i].e)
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
	// The list grows in the heap: a buffer of this method, passed through the interface, would be moved there whole, on a board with no rule in force too.
	effects := g.RulesEffectsInto(nil)
	if p.Object != 0 {
		rules := g.CantHaveCountersPutRules(effects)
		if len(rules) == 0 {
			return c
		}
		obj := g.Object(p.Object)
		for i := range rules {
			if r := &rules[i]; r.view.inScope(r.scope, obj) {
				c = c.With(r.mod.Kind, 0)
			}
		}
		return c
	}
	rules := g.CantGetCountersRules(effects)
	for i := range rules {
		if r := &rules[i]; r.mod.About(&r.view, p.Player) {
			c = c.With(r.mod.Kind, 0)
		}
	}
	return c
}

// addCounters puts n counters of the kind on the object, the last step of putting them (122.6), after the replacement effects.
// It puts none for n at 0 or less (107.1b), which gives no counter a timestamp.
func (counters) addCounters(g interface {
	countersChanging
	countersClock
}, id ObjectID, kind CounterKind, n int) {
	if n <= 0 {
		return
	}
	defer g.ChangingLayers()() // 613.4c, 613.1f
	g.SetCounters(id, kind, g.CountersOn(id).Of(kind)+n)
	at := g.Tick()
	if _, ok := kind.Keyword(); ok {
		g.StampKeywordCounters(id, kind, at) // 613.7c: every counter of the kind has the timestamp of the new one
	}
}

// removeCounters removes n counters of the kind from the object (122.1, 704.5q); every removal goes through it.
// A kind of keyword counter none is left of takes its timestamp with it, and its keyword (122.1b).
func (counters) removeCounters(g countersChanging, id ObjectID, kind CounterKind, n int) {
	defer g.ChangingLayers()() // 613.4c, 613.1f
	g.SetCounters(id, kind, g.CountersOn(id).Of(kind)-n)
	if g.CountersOn(id).Of(kind) == 0 {
		g.UnstampKeywordCounters(id, kind)
	}
}

// proliferate has player p proliferate (701.34), as the spell or ability resolving directs, as many times as the replacement effects that apply to it make it: once, or twice with Tekuthal (614.1a).
// Each time is a proliferating of its own, with its own choices (701.34a), which "whenever you proliferate" triggers on.
func (cs counters) proliferate(g interface {
	countersProliferating
	proliferateReplacing
}, p PlayerID, resolving ObjectID) {
	proliferating := model.ProposedProliferate{Player: p, Times: 1}
	e := g.ReplaceProliferate(newReplacementProcess(proliferating, g.ProliferateReplacements(proliferating)))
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
