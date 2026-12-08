package engine

import "mtg-engine/model"

// counters is [model.Counters], with what only the engine does with them.
type counters model.Counters

// each returns one counter of each kind there is at least one of, which proliferating adds (701.34a).
func (c *counters) each() (one counters) {
	for kind, n := range c {
		if n > 0 {
			one[kind] = 1
		}
	}
	return one
}

// hasKeywordCounters reports whether the object has a keyword counter on it (122.1b), whose effect is one of the layers (613.1f).
func (o *object) hasKeywordCounters() bool {
	for kind, n := range o.counters {
		if _, ok := CounterKind(kind).Keyword(); ok && n > 0 {
			return true
		}
	}
	return false
}

// keywordCounterEffects returns the effects of the keyword counters on the object, the row of the table: each kind of counter gives its keyword to the object alone
// in layer 6 (122.1b, 613.1f), with the timestamp of its counters (613.7c). The effects have started, as a resolution's have.
func (o *object) keywordCounterEffects(row, rows int) (effects []layeredEffect) {
	for kind, n := range o.counters {
		if keyword, ok := CounterKind(kind).Keyword(); ok && n > 0 {
			p := newParts(addKeywords{model.NewKeywordSet(keyword)})
			effects = append(effects, becoming(&p, o.counterStamps[kind], row, rows))
		}
	}
	return effects
}

// Counters returns the number of counters of the kind on the object (122.1); an object that has ceased to exist keeps what it last had.
// It returns 0 for an ID no object has had.
func (g *Game) Counters(id ObjectID, kind CounterKind) int {
	if !g.known(id) {
		return 0
	}
	return g.objects[id].counters[kind]
}

// PoisonCounters returns the number of poison counters the player has (122.1f); 0 for an ID no player has.
func (g *Game) PoisonCounters(p PlayerID) int {
	if !g.isPlayer(p) {
		return 0
	}
	return g.players[p].counters[CounterKindPoison]
}

// putCountersOn has the putter put the counters on the permanent (122.6), through the replacement effects that apply to it (614.1a).
// It is the one path of counters put on a permanent: [Game.addCounters] is the step it ends in.
func (g *Game) putCountersOn(putter PlayerID, id ObjectID, c counters) {
	g.putCounters(model.ProposedCounters{Putter: putter, Object: id, Counters: model.Counters(c)})
}

// counterReplacement returns the replacement effect as one that watches for counters put (122.6); ok is false for another.
func counterReplacement(r model.ReplacementEffect) (e model.EventReplacement[model.ProposedCounters], ok bool) {
	switch r := r.(type) {
	case model.CounterReplacement:
		return model.EventReplacement[model.ProposedCounters](r), true
	case model.Replacement, model.ProliferateReplacement:
	}
	return e, false
}

// giveCounters has the putter give the player the counters (122.6), through the replacement effects that apply to it (614.1a).
// It is the one path of counters a player gets: [Game.addPlayerCounters] is the step it ends in.
func (g *Game) giveCounters(putter, p PlayerID, c counters) {
	g.putCounters(model.ProposedCounters{Putter: putter, Player: p, Counters: model.Counters(c)})
}

// putCounters puts the counters that would be put, as the replacement effects that apply to them make them (614.1a, 616.1): those of the static abilities of the permanents on the battlefield.
// The one who orders them is the affected player, or the controller of the affected permanent (616.1). No counter put is no event: nothing happens if none is left.
func (g *Game) putCounters(p model.ProposedCounters) {
	rs := staticEventReplacements(g, counterReplacement)
	if len(rs) > 0 {
		player := p.Player
		if p.Object != 0 {
			player = g.controller(p.Object)
		}
		p = replaceEvent(g, p, rs, player, p.Object)
	}
	for kind, n := range p.Counters {
		switch {
		case n <= 0:
		case p.Object != 0:
			g.addCounters(p.Object, CounterKind(kind), n)
		default:
			g.addPlayerCounters(p.Player, CounterKind(kind), n)
		}
	}
}

// addCounters puts n counters of the kind on the object, the last step of putting them (122.6), after the replacement effects: only [Game.putCounters] and the setup of a test call it.
func (g *Game) addCounters(id ObjectID, kind CounterKind, n int) {
	o := &g.objects[id]
	o.counters[kind] += n
	g.clock++
	o.counterStamps[kind] = g.clock // 613.7c: every counter of the kind has the timestamp of the new one
	g.layersChanged()               // 613.4c, 613.1f
}

// removeCounters removes n counters of the kind from the object (122.1, 704.5q); every removal goes through it.
func (g *Game) removeCounters(id ObjectID, kind CounterKind, n int) {
	g.objects[id].counters[kind] -= n
	g.layersChanged() // 613.4c
}

// addPlayerCounters gives the player n counters of the kind, the last step of giving them (122.6), as [Game.addCounters] is for an object's.
func (g *Game) addPlayerCounters(p PlayerID, kind CounterKind, n int) {
	g.players[p].counters[kind] += n
}

// counterOf returns n counters of the kind, none for a negative n (107.1b).
func counterOf(kind CounterKind, n int) (c counters) {
	c[kind] = max(n, 0)
	return c
}

func isCounterKind(kind CounterKind) bool { return kind > 0 && int(kind) < len(counters{}) }
