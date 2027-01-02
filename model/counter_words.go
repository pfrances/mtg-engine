package model

import (
	"cmp"
	"iter"
	"slices"
)

// CounterKind is a kind of counter, which an object or a player can have (122.1).
type CounterKind int

const (
	// CounterKindMinusOneMinusOne subtracts 1 from the power and toughness of the creature it's on (122.1a).
	CounterKindMinusOneMinusOne CounterKind = iota + 1
	// CounterKindPoison is a counter a player has; ten or more make them lose (122.1f, 704.5c).
	CounterKindPoison
	// CounterKindPlusOnePlusOne adds 1 to the power and toughness of the creature it's on (122.1a).
	CounterKindPlusOnePlusOne
	// CounterKindCharge is a counter a Spacecraft with station puts on itself: what its station symbols read (702.184a, 722.2a).
	CounterKindCharge
	// CounterKindFlying is a keyword counter (122.1b): it gives the object it is on flying, in layer 6 (613.1f). So are the kinds below, which are the keywords of that list
	// the model has (decayed, exalted and shadow have no counter yet).
	CounterKindFlying
	// CounterKindFirstStrike gives first strike (122.1b).
	CounterKindFirstStrike
	// CounterKindDoubleStrike gives double strike (122.1b).
	CounterKindDoubleStrike
	// CounterKindDeathtouch gives deathtouch (122.1b).
	CounterKindDeathtouch
	// CounterKindHaste gives haste (122.1b).
	CounterKindHaste
	// CounterKindHexproof gives hexproof (122.1b).
	CounterKindHexproof
	// CounterKindIndestructible gives indestructible (122.1b).
	CounterKindIndestructible
	// CounterKindLifelink gives lifelink (122.1b).
	CounterKindLifelink
	// CounterKindMenace gives menace (122.1b).
	CounterKindMenace
	// CounterKindReach gives reach (122.1b).
	CounterKindReach
	// CounterKindTrample gives trample (122.1b).
	CounterKindTrample
	// CounterKindVigilance gives vigilance (122.1b).
	CounterKindVigilance
	// CounterKindLoyalty is a loyalty counter: a planeswalker's loyalty is the number of them on it (122.1e, 306.5c).
	CounterKindLoyalty
	// CounterKindOmen is a counter with no rule of its own (122.1): what Celestial Convergence counts down.
	CounterKindOmen
	// CounterKindLore is a lore counter, which tracks a Saga's progress: its chapter abilities trigger as their number reaches them (715.2b, 715.3).
	CounterKindLore
	// CounterKindTime is a time counter (122.1): what Kes reads and what suspend counts down (702.62a). The engine doesn't have the rules of vanishing, which uses it, yet (702.63).
	CounterKindTime
	// CounterKindQuest is a counter with no rule of its own (122.1): what Conquest Mission reads.
	CounterKindQuest
	// CounterKindVow is a counter with no rule of its own (122.1): what Promise of Loyalty's creatures are kept from attacking by.
	CounterKindVow
	// CounterKindPlan is a counter with no rule of its own (122.1): what Glorious Purpose reads.
	CounterKindPlan
	// CounterKindSlime is a counter with no rule of its own (122.1): what Sludge Monster reads.
	CounterKindSlime
	// CounterKindGold is a counter with no rule of its own (122.1): what Dragon's Hoard draws a card with.
	CounterKindGold
	// CounterKindPage is a counter with no rule of its own (122.1): what Mazemind Tome and Tome of Legends read.
	CounterKindPage
	// CounterKindStory is a story counter, which has no rule of its own (122.1): Staff of the Storyteller's.
	CounterKindStory
	// CounterKindStun is a stun counter: the permanent it is on has it removed instead of becoming untapped (122.1d).
	CounterKindStun
	// CounterKindFinality is a finality counter: the permanent it is on is exiled instead of being put into a graveyard from the battlefield (122.1h). It is the last kind, where the kinds an effect can put end.
	CounterKindFinality
)

// Keyword returns the keyword a keyword counter of the kind gives its object (122.1b); ok is false for any other kind of counter.
func (k CounterKind) Keyword() (keyword Keyword, ok bool) {
	switch k {
	case CounterKindFlying:
		return KeywordFlying, true
	case CounterKindFirstStrike:
		return KeywordFirstStrike, true
	case CounterKindDoubleStrike:
		return KeywordDoubleStrike, true
	case CounterKindDeathtouch:
		return KeywordDeathtouch, true
	case CounterKindHaste:
		return KeywordHaste, true
	case CounterKindHexproof:
		return KeywordHexproof, true
	case CounterKindIndestructible:
		return KeywordIndestructible, true
	case CounterKindLifelink:
		return KeywordLifelink, true
	case CounterKindMenace:
		return KeywordMenace, true
	case CounterKindReach:
		return KeywordReach, true
	case CounterKindTrample:
		return KeywordTrample, true
	case CounterKindVigilance:
		return KeywordVigilance, true
	case CounterKindMinusOneMinusOne, CounterKindPoison, CounterKindPlusOnePlusOne, CounterKindCharge, CounterKindLoyalty, CounterKindOmen, CounterKindLore, CounterKindTime,
		CounterKindQuest, CounterKindVow, CounterKindPlan, CounterKindSlime,
		CounterKindGold, CounterKindPage, CounterKindStory, CounterKindStun, CounterKindFinality:
	}
	return 0, false
}

// Counters are the counters an object or a player has (122.1): how many of each kind, for the kinds it has at least one of. Its zero value is no counters.
// What changes it returns a new value, so objects, their clones and the [Object] a [View] sees share one as it is.
type Counters struct {
	s []counter // by increasing kind, none at 0 or less
}

// CountersOf returns n counters of the kind, none for n at 0 or less (107.1b).
func CountersOf(kind CounterKind, n int) Counters {
	return Counters{}.With(kind, n)
}

// Of returns the number of counters of the kind.
func (c Counters) Of(kind CounterKind) int {
	if i, ok := c.find(kind); ok {
		return c.s[i].n
	}
	return 0
}

// All yields each kind there is at least one counter of, with their number, by increasing kind.
func (c Counters) All() iter.Seq2[CounterKind, int] {
	return func(yield func(CounterKind, int) bool) {
		for _, e := range c.s {
			if !yield(e.kind, e.n) {
				return
			}
		}
	}
}

// With returns the counters with n of the kind instead of what there are: none of the kind for n at 0 or less.
func (c Counters) With(kind CounterKind, n int) Counters {
	i, ok := c.find(kind)
	switch {
	case n <= 0 && !ok:
		return c
	case n <= 0 && len(c.s) == 1:
		return Counters{}
	case n <= 0:
		return Counters{slices.Concat(c.s[:i], c.s[i+1:])}
	case ok:
		s := slices.Clone(c.s)
		s[i].n = n
		return Counters{s}
	}
	return Counters{slices.Concat(c.s[:i], []counter{{kind, n}}, c.s[i:])}
}

// OneOfEach returns one counter of each kind there is at least one of, which proliferating adds (701.34a).
func (c Counters) OneOfEach() Counters {
	if len(c.s) == 0 {
		return c
	}
	one := make([]counter, len(c.s))
	for i, e := range c.s {
		one[i] = counter{e.kind, 1}
	}
	return Counters{one}
}

// IsZero reports whether there are no counters.
func (c Counters) IsZero() bool { return len(c.s) == 0 }

// find returns where the kind is or would be in c.s, and whether it is there.
func (c Counters) find(kind CounterKind) (int, bool) {
	return slices.BinarySearchFunc(c.s, kind, func(e counter, kind CounterKind) int { return cmp.Compare(e.kind, kind) })
}

// counter is a number of counters of a kind.
type counter struct {
	kind CounterKind
	n    int
}
