package engine

import (
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// State-based actions are performed each time a player would receive priority (117.5, 704), and the game ends once one player or none is left in it (104.2a, 104.4a).
// The mechanic keeps whether the game is over and who won it. A player who loses leaves the game (800.4), which it does too (leaving_mechanic.go).
// It asks the game for each thing that is another's, through the interfaces below.

// standing is who is still in the game (104.2a, 800.4).
type standing interface {
	Count() PlayerID
	InGame(p PlayerID) bool
	InGameCount() int
}

// apnapOrdering is what ordering the players' choices asks (101.4).
type apnapOrdering interface {
	Active() PlayerID
	InAPNAPOrder(active PlayerID) []PlayerID
}

// lossReading is what telling which players lose asks (704.5a-c, 704.6c).
type lossReading interface {
	Count() PlayerID
	HasLeft(p PlayerID) bool
	Life(p PlayerID) int
	DrewFromEmpty(p PlayerID) bool
	Counters(p PlayerID) model.Counters
	MostCommanderDamage(p PlayerID) int
	Format() Format
	ForgetDrawFromEmpty(p PlayerID) // only a draw since this check counts at the next one (704.5b)
}

// characterReading is what an object is.
type characterReading interface { //nolint:iface // each mechanic declares what it asks, for the package it moves to
	Characteristics(id ObjectID) layers.Characteristics
}

// loyaltyReading is what telling whether a planeswalker has no loyalty asks (704.5i).
type loyaltyReading interface {
	characterReading
	CountersOn(id ObjectID) model.Counters
}

// damageReading is what telling whether a creature is lethally damaged asks (704.5g-h).
type damageReading interface {
	characterReading
	CanBeDestroyed(id ObjectID) bool // 701.8a, 702.12b
	Damage(id ObjectID) int
	Deathtouched(id ObjectID) bool // dealt damage by a source with deathtouch since the last check
}

// sharedZoneReading is what is in the zones the players share, besides the battlefield.
type sharedZoneReading interface {
	Stack() []ObjectID // from the bottom up, the table's own: copied before objects leave it
	Exiled() []ObjectID
}

// ownedZoneReading is what is in the zones each player has their own of.
type ownedZoneReading interface {
	Library(p PlayerID) []ObjectID
	Hand(p PlayerID) []ObjectID
	Graveyard(p PlayerID) []ObjectID
	CommandZone(p PlayerID) []ObjectID
}

// tokenReading is what telling whether a token or a copy of a card is in a zone it can't be in asks (704.5d-e).
type tokenReading interface {
	Count() PlayerID
	Zone(id ObjectID) model.Zone
	IsToken(id ObjectID) bool
	IsCopy(id ObjectID) bool // a copy of a card (707.12)
	IsAbility(id ObjectID) bool
}

// strayFinding is what finding the tokens and copies that cease to exist asks.
type strayFinding interface {
	sharedZoneReading
	ownedZoneReading
	tokenReading
}

// legendReading is what grouping the legendary permanents asks (704.5j).
type legendReading interface {
	characterReading
	Battlefield() []ObjectID // in the order the permanents entered it
	Controller(id ObjectID) PlayerID
}

// legendKeeping is what the legend rule asks.
type legendKeeping interface {
	legendReading
	apnapOrdering
	Choose(c Choice) []Option
}

// commanderReading is what telling which commanders may return to the command zone asks (903.9a).
type commanderReading interface {
	Exiled() []ObjectID
	Graveyard(p PlayerID) []ObjectID
	IsCommander(id ObjectID) bool
	Owner(id ObjectID) PlayerID
	StayedOutOfCommandZone(id ObjectID) bool // its owner left it where it is
}

// commanderReturning is what having owners return their commanders asks (903.9a).
type commanderReturning interface {
	commanderReading
	apnapOrdering
	Chosen(c Choice) []int
	SetStayedOutOfCommandZone(id ObjectID)
}

// ruleChecking is what finding the state-based actions that apply asks, the legend rule's and the commanders' choices made.
type ruleChecking interface {
	legendKeeping
	commanderReturning
	strayFinding
	lossReading
	loyaltyReading
	damageReading
	ClearDeathtouched(id ObjectID)
	IllegalAttachments() (graveyard, unattached []ObjectID) // 704.5m, 704.5n
}

// sbaBatch is how what happens at once is bracketed (704.3).
type sbaBatch interface { //nolint:iface // each mechanic declares what it asks, for the package it moves to
	BeginSimultaneous()
	EndSimultaneous()
}

// sbaActing is how the state-based actions found are performed, besides the players leaving.
type sbaActing interface {
	sbaBatch
	RemoveCounters(id ObjectID, kind CounterKind, n int)                  // 704.5q
	RemoveObject(id ObjectID)                                             // 704.5d-e
	Unattach(id ObjectID)                                                 // 704.5n, 702.103f
	Destroying(ms []objects.ZoneMove, ids ...ObjectID) []objects.ZoneMove // 701.8a
	MoveAll(ms []objects.ZoneMove) []model.LeftZone
}

// performing is what performing the state-based actions asks.
type performing interface {
	ruleChecking
	sbaActing
	leaving
}

// priorityPerforming is what happens each time a player would receive priority asks (117.5).
type priorityPerforming interface {
	performing
	standing
	PutTriggersOnStack(order []PlayerID) bool // those waiting, in the given player order (603.3)
}

// poisonToLose is the number of poison counters that makes a player lose (704.5c).
const poisonToLose = 10

// commanderDamageToLose is the combat damage from the same commander that makes a player lose (704.6c, 903.10a).
const commanderDamageToLose = 21

// sbaWriter is what the state-based actions write their state in, for the game's fingerprint.
type sbaWriter interface {
	Flag(v bool)
	Num(n int)
}

// stateBasedActions are the state-based actions, the players leaving the game and how the game ends.
type stateBasedActions struct {
	over   bool
	winner PlayerID // meaningful only once over; -1 for a draw
}

// fingerprint writes whether the game is over and who won it.
func (s *stateBasedActions) fingerprint(w sbaWriter) {
	w.Flag(s.over)
	w.Num(int(s.winner))
}

// isOver reports whether the game has ended (104.1).
func (s *stateBasedActions) isOver() bool { return s.over }

// won reports the player who won; ok is false while the game goes on and when it ended in a draw.
func (s *stateBasedActions) won() (p PlayerID, ok bool) {
	if !s.over || s.winner < 0 {
		return 0, false
	}
	return s.winner, true
}

// beforePriority does what the game does each time a player would receive priority (117.5):
// it performs state-based actions until none applies (704.3), then puts triggered abilities on the stack (603.3), repeating both until neither happens.
// Once that is done, the game ends if one player or none is left in it (104.2a, 104.4a).
// It returns whether any state-based action was performed or any ability put on the stack, and whether the passes so far no longer tell
// whether everyone has passed in succession: a player left the game, or an ability went on the stack.
func (s *stateBasedActions) beforePriority(g priorityPerforming) (acted, restart bool) {
	for {
		performed, playerLeft := s.performUntilNone(g)
		acted = acted || performed
		restart = restart || playerLeft
		if !g.PutTriggersOnStack(g.InAPNAPOrder(g.Active())) {
			break
		}
		acted, restart = true, true // 603.3b: the game checks state-based actions again
	}
	s.endIfDecided(g)
	return acted, restart
}

// performUntilNone performs state-based actions until none applies, the check repeated after each event (704.3).
// It reports whether it performed any, and whether a player left the game.
func (s *stateBasedActions) performUntilNone(g performing) (performed, left bool) {
	for {
		p, l := s.perform(g)
		left = left || l
		if !p {
			return performed, left
		}
		performed = true
	}
}

// perform finds every state-based action that applies, then performs them all simultaneously, as a single event (704.3).
// It reports whether it performed any, and whether a player left the game.
func (s *stateBasedActions) perform(g performing) (performed, left bool) {
	commanders := s.commandersToReturn(g)
	legendRule := s.legendRuleLosers(g)
	var noToughnessOrLoyalty, destroyed, annihilating []ObjectID
	for _, id := range g.Battlefield() {
		switch {
		case s.hasZeroToughness(g, id), s.hasZeroLoyalty(g, id):
			noToughnessOrLoyalty = append(noToughnessOrLoyalty, id)
		case s.isLethallyDamaged(g, id):
			destroyed = append(destroyed, id)
		}
		if c := g.CountersOn(id); c.Of(CounterKindPlusOnePlusOne) > 0 && c.Of(CounterKindMinusOneMinusOne) > 0 {
			annihilating = append(annihilating, id)
		}
		g.ClearDeathtouched(id) // 704.5h: only damage since this check counts at the next one
	}
	ceasing := s.tokensOffBattlefield(g)
	auras, unattached := g.IllegalAttachments()
	var losing []PlayerID
	for p := range g.Count() {
		if g.HasLeft(p) {
			continue
		}
		// A player loses through 704.5a, 704.5b, 704.5c or 704.6c, which only a Commander game has: a Brawl game doesn't (903.12h).
		if g.Life(p) <= 0 || g.DrewFromEmpty(p) || g.Counters(p).Of(CounterKindPoison) >= poisonToLose || (g.Format() == FormatCommander && g.MostCommanderDamage(p) >= commanderDamageToLose) {
			losing = append(losing, p)
		}
		g.ForgetDrawFromEmpty(p)
	}

	g.BeginSimultaneous()
	for _, id := range annihilating {
		c := g.CountersOn(id) // 704.5q
		n := min(c.Of(CounterKindPlusOnePlusOne), c.Of(CounterKindMinusOneMinusOne))
		g.RemoveCounters(id, CounterKindPlusOnePlusOne, n)
		g.RemoveCounters(id, CounterKindMinusOneMinusOne, n)
	}
	for _, id := range ceasing {
		g.RemoveObject(id) // 704.5d
	}
	for _, id := range unattached {
		g.Unattach(id) // 704.5n, 702.103f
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
	g.MoveAll(g.Destroying(ms, destroyed...)) // 704.5g, 704.5h
	// Players leave last: a permanent destroyed in the same event is no longer theirs to take along or have exiled (800.4a).
	for _, p := range losing {
		s.leave(g, p)
	}
	g.EndSimultaneous()
	left = len(losing) > 0
	return len(ceasing) > 0 || len(commanders) > 0 || len(legendRule) > 0 || len(noToughnessOrLoyalty) > 0 || len(destroyed) > 0 || len(auras) > 0 || len(unattached) > 0 || len(annihilating) > 0 || left, left
}

// commandersToReturn returns each commander put into its owner's graveyard or into exile since the last check of state-based actions
// that its owner chooses to put into the command zone, the state-based action of 903.9a. A commander left there isn't asked about again.
func (*stateBasedActions) commandersToReturn(g commanderReturning) []ObjectID {
	var commanders []ObjectID
	for _, p := range g.InAPNAPOrder(g.Active()) {
		for _, id := range slices.Concat(g.Graveyard(p), g.Exiled()) {
			if !g.IsCommander(id) || g.Owner(id) != p || g.StayedOutOfCommandZone(id) {
				continue
			}
			returns := Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionReturnToCommandZone}, Options: []Option{{Kind: OptionKindDo}}, Most: 1}
			if len(g.Chosen(returns)) > 0 {
				commanders = append(commanders, id)
			} else {
				g.SetStayedOutOfCommandZone(id)
			}
		}
	}
	return commanders
}

// legendRuleLosers returns the legendary permanents that the legend rule puts into their owners' graveyards (704.5j): of the legendary permanents with the same name
// that a player controls, all but the one they choose to keep. Players choose in APNAP order (101.4).
func (s *stateBasedActions) legendRuleLosers(g legendKeeping) []ObjectID {
	groups := s.sameNameLegends(g)
	if groups == nil {
		return nil
	}
	var losers []ObjectID
	for _, p := range g.InAPNAPOrder(g.Active()) {
		for _, group := range groups {
			if group.controller != p {
				continue
			}
			keep := Choice{Player: p, Purpose: model.Purpose{Action: model.ActionKeepLegendary}, Options: choosing.ObjectOptions(group.ids), Least: 1, Most: 1}
			kept := g.Choose(keep)[0].Object
			losers = slices.Concat(losers, slices.DeleteFunc(slices.Clone(group.ids), func(id ObjectID) bool { return id == kept }))
		}
	}
	return losers
}

// sameNameLegends returns the groups of two or more legendary permanents with the same name that a player controls, in the order their first permanents entered the battlefield,
// or nil if there is none. It reads the battlefield once and allocates nothing for a battlefield with no such group: state-based actions are checked at every priority (704.3).
// An object with no name has the same name as no other object (201.2a).
func (*stateBasedActions) sameNameLegends(g legendReading) []legends {
	type legend struct {
		id         ObjectID
		controller PlayerID
		name       string
		grouped    bool
	}
	var buffer [16]legend
	seen := buffer[:0]
	for _, id := range g.Battlefield() {
		c := g.Characteristics(id)
		if !c.Supertypes.Has(SupertypeLegendary) || c.Name == "" {
			continue
		}
		seen = append(seen, legend{id: id, controller: g.Controller(id), name: c.Name})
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

// hasZeroToughness reports whether the object is a creature with toughness 0 or less (704.5f).
// It is put into its owner's graveyard, not destroyed (701.8b).
func (*stateBasedActions) hasZeroToughness(g characterReading, id ObjectID) bool {
	c := g.Characteristics(id)
	return c.Types.Has(CardTypeCreature) && c.Toughness <= 0
}

// hasZeroLoyalty reports whether the object is a planeswalker with loyalty 0 (704.5i): its loyalty is the number of loyalty counters on it (306.5c).
// It is put into its owner's graveyard, not destroyed (701.8b).
func (*stateBasedActions) hasZeroLoyalty(g loyaltyReading, id ObjectID) bool {
	return g.Characteristics(id).Types.Has(CardTypePlaneswalker) && g.CountersOn(id).Of(CounterKindLoyalty) <= 0
}

// isLethallyDamaged reports whether the object is a creature that state-based actions destroy:
// one with toughness greater than 0 and lethal damage marked on it (704.5g) or dealt damage by a source with deathtouch (704.5h), unless it is indestructible (702.12b).
func (*stateBasedActions) isLethallyDamaged(g damageReading, id ObjectID) bool {
	c := g.Characteristics(id)
	return c.Types.Has(CardTypeCreature) && g.CanBeDestroyed(id) && (g.Damage(id) >= c.Toughness || g.Deathtouched(id))
}

// tokensOffBattlefield returns the tokens in a zone other than the battlefield (704.5d, 111.7), and the copies of a card in one other than the stack and the battlefield (704.5e, 707.10a):
// they cease to exist the next time state-based actions are checked, after the triggered abilities that saw them change zones have triggered (603.10a).
func (*stateBasedActions) tokensOffBattlefield(g strayFinding) []ObjectID {
	var tokens []ObjectID
	zones := slices.Concat(g.Exiled(), g.Stack())
	for p := range g.Count() {
		zones = slices.Concat(zones, g.Library(p), g.Hand(p), g.Graveyard(p), g.CommandZone(p))
	}
	for _, id := range zones {
		if (g.IsToken(id) || g.IsCopy(id) && g.Zone(id) != zoneStack) && !g.IsAbility(id) {
			tokens = append(tokens, id)
		}
	}
	return tokens
}

// endIfDecided ends the game if one player or none is left in it (104.2a, 104.4a), and reports whether it is over.
func (s *stateBasedActions) endIfDecided(g standing) bool {
	switch g.InGameCount() {
	case 0: // 104.4a: everyone left lost at once
		s.over, s.winner = true, -1
	case 1: // 104.2a
		s.over = true
		for p := range g.Count() {
			if g.InGame(p) {
				s.winner = p
			}
		}
	}
	return s.over
}

// legends is a group of legendary permanents that one player controls and that have the same name (704.5j).
type legends struct {
	controller PlayerID
	ids        []ObjectID
}
