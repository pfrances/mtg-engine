// Package statebased performs the state-based actions (704), each time a player would receive priority (117.5). A player who loses leaves the game (800.4),
// which ends as soon as one player or none is left in it (104.2a, 104.4a): nothing more is asked of anyone then (104.1).
// It keeps nothing: what they change is the objects' and the players'. It reads the game from the state the mechanics share and asks for what is another's through [Asks].
package statebased

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// deciding is how the game ends, and which format's rules it is played by.
type deciding interface {
	EndIfDecided() bool // ends the game once one player or none is left in it (104.2a, 104.4a), and reports whether it is over
	Format() model.Format
}

// playersLeaving is how the players who lose leave the game.
type playersLeaving interface {
	LookBack(players []model.PlayerID) // reads what is as it is before any of the actions (603.10f, 704.8)
	Depart(players []model.PlayerID)   // at once (800.4a)
}

// destroying is what the actions ask about destroying and sacrificing permanents.
type destroying interface {
	CanBeDestroyed(id model.ObjectID) bool                                           // 701.8a, 702.12b
	Destroying(ms []objects.ZoneChange, ids ...model.ObjectID) []objects.ZoneChange  // 701.8a
	Sacrificing(ms []objects.ZoneChange, ids ...model.ObjectID) []objects.ZoneChange // 701.21a
}

// attachments is what the actions ask about the permanents attached to another.
type attachments interface {
	IllegalAttachments() (graveyard, unattached []model.ObjectID) // 704.5m, 704.5n
	Unattach(id model.ObjectID)                                   // 704.5n, 702.103f
}

// zoneChanges is how what the actions move, or end, leaves where it is.
type zoneChanges interface {
	RemoveObject(id model.ObjectID) // 704.5d-e
	MoveAll(ms []objects.ZoneChange) []model.LeftZone
}

// chooser is how the players make the choices of the actions.
type chooser interface {
	Choose(c choices.Choice) []choices.Option
	Chosen(c choices.Choice) []int
}

// triggers is what the actions ask of the triggered abilities.
type triggers interface {
	ChapterAbilityPending(id model.ObjectID) bool   // it is the source of one that has triggered but not yet left the stack (704.5s)
	PutTriggersOnStack(order []model.PlayerID) bool // those waiting, in the given player order (603.3)
}

// Asks is what the state-based actions ask of the other mechanics, of the game and of the driver.
type Asks interface {
	eventbatch.Closing
	deciding
	playersLeaving
	destroying
	attachments
	zoneChanges
	chooser
	triggers
	RemoveCounters(id model.ObjectID, kind model.CounterKind, n int) // 704.5q
}

// poisonToLose is the number of poison counters that makes a player lose (704.5c).
const poisonToLose = 10

// commanderDamageToLose is the combat damage from the same commander that makes a player lose (704.6c, 903.10a).
const commanderDamageToLose = 21

// BeforePriority does what the game does each time a player would receive priority (117.5):
// it performs state-based actions until none applies (704.3), then puts triggered abilities on the stack (603.3), repeating both until neither happens.
// Once the game is over, it does neither (104.1).
// It returns whether any state-based action was performed or any ability put on the stack, and whether any ability was.
func BeforePriority(w *world.State, g Asks) (acted, triggered bool) {
	for {
		performed, over := PerformUntilNone(w, g)
		acted = acted || performed
		if over || !g.PutTriggersOnStack(w.Players.InAPNAPOrder(w.Turn.Active())) {
			break
		}
		acted, triggered = true, true // 603.3b: the game checks state-based actions again
	}
	return acted, triggered
}

// PerformUntilNone performs state-based actions until none applies, the check repeated after each event (704.3),
// or until the game is over, which an effect or an event that leaves one player or none in it makes it at once (104.1, 104.2a, 104.4a): none is performed in a game
// that already is. It reports whether it performed any, and whether the game is over.
func PerformUntilNone(w *world.State, g Asks) (performed, over bool) {
	for !g.EndIfDecided() {
		if !perform(w, g) {
			return performed, false
		}
		performed = true
	}
	return performed, true
}

// perform finds every state-based action that applies, then performs them all simultaneously, as a single event (704.3).
// It reports whether it performed any.
func perform(w *world.State, g Asks) bool {
	commanders, legendRule := playersChoices(w, g)
	var noToughnessOrLoyalty, destroyed, completed, annihilating []model.ObjectID
	for _, id := range w.Battlefield() {
		switch {
		case hasZeroToughness(w, id), hasZeroLoyalty(w, id):
			noToughnessOrLoyalty = append(noToughnessOrLoyalty, id)
		case isLethallyDamaged(w, g, id):
			destroyed = append(destroyed, id)
		case isCompletedSaga(w, g, id) && rules.CanBeSacrificed(w, id): // 101.2
			completed = append(completed, id)
		}
		if c := w.Objects.Object(id).Counters; c.Of(model.CounterKindPlusOnePlusOne) > 0 && c.Of(model.CounterKindMinusOneMinusOne) > 0 {
			annihilating = append(annihilating, id)
		}
		w.Objects.ClearDeathtouched(id) // 704.5h: only damage since this check counts at the next one
	}
	ceasing := tokensOffBattlefield(w)
	auras, unattached := g.IllegalAttachments()
	hosts := permanentHosts(w, unattached)
	var losing []model.PlayerID
	for p := range w.Count() {
		if w.Players.HasLeft(p) {
			continue
		}
		if meetsLossCondition(w, g, p) && !rules.AppliesTo[model.CantLoseGame](w, p) {
			losing = append(losing, p)
		}
		w.Players.ForgetDrawFromEmpty(p)
	}

	w.Batch.Begin()
	// 704.8: what leaves the battlefield is known as before any of the actions. MoveAll knows what it moves; what leaves with a player is known here, as Depart comes after the moves,
	// and here what triggers on their losing is read too (603.10f).
	g.LookBack(losing)
	for _, id := range ceasing {
		g.RemoveObject(id) // 704.5d
	}
	// The zone changes, one event whose replacement effects' choices are made in APNAP order (616.1).
	var ms []objects.ZoneChange
	for _, id := range commanders {
		ms = append(ms, objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneCommand}}) // 903.9a
	}
	for _, ids := range [][]model.ObjectID{auras, legendRule, noToughnessOrLoyalty} {
		for _, id := range ids {
			ms = append(ms, objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneGraveyard}}) // 704.5m, 704.5j, 704.5f, 704.5i: put into the graveyard, not destroyed (701.8b)
		}
	}
	ms = g.Sacrificing(ms, completed...)      // 704.5s
	g.MoveAll(g.Destroying(ms, destroyed...)) // 704.5g, 704.5h
	// 704.5q and 704.5n are part of the event in which players lose (704.3), and 800.4a exiles only once they have left, so what it exiles has had them.
	// What leaves in the actions or with its owner keeps its counters and attachment, which are read of it once gone (704.8).
	for _, id := range annihilating {
		removeCounterPairs(w, g, id, losing)
	}
	for i, id := range unattached {
		unattachStaying(w, g, id, hosts[i], losing)
	}
	// Players leave last: a permanent destroyed in the same event is no longer theirs to take along or have exiled (800.4a).
	g.Depart(losing)
	w.End(g)
	return len(ceasing) > 0 || len(commanders) > 0 || len(legendRule) > 0 || len(noToughnessOrLoyalty) > 0 || len(destroyed) > 0 || len(completed) > 0 || len(auras) > 0 || len(unattached) > 0 || len(annihilating) > 0 || len(losing) > 0
}

// meetsLossCondition reports whether player p loses through 704.5a, 704.5b, 704.5c or 704.6c, which only a Commander game has: a Brawl game doesn't (903.12h).
func meetsLossCondition(w *world.State, g Asks, p model.PlayerID) bool {
	return w.Players.Life(p) <= 0 || w.Players.DrewFromEmpty(p) || w.Players.Counters(p).Of(model.CounterKindPoison) >= poisonToLose ||
		(g.Format() == model.FormatCommander && w.Players.MostCommanderDamage(p) >= commanderDamageToLose)
}

// playersChoices returns what the players choose for the state-based actions about to be performed: the commanders their owners put into the command zone (903.9a)
// and the legendary permanents the legend rule puts into graveyards (704.5j). They are performed as one event (704.3), so each player, in APNAP order,
// makes all their commander and legend choices before the next one does (101.4); the choices of replacement effects on what moves come after, once that is known (616.1).
// 101.4c lets a player choose the order of their own, which the engine fixes,
// commanders first, as none depends on another and all are performed at once.
func playersChoices(w *world.State, g Asks) (commanders, legendRule []model.ObjectID) {
	groups := sameNameLegends(w)
	for _, p := range w.Players.InAPNAPOrder(w.Turn.Active()) {
		commanders = append(commanders, commandersToReturn(w, g, p)...)
		legendRule = append(legendRule, legendRuleLosers(g, p, groups)...)
	}
	return commanders, legendRule
}

// sameNameLegends returns the groups of two or more legendary permanents with the same name that a player controls, in the order their first permanents entered the battlefield,
// none if there is none. It reads the battlefield once and allocates nothing for a battlefield with no such group: state-based actions are checked at every priority (704.3).
// The rules in force, which keep some permanents out of their group ([legendRuleApplying]), are read only where there is a group.
// An object with no name has the same name as no other object (201.2a).
func sameNameLegends(w *world.State) []legends {
	type legend struct {
		id         model.ObjectID
		controller model.PlayerID
		name       string
		grouped    bool
	}
	var buffer [16]legend
	seen := buffer[:0]
	for _, id := range w.Battlefield() {
		c := w.Characteristics(id)
		if !c.Supertypes.Has(model.SupertypeLegendary) || c.Name == "" {
			continue
		}
		seen = append(seen, legend{id: id, controller: w.Controller(id), name: c.Name})
	}
	var groups []legends
	for i := range seen {
		if seen[i].grouped {
			continue
		}
		var group []model.ObjectID
		for j := i + 1; j < len(seen); j++ {
			if seen[j].controller != seen[i].controller || seen[j].name != seen[i].name {
				continue
			}
			if group == nil {
				group = []model.ObjectID{seen[i].id}
			}
			group = append(group, seen[j].id)
			seen[j].grouped = true
		}
		if group != nil {
			groups = append(groups, legends{controller: seen[i].controller, ids: group})
		}
	}
	if groups == nil {
		return nil
	}
	return legendRuleApplying(w, groups)
}

// legendRuleApplying returns the groups without the permanents the legend rule doesn't apply to (101.1), and without the groups that leaves fewer than two of.
func legendRuleApplying(w *world.State, groups []legends) []legends {
	exempting := rules.InForce[model.LegendRuleDoesntApply](w)
	if len(exempting) == 0 {
		return groups
	}
	exempt := func(id model.ObjectID) bool {
		obj := rules.Lazy(w, id)
		return slices.ContainsFunc(exempting, func(r rules.Rule[model.LegendRuleDoesntApply]) bool { return obj.CoveredBy(r.View, r.Scope) })
	}
	for i := range groups {
		groups[i].ids = slices.DeleteFunc(groups[i].ids, exempt)
	}
	return slices.DeleteFunc(groups, func(l legends) bool { return len(l.ids) < 2 })
}

// commandersToReturn returns each commander of player p put into their graveyard or into exile since the last check of state-based actions
// that they choose to put into the command zone, the state-based action of 903.9a. A commander left there isn't asked about again.
func commandersToReturn(w *world.State, g Asks, p model.PlayerID) []model.ObjectID {
	var commanders []model.ObjectID
	for _, id := range slices.Concat(w.Graveyard(p), w.Objects.Exiled()) {
		if !w.Objects.IsCommander(id) || w.Owner(id) != p || w.Objects.Object(id).StayedOutOfCommandZone() {
			continue
		}
		returns := choices.Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionReturnToCommandZone}, Options: []choices.Option{{Kind: choices.OptionKindDo}}, Most: 1}
		if len(g.Chosen(returns)) > 0 {
			commanders = append(commanders, id)
		} else {
			w.Objects.SetStayedOutOfCommandZone(id, true)
		}
	}
	return commanders
}

// legendRuleLosers returns the legendary permanents of player p that the legend rule puts into their owners' graveyards (704.5j): of each group of
// legendary permanents with the same name that p controls, all but the one they choose to keep.
func legendRuleLosers(g Asks, p model.PlayerID, groups []legends) []model.ObjectID {
	var losers []model.ObjectID
	for _, group := range groups {
		if group.controller != p {
			continue
		}
		keep := choices.Choice{Player: p, Purpose: model.Purpose{Action: model.ActionKeepLegendary}, Options: choosing.ObjectOptions(group.ids), Least: 1, Most: 1}
		kept := g.Choose(keep)[0].Object
		losers = slices.Concat(losers, slices.DeleteFunc(slices.Clone(group.ids), func(id model.ObjectID) bool { return id == kept }))
	}
	return losers
}

// hasZeroToughness reports whether the object is a creature with toughness 0 or less (704.5f).
// It is put into its owner's graveyard, not destroyed (701.8b).
func hasZeroToughness(w *world.State, id model.ObjectID) bool {
	c := w.Characteristics(id)
	return c.Types.Has(model.CardTypeCreature) && c.Toughness <= 0
}

// hasZeroLoyalty reports whether the object is a planeswalker with loyalty 0 (704.5i): its loyalty is the number of loyalty counters on it (306.5c).
// It is put into its owner's graveyard, not destroyed (701.8b).
func hasZeroLoyalty(w *world.State, id model.ObjectID) bool {
	return w.Characteristics(id).Types.Has(model.CardTypePlaneswalker) && w.Objects.Object(id).Counters.Of(model.CounterKindLoyalty) <= 0
}

// isCompletedSaga reports whether the permanent is a Saga that state-based actions have its controller sacrifice (704.5s, 715.4): one with chapter abilities and at least as many
// lore counters as its final chapter number, that isn't the source of a chapter ability that has triggered but not yet left the stack.
func isCompletedSaga(w *world.State, g Asks, id model.ObjectID) bool {
	c := w.Characteristics(id)
	if !c.Subtypes.Has(model.SubtypeSaga) {
		return false
	}
	final := cardtext.FinalChapter(c.Abilities)
	return final > 0 && w.Objects.Object(id).Counters.Of(model.CounterKindLore) >= final && !g.ChapterAbilityPending(id)
}

// isLethallyDamaged reports whether the object is a creature that state-based actions destroy:
// one with toughness greater than 0 and lethal damage marked on it (704.5g) or dealt damage by a source with deathtouch (704.5h), unless it is indestructible (702.12b).
func isLethallyDamaged(w *world.State, g Asks, id model.ObjectID) bool {
	c := w.Characteristics(id)
	return c.Types.Has(model.CardTypeCreature) && g.CanBeDestroyed(id) && (w.Objects.Object(id).Damage() >= c.Toughness || w.Objects.Object(id).Deathtouched())
}

// tokensOffBattlefield returns the tokens in a zone other than the battlefield (704.5d, 111.7), and the copies of a card or of a spell in one other than the stack and the battlefield (704.5e, 707.10a):
// they cease to exist the next time state-based actions are checked, after the triggered abilities that saw them change zones have triggered (603.10a).
func tokensOffBattlefield(w *world.State) []model.ObjectID {
	var tokens []model.ObjectID
	zones := slices.Concat(w.Objects.Exiled(), w.Objects.Stack())
	for p := range w.Count() {
		zones = slices.Concat(zones, w.Objects.Library(p), w.Objects.Hand(p), w.Graveyard(p), w.Objects.CommandZone(p))
	}
	for _, id := range zones {
		if (w.Objects.IsToken(id) || w.Objects.IsCopy(id) && w.Zone(id) != model.ZoneStack) && !w.Objects.IsAbility(id) {
			tokens = append(tokens, id)
		}
	}
	return tokens
}

// permanentHosts returns, for each of the attachments, the permanent it is attached to, or 0 for one attached to none.
func permanentHosts(w *world.State, attached []model.ObjectID) []model.ObjectID {
	hosts := make([]model.ObjectID, len(attached))
	for i, id := range attached {
		if host := w.Objects.Object(id).AttachedTo; w.Objects.Permanent(host) != nil {
			hosts[i] = host
		}
	}
	return hosts
}

// stays reports whether the permanent is on the battlefield and doesn't leave it with its owner, one of the players who lose (800.4a).
func stays(w *world.State, id model.ObjectID, losing []model.PlayerID) bool {
	return w.Objects.Permanent(id) != nil && !slices.Contains(losing, w.Owner(id))
}

// removeCounterPairs removes as many +1/+1 as -1/-1 counters from the permanent, the smaller of the two numbers of them (704.5q), if it stays.
func removeCounterPairs(w *world.State, g Asks, id model.ObjectID, losing []model.PlayerID) {
	if !stays(w, id, losing) {
		return
	}
	c := w.Objects.Object(id).Counters
	n := min(c.Of(model.CounterKindPlusOnePlusOne), c.Of(model.CounterKindMinusOneMinusOne))
	g.RemoveCounters(id, model.CounterKindPlusOnePlusOne, n)
	g.RemoveCounters(id, model.CounterKindMinusOneMinusOne, n)
}

// unattachStaying has the permanent become unattached (704.5n), if it stays and so does host, the permanent it was attached to before the actions, 0 for none. What is attached
// to a permanent that leaves the battlefield becomes unattached as the event ends, once its triggered abilities are found, so that one looking back sees what it was
// attached to (603.10a, attaching.UnattachFrom). A host that had phased out before, or left, has no such end of the event.
func unattachStaying(w *world.State, g Asks, id, host model.ObjectID, losing []model.PlayerID) {
	if stays(w, id, losing) && (host == 0 || stays(w, host, losing)) {
		g.Unattach(id)
	}
}

// legends is a group of legendary permanents that one player controls and that have the same name (704.5j).
type legends struct {
	controller model.PlayerID
	ids        []model.ObjectID
}
