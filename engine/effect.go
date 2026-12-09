package engine

import (
	"mtg-engine/model"
)

// amountKind is how an [Amount] is worked out.
type amountKind int

const (
	// amountFixed is a number given; it is the zero value, so that the zero Amount is the number 0.
	amountFixed amountKind = iota
	// amountX is the value of X announced for the spell (107.3a).
	amountX
)

// Amount is a number a cost uses (107.1), worked out as the cost is paid; its zero value is the number 0.
type Amount struct {
	kind amountKind
	n    int // a fixed amount's number
}

// Fixed returns the amount n, the same each time.
func Fixed(n int) Amount { return Amount{kind: amountFixed, n: n} }

// ValueOfX returns the value announced for X (107.3a).
func ValueOfX() Amount { return Amount{kind: amountX} }

// resolve has the spell or ability on the stack, unless the condition of its intervening "if" clause no longer holds (608.2a), follow the instructions of the ability, in order (608.2c), for its controller (109.5).
// A spell or ability with targets, every one of them now illegal, doesn't resolve (608.2b);
// a target that has left the zone it was in is now another object, if any (400.7), so is illegal.
func (g *Game) resolve(id ObjectID, ability onStack) {
	v := g.viewOf(id)
	o := &g.objects[id]
	if t := o.triggering; t != nil && !t.If(g.viewOf(id)) {
		return // 608.2a, 603.4
	}
	legal, resolves := g.legalTargets(id, ability, v)
	if !resolves {
		return
	}
	effect := ability.effect()
	if o.triggering != nil {
		effect = o.triggering.Effect()
	}
	if effect != nil {
		r := &resolution{view: *v, object: id}
		defer r.end()
		effect.Resolve(r, o.modes, legal)
	}
}

// legalTargets returns the targets of the spell or ability on the stack that are still legal, for each instance of the word "target", as it begins to resolve (608.2b);
// resolves is false if it has targets and none is.
func (g *Game) legalTargets(id ObjectID, ability onStack, v *view) (legal [][]Target, resolves bool) {
	o := &g.objects[id]
	instances := targetInstances(ability.announcement(o.triggering), o.modes)
	legal = make([][]Target, len(o.targets))
	chosen, left := 0, 0
	for i, targets := range o.targets {
		for _, t := range targets {
			if g.isLegalTarget(instances[i], t, v, id) {
				legal[i] = append(legal[i], t)
			}
		}
		chosen += len(targets)
		left += len(legal[i])
	}
	return legal, chosen == 0 || left > 0
}

// canBeCountered reports whether the object is a spell or ability (701.6a) that can be countered: it doesn't have "This spell can't be countered" (113.6g),
// and, for a spell, no rule in force has it in its scope, Destiny Spinner's "Creature and enchantment spells you control can't be countered" (101.2: the "can't" wins).
// Such a rule is about spells (701.6a), which an ability on the stack isn't, whatever its scope's filter matches, so it reads the rules in force only for a spell without the restriction.
func (g *Game) canBeCountered(id ObjectID) bool {
	if g.objects[id].zone != zoneStack || g.characteristics(id).restrictions.Has(model.RestrictionCantBeCountered) {
		return false
	}
	if g.isAbility(id) {
		return true
	}
	var buf [32]rulesEffect
	rules := rulesOf[model.CantBeCountered](g, g.rulesEffectsInto(buf[:0]))
	obj := g.lazyObject(id)
	for i := range rules {
		if r := &rules[i]; obj.covers(&r.view, r.scope) {
			return false
		}
	}
	return true
}

// search has player p search their library for a card matching the filter (701.23a) and returns the one they find; 0 if they find none.
// A search for a card with a stated quality may find none even if the library holds one (701.23b); a search for any card finds one if there is any (701.23d).
func (g *Game) search(p PlayerID, f ObjectFilter, resolving ObjectID) ObjectID {
	var found []ObjectID
	for _, id := range g.players[p].library {
		if g.view(0, p).matches(&f, id) {
			found = append(found, id)
		}
	}
	c := Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: model.ActionSearch}, Options: objectOptions(found), Least: min(len(found), 1), Most: min(len(found), 1)}
	if !f.IsZero() {
		c.Least = 0
	}
	o, _ := first(g.choose(c))
	return o.Object
}

// putOntoBattlefield puts the card onto the battlefield under player p's control, tapped if asked (110.5b), and returns what happened.
// It is tapped as it enters, so that triggered abilities see it tapped.
func (g *Game) putOntoBattlefield(id ObjectID, p PlayerID, tapped bool) model.LeftZone {
	return g.move(zoneMove{id: id, enters: objectState{zone: zoneBattlefield, controller: p}, tapped: tapped})
}

// shuffle randomizes the order of player p's library (701.24a).
func (g *Game) shuffle(p PlayerID) {
	library := g.players[p].library
	g.rng.Shuffle(len(library), func(i, j int) { library[i], library[j] = library[j], library[i] })
}

// proliferate has player p proliferate (701.34), as the spell or ability resolving directs, as many times as the replacement effects that apply to it make it: once, or twice with Tekuthal (614.1a).
// Each time is a proliferating of its own, with its own choices (701.34a), which "whenever you proliferate" triggers on.
func (g *Game) proliferate(p PlayerID, resolving ObjectID) {
	rs := staticEventReplacements(g, proliferateReplacement)
	e := replaceEvent(g, model.ProposedProliferate{Player: p, Times: 1}, rs, p, resolving)
	for range e.Times {
		g.proliferateOnce(p, resolving)
	}
}

// proliferateReplacement returns the replacement effect as one that watches for a player proliferating (701.34); ok is false for another.
func proliferateReplacement(r model.ReplacementEffect) (e model.EventReplacement[model.ProposedProliferate], ok bool) {
	switch r := r.(type) {
	case model.ProliferateReplacement:
		return model.EventReplacement[model.ProposedProliferate](r), true
	case model.Replacement, model.CounterReplacement:
	}
	return e, false
}

// proliferateOnce has player p choose any number of permanents and players that have a counter, then gives each one more counter of each kind it has (701.34a),
// which the player puts (122.6a): through the replacement effects of counters put on each.
func (g *Game) proliferateOnce(p PlayerID, resolving ObjectID) {
	c := Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: model.ActionProliferate}}
	for _, id := range g.battlefield {
		if !g.objects[id].counters.IsZero() {
			c.Options = append(c.Options, Option{Kind: OptionKindObject, Object: id})
		}
	}
	for q := range g.playerCount() {
		if g.inGame(q) && !g.players[q].counters.IsZero() {
			c.Options = append(c.Options, Option{Kind: OptionKindPlayer, Player: q})
		}
	}
	c.Most = len(c.Options)
	chosen := g.choose(c)
	g.beginSimultaneous()
	for _, o := range chosen {
		if o.Kind == OptionKindPlayer {
			g.giveCounters(p, o.Player, g.players[o.Player].counters.OneOfEach())
			continue
		}
		g.putCountersOn(p, o.Object, g.objects[o.Object].counters.OneOfEach())
	}
	g.record(model.Proliferated{Player: p})
	g.endSimultaneous()
}
