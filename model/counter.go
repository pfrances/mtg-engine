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
)

// Counters counts the counters an object or a player has, indexed by kind (122.1). Its zero value is no counters.
type Counters [CounterKindCharge + 1]int
