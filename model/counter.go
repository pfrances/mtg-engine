package model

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
	// CounterKindSlime is a counter with no rule of its own (122.1): what Sludge Monster reads.
	CounterKindSlime
)

// Counters counts the counters an object or a player has, indexed by kind (122.1). Its zero value is no counters.
type Counters [CounterKindSlime + 1]int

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
	case CounterKindMinusOneMinusOne, CounterKindPoison, CounterKindPlusOnePlusOne, CounterKindCharge, CounterKindLoyalty, CounterKindSlime:
	}
	return 0, false
}
