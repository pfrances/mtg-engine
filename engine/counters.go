package engine

import (
	"cmp"
	"slices"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// counterStamp is the timestamp of the counters of a kind on an object: the time the last one was put on it (613.7c).
type counterStamp struct {
	kind CounterKind
	at   cardtext.Timestamp
}

// hasKeywordCounters reports whether the object has a keyword counter on it (122.1b), whose effect is one of the layers (613.1f).
func (o *object) hasKeywordCounters() bool { return len(o.keywordStamps) > 0 }

// keywordCounterEffects returns the effects of the keyword counters on the object, the row of the table: each kind of counter gives its keyword to the object alone
// in layer 6 (122.1b, 613.1f), with the timestamp of its counters (613.7c). The effects have started, as a resolution's have.
func (o *object) keywordCounterEffects(row, rows int) (effects []layeredEffect) {
	for _, s := range o.keywordStamps {
		keyword, _ := s.kind.Keyword()
		p := cardtext.NewParts(cardtext.AddKeywords{Keywords: model.NewKeywordSet(keyword)})
		effects = append(effects, becoming(&p, s.at, row, rows))
	}
	return effects
}

// Counters returns the number of counters of the kind on the object (122.1); an object that has ceased to exist keeps what it last had.
// It returns 0 for an ID no object has had.
func (g *Game) Counters(id ObjectID, kind CounterKind) int {
	if !g.objects.known(id) {
		return 0
	}
	return g.objects.byID[id].counters.Of(kind)
}

// PoisonCounters returns the number of poison counters the player has (122.1f); 0 for an ID no player has.
func (g *Game) PoisonCounters(p PlayerID) int {
	if !g.isPlayer(p) {
		return 0
	}
	return g.players[p].counters.Of(CounterKindPoison)
}

// putCountersOn has the putter put the counters on the permanent (122.6), through the replacement effects that apply to it (614.1a).
// It is the one path of counters put on a permanent: [Game.addCounters] is the step it ends in.
func (g *Game) putCountersOn(putter PlayerID, id ObjectID, c model.Counters) {
	g.putCounters(model.ProposedCounters{Putter: putter, Object: id, Counters: c})
}

// giveCounters has the putter give the player the counters (122.6), through the replacement effects that apply to it (614.1a).
// It is the one path of counters a player gets: [Game.addPlayerCounters] is the step it ends in.
func (g *Game) giveCounters(putter, p PlayerID, c model.Counters) {
	g.putCounters(model.ProposedCounters{Putter: putter, Player: p, Counters: c})
}

// putCounters puts the counters that would be put, as the replacement effects that apply to them make them (614.1a, 616.1): those in force before the event (614.4, [replacementsOf]).
// The one who orders them is the affected player, or the controller of the affected permanent (616.1). No counter put is no event: nothing happens if none is left.
// The counters of a kind a rule in force says the player can't get, or the permanent can't have put on it, aren't put (122.1, 122.6): no replacement effect sees them (614.17c).
// It is the lone-event form of [Game.putCountersAll], with its steps: the counters that can be put, replaced through the one replacement process ([replace]), then put;
// it saves the allocations of a batch of one.
func (g *Game) putCounters(p model.ProposedCounters) {
	if p.Counters = g.puttable(p); !p.Counters.IsZero() {
		g.addProposedCounters(replace(g, newReplacementProcess(p, replacementsOf(g, p))))
	}
}

// putCountersAll puts the counters on each permanent or player at once, as [Game.putCounters] puts them on one: the replacement effects of all of them are applied
// before any is put, the choices players make for them in APNAP order (616.1, 101.4, [replaceAll]), as a proliferating puts counters on permanents of several players.
func (g *Game) putCountersAll(ps []model.ProposedCounters) {
	g.beginSimultaneous()
	defer g.endSimultaneous()
	events := make([]replacementProcess[model.ProposedCounters], 0, len(ps))
	for _, p := range ps {
		if p.Counters = g.puttable(p); !p.Counters.IsZero() {
			events = append(events, newReplacementProcess(p, replacementsOf(g, p)))
		}
	}
	replaceAll(g, events)
	for i := range events {
		g.addProposedCounters(events[i].e)
	}
}

// addProposedCounters puts the counters as the replacement effects have modified them (614.6).
func (g *Game) addProposedCounters(p model.ProposedCounters) {
	for kind, n := range p.Counters.All() {
		if p.Object != 0 {
			g.addCounters(p.Object, kind, n)
		} else {
			g.addPlayerCounters(p.Player, kind, n)
		}
	}
}

// puttable returns the counters that would be put but those of the kinds a rule in force keeps from being put: [model.CantGetCounters] about the player who would get them,
// or [model.CantHaveCountersPut] whose scope covers the permanent they would be put on (Melira, Sylvok Outcast). It reads the rules in force only for counters to put.
func (g *Game) puttable(p model.ProposedCounters) model.Counters {
	c := p.Counters
	if c.IsZero() {
		return c
	}
	var buf [32]rulesEffect
	effects := g.rulesEffectsInto(buf[:0])
	if p.Object != 0 {
		rules := rulesOf[model.CantHaveCountersPut](g, effects)
		obj := g.lazyObject(p.Object)
		for i := range rules {
			if r := &rules[i]; obj.covers(&r.view, r.scope) {
				c = c.With(r.mod.Kind, 0)
			}
		}
		return c
	}
	rules := rulesOf[model.CantGetCounters](g, effects)
	for i := range rules {
		if r := &rules[i]; r.mod.About(&r.view, p.Player) {
			c = c.With(r.mod.Kind, 0)
		}
	}
	return c
}

// addCounters puts n counters of the kind on the object, the last step of putting them (122.6), after the replacement effects: only [Game.putCounters], [NewGameAt]'s build and the setup of a test call it.
// It puts none for n at 0 or less (107.1b), which gives no counter a timestamp.
func (g *Game) addCounters(id ObjectID, kind CounterKind, n int) {
	if n <= 0 {
		return
	}
	defer g.changingLayers()() // 613.4c, 613.1f
	o := &g.objects.byID[id]
	o.counters = o.counters.With(kind, o.counters.Of(kind)+n)
	at := g.tick()
	if _, ok := kind.Keyword(); ok {
		o.keywordStamps = stamped(o.keywordStamps, counterStamp{kind, at}) // 613.7c: every counter of the kind has the timestamp of the new one
	}
}

// removeCounters removes n counters of the kind from the object (122.1, 704.5q); every removal goes through it.
// A kind of keyword counter none is left of takes its timestamp with it, and its keyword (122.1b).
func (g *Game) removeCounters(id ObjectID, kind CounterKind, n int) {
	defer g.changingLayers()() // 613.4c, 613.1f
	o := &g.objects.byID[id]
	o.counters = o.counters.With(kind, o.counters.Of(kind)-n)
	if o.counters.Of(kind) == 0 {
		o.keywordStamps = unstamped(o.keywordStamps, kind)
	}
}

// stamped returns the timestamps with the one given in place of its kind's, by increasing kind as the counters are.
// It returns a new slice, since the clones of a game share the objects' slices with it.
func stamped(stamps []counterStamp, s counterStamp) []counterStamp {
	i, ok := slices.BinarySearchFunc(stamps, s.kind, byKind)
	if ok {
		stamps = slices.Clone(stamps)
		stamps[i] = s
		return stamps
	}
	return slices.Concat(stamps[:i], []counterStamp{s}, stamps[i:])
}

// unstamped returns the timestamps without the kind's, nil if none is left; a new slice, as [stamped]'s is.
func unstamped(stamps []counterStamp, kind CounterKind) []counterStamp {
	i, ok := slices.BinarySearchFunc(stamps, kind, byKind)
	switch {
	case !ok:
		return stamps
	case len(stamps) == 1:
		return nil
	}
	return slices.Concat(stamps[:i], stamps[i+1:])
}

func byKind(s counterStamp, kind CounterKind) int { return cmp.Compare(s.kind, kind) }

// addPlayerCounters gives the player n counters of the kind, the last step of giving them (122.6), as [Game.addCounters] is for an object's.
func (g *Game) addPlayerCounters(p PlayerID, kind CounterKind, n int) {
	pl := &g.players[p]
	pl.counters = pl.counters.With(kind, pl.counters.Of(kind)+n)
}

func isCounterKind(kind CounterKind) bool { return kind > 0 && kind <= model.CounterKindSlime }
