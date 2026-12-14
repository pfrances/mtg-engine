package engine

import (
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// beforePriority does what the game does each time a player would receive priority (117.5):
// it performs state-based actions until none applies (704.3), then puts triggered abilities on the stack (603.3), repeating both until neither happens.
// Once that is done, the game ends if one player or none is left in it (104.2a, 104.4a).
// It returns whether any state-based action was performed or any ability put on the stack, and whether the passes so far no longer tell
// whether everyone has passed in succession: a player left the game, or an ability went on the stack.
func (g *Game) beforePriority() (acted, restart bool) {
	for {
		performed, playerLeft := g.performStateBasedActionsUntilNone()
		acted = acted || performed
		restart = restart || playerLeft
		if !g.triggers.putTriggersOnStack((*triggersPort)(g), g.players.InAPNAPOrder(g.turn.Active())) {
			break
		}
		acted, restart = true, true // 603.3b: the game checks state-based actions again
	}
	g.endIfDecided()
	return acted, restart
}

// endIfDecided ends the game if one player or none is left in it (104.2a, 104.4a), and reports whether it is over.
func (g *Game) endIfDecided() bool {
	switch g.players.InGameCount() {
	case 0: // 104.4a: everyone left lost at once
		g.over, g.winner = true, -1
	case 1: // 104.2a
		g.over = true
		for p := range g.players.Count() {
			if g.players.InGame(p) {
				g.winner = p
			}
		}
	}
	return g.over
}

// performStateBasedActionsUntilNone performs state-based actions until none applies, the check repeated after each event (704.3).
// It reports whether it performed any, and whether a player left the game.
func (g *Game) performStateBasedActionsUntilNone() (performed, left bool) {
	for {
		p, l := g.performStateBasedActions()
		left = left || l
		if !p {
			return performed, left
		}
		performed = true
	}
}

// performStateBasedActions finds every state-based action that applies, then performs them all simultaneously, as a single event (704.3).
// It reports whether it performed any, and whether a player left the game.
func (g *Game) performStateBasedActions() (performed, left bool) {
	commanders := g.commandersToReturn()
	legendRule := g.legendRuleLosers()
	var noToughnessOrLoyalty, destroyed, annihilating []ObjectID
	for _, id := range g.objects.Battlefield() {
		switch {
		case g.hasZeroToughness(id), g.hasZeroLoyalty(id):
			noToughnessOrLoyalty = append(noToughnessOrLoyalty, id)
		case g.isLethallyDamaged(id):
			destroyed = append(destroyed, id)
		}
		if c := g.objects.Object(id).Counters; c.Of(CounterKindPlusOnePlusOne) > 0 && c.Of(CounterKindMinusOneMinusOne) > 0 {
			annihilating = append(annihilating, id)
		}
		g.objects.ClearDeathtouched(id) // 704.5h: only damage since this check counts at the next one
	}
	ceasing := g.tokensOffBattlefield()
	auras, unattached := g.attachment.illegalAttachments((*attachmentPort)(g))
	var losing []PlayerID
	for p := range g.players.Count() {
		if g.players.HasLeft(p) {
			continue
		}
		// A player loses through 704.5a, 704.5b, 704.5c or 704.6c, which only a Commander game has: a Brawl game doesn't (903.12h).
		if g.players.Life(p) <= 0 || g.players.DrewFromEmpty(p) || g.players.Counters(p).Of(CounterKindPoison) >= poisonToLose || (g.format == FormatCommander && g.players.MostCommanderDamage(p) >= commanderDamageToLose) {
			losing = append(losing, p)
		}
		g.players.ForgetDrawFromEmpty(p)
	}

	g.batch.begin()
	for _, id := range annihilating {
		c := g.objects.Object(id).Counters // 704.5q
		n := min(c.Of(CounterKindPlusOnePlusOne), c.Of(CounterKindMinusOneMinusOne))
		g.counters.removeCounters((*countersPort)(g), id, CounterKindPlusOnePlusOne, n)
		g.counters.removeCounters((*countersPort)(g), id, CounterKindMinusOneMinusOne, n)
	}
	for _, id := range ceasing {
		g.zoneChanges.removeObject((*zoneChangesPort)(g), id) // 704.5d
	}
	for _, id := range unattached {
		g.attachment.unattach((*attachmentPort)(g), id) // 704.5n, 702.103f
	}
	// The zone changes, one event whose replacement effects' choices are made in APNAP order (616.1).
	var ms []objects.ZoneMove
	for _, id := range commanders {
		ms = append(ms, objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneCommand}}) // 903.9a
	}
	for _, ids := range [][]ObjectID{auras, legendRule, noToughnessOrLoyalty} {
		for _, id := range ids {
			ms = append(ms, objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneGraveyard}}) // 704.5m, 704.5j, 704.5f, 704.5i: put into the graveyard, not destroyed (701.8b)
		}
	}
	g.zoneChanges.moveAll((*zoneChangesPort)(g), g.permanents.destroying((*permanentsPort)(g), ms, destroyed...)) // 704.5g, 704.5h
	// Players leave last: a permanent destroyed in the same event is no longer theirs to take along or have exiled (800.4a).
	for _, p := range losing {
		g.leave(p)
	}
	g.batch.end((*batchPort)(g))
	left = len(losing) > 0
	return len(ceasing) > 0 || len(commanders) > 0 || len(legendRule) > 0 || len(noToughnessOrLoyalty) > 0 || len(destroyed) > 0 || len(auras) > 0 || len(unattached) > 0 || len(annihilating) > 0 || left, left
}

// tokensOffBattlefield returns the tokens in a zone other than the battlefield (704.5d, 111.7), and the copies of a card in one other than the stack and the battlefield (704.5e, 707.10a):
// they cease to exist the next time state-based actions are checked, after the triggered abilities that saw them change zones have triggered (603.10a).
func (g *Game) tokensOffBattlefield() []ObjectID {
	var tokens []ObjectID
	zones := slices.Concat(g.objects.Exiled(), g.Stack())
	for p := range g.players.Count() {
		zones = slices.Concat(zones, g.objects.Library(p), g.objects.Hand(p), g.objects.Graveyard(p), g.objects.CommandZone(p))
	}
	for _, id := range zones {
		c := g.objects.Card(g.objects.Object(id).Card())
		if (c.IsToken() || c.IsCopy() && g.objects.Object(id).Zone != zoneStack) && !g.objects.IsAbility(id) {
			tokens = append(tokens, id)
		}
	}
	return tokens
}

// legendRuleLosers returns the legendary permanents that the legend rule puts into their owners' graveyards (704.5j): of the legendary permanents with the same name
// that a player controls, all but the one they choose to keep. Players choose in APNAP order (101.4).
func (g *Game) legendRuleLosers() []ObjectID {
	groups := g.sameNameLegends()
	if groups == nil {
		return nil
	}
	var losers []ObjectID
	for _, p := range g.players.InAPNAPOrder(g.turn.Active()) {
		for _, group := range groups {
			if group.controller != p {
				continue
			}
			keep := Choice{Player: p, Purpose: model.Purpose{Action: model.ActionKeepLegendary}, Options: choosing.ObjectOptions(group.ids), Least: 1, Most: 1}
			kept := g.choose(keep)[0].Object
			losers = slices.Concat(losers, slices.DeleteFunc(slices.Clone(group.ids), func(id ObjectID) bool { return id == kept }))
		}
	}
	return losers
}

// legends is a group of legendary permanents that one player controls and that have the same name (704.5j).
type legends struct {
	controller PlayerID
	ids        []ObjectID
}

// sameNameLegends returns the groups of two or more legendary permanents with the same name that a player controls, in the order their first permanents entered the battlefield,
// or nil if there is none. It reads the battlefield once and allocates nothing for a battlefield with no such group: state-based actions are checked at every priority (704.3).
// An object with no name has the same name as no other object (201.2a).
func (g *Game) sameNameLegends() []legends {
	type legend struct {
		id         ObjectID
		controller PlayerID
		name       string
		grouped    bool
	}
	var buffer [16]legend
	seen := buffer[:0]
	for _, id := range g.objects.Battlefield() {
		c := g.characteristics(id)
		if !c.Supertypes.Has(SupertypeLegendary) || c.Name == "" {
			continue
		}
		seen = append(seen, legend{id: id, controller: g.controller(id), name: c.Name})
	}
	var groups []legends
	for i := range seen {
		if seen[i].grouped {
			continue
		}
		var group []ObjectID
		for j := i + 1; j < len(seen); j++ {
			if seen[j].controller != seen[i].controller || seen[j].name != seen[i].name {
				continue
			}
			if group == nil {
				group = []ObjectID{seen[i].id}
			}
			group = append(group, seen[j].id)
			seen[j].grouped = true
		}
		if group != nil {
			groups = append(groups, legends{controller: seen[i].controller, ids: group})
		}
	}
	return groups
}
