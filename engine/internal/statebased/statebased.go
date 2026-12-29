// Package statebased performs the state-based actions (704), each time a player would receive priority (117.5). A player who loses leaves the game (800.4),
// which ends as soon as one player or none is left in it (104.2a, 104.4a): nothing more is asked of anyone then (104.1).
// It keeps nothing: what they change is the objects' and the players'. It asks the game for each thing that is another's, through the interfaces it declares.
package statebased

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// apnapOrdering is what ordering the players' choices asks (101.4).
type apnapOrdering interface {
	Active() model.PlayerID
	InAPNAPOrder(active model.PlayerID) []model.PlayerID
}

// lossReading is what telling which players lose asks (704.5a-c, 704.6c).
type lossReading interface {
	Count() model.PlayerID
	HasLeft(p model.PlayerID) bool
	Life(p model.PlayerID) int
	DrewFromEmpty(p model.PlayerID) bool
	Counters(p model.PlayerID) model.Counters
	MostCommanderDamage(p model.PlayerID) int
	Format() model.Format
	CantLoseGame(p model.PlayerID) bool   // a rule in force says so (101.2)
	ForgetDrawFromEmpty(p model.PlayerID) // only a draw since this check counts at the next one (704.5b)
}

// characterReading is what an object is.
type characterReading interface {
	Characteristics(id model.ObjectID) layers.Characteristics
}

// loyaltyReading is what telling whether a planeswalker has no loyalty asks (704.5i).
type loyaltyReading interface {
	characterReading
	CountersOn(id model.ObjectID) model.Counters
}

// sagaReading is what telling whether a Saga has had its final chapter asks (704.5s).
type sagaReading interface {
	characterReading
	CountersOn(id model.ObjectID) model.Counters
	ChapterAbilityPending(id model.ObjectID) bool // it is the source of one that has triggered but not yet left the stack
}

// damageReading is what telling whether a creature is lethally damaged asks (704.5g-h).
type damageReading interface {
	characterReading
	CanBeDestroyed(id model.ObjectID) bool // 701.8a, 702.12b
	Damage(id model.ObjectID) int
	Deathtouched(id model.ObjectID) bool // dealt damage by a source with deathtouch since the last check
}

// tokenReading is what telling whether a token or a copy of a card or of a spell is in a zone it can't be in asks (704.5d-e).
type tokenReading interface {
	Count() model.PlayerID
	Zone(id model.ObjectID) model.Zone
	IsToken(id model.ObjectID) bool
	IsCopy(id model.ObjectID) bool // a copy of a card (707.12) or of a spell (707.10)
	IsAbility(id model.ObjectID) bool
}

// strayFinding is what finding the tokens and copies that cease to exist asks.
type strayFinding interface {
	Stack() []model.ObjectID // from the bottom up, the table's own: copied before objects leave it
	Exiled() []model.ObjectID
	Library(p model.PlayerID) []model.ObjectID
	Hand(p model.PlayerID) []model.ObjectID
	Graveyard(p model.PlayerID) []model.ObjectID
	CommandZone(p model.PlayerID) []model.ObjectID
	tokenReading
}

// legendReading is what grouping the legendary permanents asks (704.5j).
type legendReading interface {
	characterReading
	Battlefield() []model.ObjectID // in the order the permanents entered it
	Controller(id model.ObjectID) model.PlayerID
}

// legendKeeping is what the legend rule asks.
type legendKeeping interface {
	legendReading
	Choose(c choices.Choice) []choices.Option
}

// commanderReading is what telling which commanders may return to the command zone asks (903.9a).
type commanderReading interface {
	Exiled() []model.ObjectID
	Graveyard(p model.PlayerID) []model.ObjectID
	IsCommander(id model.ObjectID) bool
	Owner(id model.ObjectID) model.PlayerID
	StayedOutOfCommandZone(id model.ObjectID) bool // its owner left it where it is
}

// commanderReturning is what having owners return their commanders asks (903.9a).
type commanderReturning interface {
	commanderReading
	Chosen(c choices.Choice) []int
	SetStayedOutOfCommandZone(id model.ObjectID)
}

// ruleChoosing is what the choices of the state-based actions ask, the commanders' owners' and the legend rule's.
type ruleChoosing interface {
	apnapOrdering
	commanderReturning
	legendKeeping
}

// ruleChecking is what finding the state-based actions that apply asks, the players' choices made.
type ruleChecking interface {
	ruleChoosing
	strayFinding
	lossReading
	sagaReading
	damageReading
	ClearDeathtouched(id model.ObjectID)
	IllegalAttachments() (graveyard, unattached []model.ObjectID) // 704.5m, 704.5n
}

// batch is how what happens at once is bracketed (704.3).
type batch interface {
	BeginSimultaneous()
	EndSimultaneous()
}

// playersLeaving is how the players who lose leave the game.
type playersLeaving interface {
	LookBack(players []model.PlayerID) // reads what is as it is before any of the actions (603.10f, 704.8)
	Depart(players []model.PlayerID)   // at once (800.4a)
}

// staying is what is done to the permanents that don't leave the battlefield.
type staying interface {
	IsPermanent(id model.ObjectID) bool // on the battlefield
	Owner(id model.ObjectID) model.PlayerID
	AttachedTo(id model.ObjectID) model.ObjectID
	RemoveCounters(id model.ObjectID, kind model.CounterKind, n int) // 704.5q
	Unattach(id model.ObjectID)                                      // 704.5n, 702.103f
}

// acting is how the state-based actions found are performed, the players who lose leaving the game too.
type acting interface {
	batch
	playersLeaving
	staying
	EndIfDecided() bool                                                              // ends the game once one player or none is left in it (104.2a, 104.4a), and reports whether it is over
	RemoveObject(id model.ObjectID)                                                  // 704.5d-e
	Destroying(ms []objects.ZoneChange, ids ...model.ObjectID) []objects.ZoneChange  // 701.8a
	Sacrificing(ms []objects.ZoneChange, ids ...model.ObjectID) []objects.ZoneChange // 701.21a
	MoveAll(ms []objects.ZoneChange) []model.LeftZone
}

// performing is what performing the state-based actions asks.
type performing interface {
	ruleChecking
	acting
}

// priorityPerforming is what happens each time a player would receive priority asks (117.5).
type priorityPerforming interface {
	performing
	PutTriggersOnStack(order []model.PlayerID) bool // those waiting, in the given player order (603.3)
}

// poisonToLose is the number of poison counters that makes a player lose (704.5c).
const poisonToLose = 10

// commanderDamageToLose is the combat damage from the same commander that makes a player lose (704.6c, 903.10a).
const commanderDamageToLose = 21

// BeforePriority does what the game does each time a player would receive priority (117.5):
// it performs state-based actions until none applies (704.3), then puts triggered abilities on the stack (603.3), repeating both until neither happens.
// Once the game is over, it does neither (104.1).
// It returns whether any state-based action was performed or any ability put on the stack, and whether any ability was.
func BeforePriority(g priorityPerforming) (acted, triggered bool) {
	for {
		performed, over := PerformUntilNone(g)
		acted = acted || performed
		if over || !g.PutTriggersOnStack(g.InAPNAPOrder(g.Active())) {
			break
		}
		acted, triggered = true, true // 603.3b: the game checks state-based actions again
	}
	return acted, triggered
}

// PerformUntilNone performs state-based actions until none applies, the check repeated after each event (704.3),
// or until the game is over, which an effect or an event that leaves one player or none in it makes it at once (104.1, 104.2a, 104.4a): none is performed in a game
// that already is. It reports whether it performed any, and whether the game is over.
func PerformUntilNone(g performing) (performed, over bool) {
	for !g.EndIfDecided() {
		if !perform(g) {
			return performed, false
		}
		performed = true
	}
	return performed, true
}

// perform finds every state-based action that applies, then performs them all simultaneously, as a single event (704.3).
// It reports whether it performed any.
func perform(g performing) bool {
	commanders, legendRule := playersChoices(g)
	var noToughnessOrLoyalty, destroyed, completed, annihilating []model.ObjectID
	for _, id := range g.Battlefield() {
		switch {
		case hasZeroToughness(g, id), hasZeroLoyalty(g, id):
			noToughnessOrLoyalty = append(noToughnessOrLoyalty, id)
		case isLethallyDamaged(g, id):
			destroyed = append(destroyed, id)
		case isCompletedSaga(g, id):
			completed = append(completed, id)
		}
		if c := g.CountersOn(id); c.Of(model.CounterKindPlusOnePlusOne) > 0 && c.Of(model.CounterKindMinusOneMinusOne) > 0 {
			annihilating = append(annihilating, id)
		}
		g.ClearDeathtouched(id) // 704.5h: only damage since this check counts at the next one
	}
	ceasing := tokensOffBattlefield(g)
	auras, unattached := g.IllegalAttachments()
	hosts := permanentHosts(g, unattached)
	var losing []model.PlayerID
	for p := range g.Count() {
		if g.HasLeft(p) {
			continue
		}
		if meetsLossCondition(g, p) && !g.CantLoseGame(p) {
			losing = append(losing, p)
		}
		g.ForgetDrawFromEmpty(p)
	}

	g.BeginSimultaneous()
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
		removeCounterPairs(g, id, losing)
	}
	for i, id := range unattached {
		unattachStaying(g, id, hosts[i], losing)
	}
	// Players leave last: a permanent destroyed in the same event is no longer theirs to take along or have exiled (800.4a).
	g.Depart(losing)
	g.EndSimultaneous()
	return len(ceasing) > 0 || len(commanders) > 0 || len(legendRule) > 0 || len(noToughnessOrLoyalty) > 0 || len(destroyed) > 0 || len(completed) > 0 || len(auras) > 0 || len(unattached) > 0 || len(annihilating) > 0 || len(losing) > 0
}

// meetsLossCondition reports whether player p loses through 704.5a, 704.5b, 704.5c or 704.6c, which only a Commander game has: a Brawl game doesn't (903.12h).
func meetsLossCondition(g lossReading, p model.PlayerID) bool {
	return g.Life(p) <= 0 || g.DrewFromEmpty(p) || g.Counters(p).Of(model.CounterKindPoison) >= poisonToLose ||
		(g.Format() == model.FormatCommander && g.MostCommanderDamage(p) >= commanderDamageToLose)
}

// playersChoices returns what the players choose for the state-based actions about to be performed: the commanders their owners put into the command zone (903.9a)
// and the legendary permanents the legend rule puts into graveyards (704.5j). They are performed as one event (704.3), so each player, in APNAP order,
// makes all their commander and legend choices before the next one does (101.4); the choices of replacement effects on what moves come after, once that is known (616.1).
// 101.4c lets a player choose the order of their own, which the engine fixes,
// commanders first, as none depends on another and all are performed at once.
func playersChoices(g ruleChoosing) (commanders, legendRule []model.ObjectID) {
	groups := sameNameLegends(g)
	for _, p := range g.InAPNAPOrder(g.Active()) {
		commanders = append(commanders, commandersToReturn(g, p)...)
		legendRule = append(legendRule, legendRuleLosers(g, p, groups)...)
	}
	return commanders, legendRule
}

// sameNameLegends returns the groups of two or more legendary permanents with the same name that a player controls, in the order their first permanents entered the battlefield,
// or nil if there is none. It reads the battlefield once and allocates nothing for a battlefield with no such group: state-based actions are checked at every priority (704.3).
// An object with no name has the same name as no other object (201.2a).
func sameNameLegends(g legendReading) []legends {
	type legend struct {
		id         model.ObjectID
		controller model.PlayerID
		name       string
		grouped    bool
	}
	var buffer [16]legend
	seen := buffer[:0]
	for _, id := range g.Battlefield() {
		c := g.Characteristics(id)
		if !c.Supertypes.Has(model.SupertypeLegendary) || c.Name == "" {
			continue
		}
		seen = append(seen, legend{id: id, controller: g.Controller(id), name: c.Name})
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
	return groups
}

// commandersToReturn returns each commander of player p put into their graveyard or into exile since the last check of state-based actions
// that they choose to put into the command zone, the state-based action of 903.9a. A commander left there isn't asked about again.
func commandersToReturn(g commanderReturning, p model.PlayerID) []model.ObjectID {
	var commanders []model.ObjectID
	for _, id := range slices.Concat(g.Graveyard(p), g.Exiled()) {
		if !g.IsCommander(id) || g.Owner(id) != p || g.StayedOutOfCommandZone(id) {
			continue
		}
		returns := choices.Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionReturnToCommandZone}, Options: []choices.Option{{Kind: choices.OptionKindDo}}, Most: 1}
		if len(g.Chosen(returns)) > 0 {
			commanders = append(commanders, id)
		} else {
			g.SetStayedOutOfCommandZone(id)
		}
	}
	return commanders
}

// legendRuleLosers returns the legendary permanents of player p that the legend rule puts into their owners' graveyards (704.5j): of each group of
// legendary permanents with the same name that p controls, all but the one they choose to keep.
func legendRuleLosers(g legendKeeping, p model.PlayerID, groups []legends) []model.ObjectID {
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
func hasZeroToughness(g characterReading, id model.ObjectID) bool {
	c := g.Characteristics(id)
	return c.Types.Has(model.CardTypeCreature) && c.Toughness <= 0
}

// hasZeroLoyalty reports whether the object is a planeswalker with loyalty 0 (704.5i): its loyalty is the number of loyalty counters on it (306.5c).
// It is put into its owner's graveyard, not destroyed (701.8b).
func hasZeroLoyalty(g loyaltyReading, id model.ObjectID) bool {
	return g.Characteristics(id).Types.Has(model.CardTypePlaneswalker) && g.CountersOn(id).Of(model.CounterKindLoyalty) <= 0
}

// isCompletedSaga reports whether the permanent is a Saga that state-based actions have its controller sacrifice (704.5s, 715.4): one with chapter abilities and at least as many
// lore counters as its final chapter number, that isn't the source of a chapter ability that has triggered but not yet left the stack.
func isCompletedSaga(g sagaReading, id model.ObjectID) bool {
	c := g.Characteristics(id)
	if !c.Subtypes.Has(model.SubtypeSaga) {
		return false
	}
	final := cardtext.FinalChapter(c.Abilities)
	return final > 0 && g.CountersOn(id).Of(model.CounterKindLore) >= final && !g.ChapterAbilityPending(id)
}

// isLethallyDamaged reports whether the object is a creature that state-based actions destroy:
// one with toughness greater than 0 and lethal damage marked on it (704.5g) or dealt damage by a source with deathtouch (704.5h), unless it is indestructible (702.12b).
func isLethallyDamaged(g damageReading, id model.ObjectID) bool {
	c := g.Characteristics(id)
	return c.Types.Has(model.CardTypeCreature) && g.CanBeDestroyed(id) && (g.Damage(id) >= c.Toughness || g.Deathtouched(id))
}

// tokensOffBattlefield returns the tokens in a zone other than the battlefield (704.5d, 111.7), and the copies of a card or of a spell in one other than the stack and the battlefield (704.5e, 707.10a):
// they cease to exist the next time state-based actions are checked, after the triggered abilities that saw them change zones have triggered (603.10a).
func tokensOffBattlefield(g strayFinding) []model.ObjectID {
	var tokens []model.ObjectID
	zones := slices.Concat(g.Exiled(), g.Stack())
	for p := range g.Count() {
		zones = slices.Concat(zones, g.Library(p), g.Hand(p), g.Graveyard(p), g.CommandZone(p))
	}
	for _, id := range zones {
		if (g.IsToken(id) || g.IsCopy(id) && g.Zone(id) != model.ZoneStack) && !g.IsAbility(id) {
			tokens = append(tokens, id)
		}
	}
	return tokens
}

// permanentHosts returns, for each of the attachments, the permanent it is attached to, or 0 for one attached to none.
func permanentHosts(g staying, attachments []model.ObjectID) []model.ObjectID {
	hosts := make([]model.ObjectID, len(attachments))
	for i, id := range attachments {
		if host := g.AttachedTo(id); g.IsPermanent(host) {
			hosts[i] = host
		}
	}
	return hosts
}

// stays reports whether the permanent is on the battlefield and doesn't leave it with its owner, one of the players who lose (800.4a).
func stays(g staying, id model.ObjectID, losing []model.PlayerID) bool {
	return g.IsPermanent(id) && !slices.Contains(losing, g.Owner(id))
}

// removeCounterPairs removes as many +1/+1 as -1/-1 counters from the permanent, the smaller of the two numbers of them (704.5q), if it stays.
func removeCounterPairs(g interface {
	staying
	CountersOn(id model.ObjectID) model.Counters
}, id model.ObjectID, losing []model.PlayerID,
) {
	if !stays(g, id, losing) {
		return
	}
	c := g.CountersOn(id)
	n := min(c.Of(model.CounterKindPlusOnePlusOne), c.Of(model.CounterKindMinusOneMinusOne))
	g.RemoveCounters(id, model.CounterKindPlusOnePlusOne, n)
	g.RemoveCounters(id, model.CounterKindMinusOneMinusOne, n)
}

// unattachStaying has the permanent become unattached (704.5n), if it stays and so does host, the permanent it was attached to before the actions, 0 for none. What is attached
// to a permanent that leaves the battlefield becomes unattached as the event ends, once its triggered abilities are found, so that one looking back sees what it was
// attached to (603.10a, attaching.UnattachFrom). A host that had phased out before, or left, has no such end of the event.
func unattachStaying(g staying, id, host model.ObjectID, losing []model.PlayerID) {
	if stays(g, id, losing) && (host == 0 || stays(g, host, losing)) {
		g.Unattach(id)
	}
}

// legends is a group of legendary permanents that one player controls and that have the same name (704.5j).
type legends struct {
	controller model.PlayerID
	ids        []model.ObjectID
}
