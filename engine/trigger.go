package engine

import "slices"

// TriggeredAbility is a triggered ability that has triggered and waits to be put on the stack (603.3).
// It is controlled by the player who controlled its source as it triggered (603.3a).
type TriggeredAbility struct {
	Source  ObjectID // the object whose ability triggered (113.7), which may have ceased to exist since (603.10a)
	Ability int      // the index of the ability among the source's abilities
}

// pendingTrigger is a triggered ability waiting to be put on the stack, with what it was as it triggered:
// the player who controlled its source then, who controls it (603.3a, 109.4b), and the ability of the source it is.
type pendingTrigger struct {
	TriggeredAbility

	controller PlayerID
	ability    *Ability // points into the source's [CardDef], so it is read-only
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
			g.putTrigger(t.Source, abilityOf(pending, t), o.player)
		}
	}
	return len(orders) > 0
}

// putTrigger puts the triggered ability of the source on the stack under the controller's control (603.3), who chooses its targets, if it has any (603.3d);
// an ability for one of whose targets there is no legal choice is removed from the stack instead, and so is one for which the [Chooser] returns targets that aren't legal.
func (g *Game) putTrigger(source ObjectID, ability *Ability, controller PlayerID) {
	id := g.putAbility(source, ability, controller)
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

// abilityOf returns the ability of the source the triggered ability is, as it triggered; the pending triggers hold it.
func abilityOf(pending []pendingTrigger, t TriggeredAbility) *Ability {
	for _, pt := range pending {
		if pt.TriggeredAbility == t {
			return pt.ability
		}
	}
	return nil
}

// triggered returns the triggered abilities the batch of events that just happened triggers, in the order the events happened, then by source.
// The sources checked are the permanents on the battlefield immediately after the batch (603.10),
// and also immediately before it for an ability that looks back in time (603.10a), using their last known information.
// It runs as the batch closes, so each source's controller and abilities, and the state its trigger condition reads, are those of that moment.
func (g *Game) triggered() []pendingTrigger {
	if len(g.events) == 0 {
		return nil
	}
	sources := g.possibleSources()
	var triggered []pendingTrigger
	for _, e := range g.events {
		for _, s := range sources {
			abilities := g.characteristics(s.id).abilities
			for i := range abilities {
				if g.triggersOn(abilities[i].Trigger, s, e) {
					triggered = append(triggered, pendingTrigger{TriggeredAbility{Source: s.id, Ability: i}, g.controller(s.id), &abilities[i]})
				}
			}
		}
	}
	return triggered
}

// possibleSource is a permanent that was on the battlefield immediately before or immediately after the batch of events.
type possibleSource struct {
	id ObjectID
	// entered and left report whether it entered or left the battlefield in the batch.
	entered, left bool
}

// saw reports whether the permanent was on the battlefield immediately after the batch (603.10).
func (s possibleSource) saw() bool { return !s.left }

// sawLookingBack reports whether the permanent was on the battlefield immediately before the batch (603.10a).
func (s possibleSource) sawLookingBack() bool { return !s.entered }

// possibleSources returns the permanents on the battlefield now or that left it in the batch, in the order they became objects.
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
		s := possibleSource{id: id}
		for _, e := range g.events {
			switch {
			case e.kind == eventKindZoneChange && e.newObject == id:
				s.entered = true
			case e.kind == eventKindZoneChange && e.object == id:
				s.left = true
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
		return dies && s.sawLookingBack() && g.isCreature(e.object) && g.controller(e.object) == g.controller(s.id)
	case TriggerKindDealsCombatDamageToAPlayer:
		return e.kind == eventKindDamage && e.damage.combat && e.damage.permanent == 0 && e.damage.source == s.id && s.saw()
	case TriggerKindBecomesTargetOfSpell:
		return g.becameTargetOfSpell(t, s, e)
	case TriggerKindEnters:
		enters := e.kind == eventKindZoneChange && e.to == zoneBattlefield
		if t.Self {
			return enters && e.newObject == s.id
		}
		return enters && s.saw() && g.matches(t.Filter, e.newObject, g.controller(s.id))
	case TriggerKindYouCastSpell:
		return e.kind == eventKindCast && g.controller(e.object) == g.controller(s.id) && g.matches(t.Filter, e.object, g.controller(s.id)) && s.saw()
	case TriggerKindYouProliferate:
		return e.kind == eventKindProliferate && e.player == g.controller(s.id) && s.saw()
	case TriggerKindBeginningOfYourStep:
		return e.kind == eventKindStepBegins && e.step == t.Step && e.active == g.controller(s.id) && s.saw()
	default:
		return false // not a triggered ability
	}
}

// becameTargetOfSpell reports whether the event is a permanent matching the trigger's filter, relative to the source's controller, becoming the target of a spell,
// with the source on the battlefield (603.2e). A creature spell isn't a creature (109.2), so it doesn't count.
func (g *Game) becameTargetOfSpell(t Trigger, s possibleSource, e event) bool {
	return e.kind == eventKindBecomesTarget && !g.isAbility(e.targeting) && g.permanent(e.object) != nil &&
		g.matches(t.Filter, e.object, g.controller(s.id)) && s.saw()
}
