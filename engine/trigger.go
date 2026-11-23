package engine

import (
	"math"
	"slices"
)

// TriggeredAbility is a triggered ability that has triggered and waits to be put on the stack (603.3).
// It is controlled by the player who controlled its source as it triggered (603.3a).
type TriggeredAbility struct {
	Source  ObjectID // the object whose ability triggered (113.7), which may have ceased to exist since (603.10a)
	Ability int      // the index of the ability among the source's abilities
}

// pendingTrigger is a triggered ability waiting to be put on the stack, with the player who controlled its source as it triggered, who controls it (603.3a, 109.4b).
type pendingTrigger struct {
	TriggeredAbility

	controller PlayerID
}

// putTriggersOnStack checks the events recorded since the last check for the triggered abilities they trigger (603.2), forgets them,
// and puts those abilities on the stack, each player in APNAP order putting the ones they control (603.3b). It reports whether it put any.
func (g *Game) putTriggersOnStack() bool {
	triggered := g.triggered()
	g.events = nil
	put := false
	for i := range g.playerCount() {
		p := (g.active + i) % g.playerCount() // APNAP order (101.4)
		if g.players[p].lost {
			continue // 800.4a: an ability its controller would control after leaving the game ceases to exist
		}
		var theirs []TriggeredAbility
		for _, t := range triggered {
			if t.controller == p {
				theirs = append(theirs, t.TriggeredAbility)
			}
		}
		if len(theirs) == 0 {
			continue
		}
		for _, t := range g.chooser.OrderTriggers(g, p, theirs) {
			g.putAbility(t.Source, &g.characteristics(t.Source).abilities[t.Ability], p)
		}
		put = true
	}
	return put
}

// triggered returns the triggered abilities the recorded events trigger, in the order the events happened, then by source.
// The sources checked for an event are the permanents on the battlefield immediately after it (603.10),
// and also immediately before it for an ability that looks back in time (603.10a), using their last known information.
func (g *Game) triggered() []pendingTrigger {
	if len(g.events) == 0 {
		return nil
	}
	sources := g.possibleSources()
	var triggered []pendingTrigger
	for _, e := range g.events {
		for _, s := range sources {
			abilities := g.characteristics(s.id).abilities
			for i, a := range abilities {
				if g.triggersOn(a.Trigger, s, e) {
					triggered = append(triggered, pendingTrigger{TriggeredAbility{Source: s.id, Ability: i}, g.controller(s.id)})
				}
			}
		}
	}
	return triggered
}

// possibleSource is a permanent that was on the battlefield while some of the recorded events happened, from the batch it entered to the one it left.
type possibleSource struct {
	id            ObjectID
	entered, left int
}

// saw reports whether the permanent was on the battlefield immediately after the event (603.10).
func (s possibleSource) saw(e event) bool { return s.entered <= e.batch && e.batch < s.left }

// sawLookingBack reports whether the permanent was on the battlefield immediately before the event (603.10a).
func (s possibleSource) sawLookingBack(e event) bool { return s.entered < e.batch && e.batch <= s.left }

// possibleSources returns the permanents on the battlefield now or that left it during the recorded events, in the order they became objects.
func (g *Game) possibleSources() []possibleSource {
	ids := slices.Clone(g.battlefield)
	for _, e := range g.events {
		if e.kind == eventKindZoneChange && e.from == zoneBattlefield {
			ids = append(ids, e.object)
		}
	}
	slices.Sort(ids)
	sources := make([]possibleSource, 0, len(ids))
	for _, id := range ids {
		s := possibleSource{id: id, entered: math.MinInt, left: math.MaxInt}
		for _, e := range g.events {
			switch {
			case e.kind == eventKindZoneChange && e.newObject == id:
				s.entered = e.batch
			case e.kind == eventKindZoneChange && e.object == id:
				s.left = e.batch
			}
		}
		sources = append(sources, s)
	}
	return sources
}

// triggersOn reports whether the trigger condition of the source's ability is met by the event (603.2).
func (g *Game) triggersOn(t Trigger, s possibleSource, e event) bool {
	switch t.Kind {
	case TriggerKindCreatureYouControlDies:
		dies := e.kind == eventKindZoneChange && e.from == zoneBattlefield && e.to == zoneGraveyard // 700.4
		return dies && s.sawLookingBack(e) && g.isCreature(e.object) && g.controller(e.object) == g.controller(s.id)
	case TriggerKindDealsCombatDamageToAPlayer:
		return e.kind == eventKindDamage && e.damage.combat && e.damage.permanent == 0 && e.damage.source == s.id && s.saw(e)
	case TriggerKindBeginningOfYourStep:
		return e.kind == eventKindStepBegins && e.step == t.Step && e.active == g.controller(s.id) && s.saw(e)
	default:
		return false // not a triggered ability
	}
}
