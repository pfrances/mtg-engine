package engine

// CounterKind is a kind of counter, which an object or a player can have (122.1).
type CounterKind int

const (
	// CounterKindMinusOneMinusOne subtracts 1 from the power and toughness of the creature it's on (122.1a).
	CounterKindMinusOneMinusOne CounterKind = iota + 1
	// CounterKindPoison is a counter a player has; ten or more make them lose (122.1f, 704.5c).
	CounterKindPoison
	// CounterKindPlusOnePlusOne adds 1 to the power and toughness of the creature it's on (122.1a).
	CounterKindPlusOnePlusOne
)

// counterKindCount is one more than the last kind of counter, so that every kind indexes [counters].
const counterKindCount = CounterKindPlusOnePlusOne + 1

// counters counts the counters an object or a player has, indexed by kind (122.1). Its zero value is no counters.
type counters [counterKindCount]int

// kinds returns the kinds of counters there is at least one of, which proliferating adds one more of (701.34a).
func (c *counters) kinds() []CounterKind {
	var kinds []CounterKind
	for kind, n := range c {
		if n > 0 {
			kinds = append(kinds, CounterKind(kind))
		}
	}
	return kinds
}

// Counters returns the number of counters of the kind on the object (122.1); an object that has ceased to exist keeps what it last had.
// It returns 0 for an ID no object has had.
func (g *Game) Counters(id ObjectID, kind CounterKind) int {
	if !g.known(id) {
		return 0
	}
	return g.objects[id].counters[kind]
}

// PoisonCounters returns the number of poison counters the player has (122.1f); 0 for an ID no player has.
func (g *Game) PoisonCounters(p PlayerID) int {
	if !g.isPlayer(p) {
		return 0
	}
	return g.players[p].counters[CounterKindPoison]
}

// addCounters puts n counters of the kind on the object (122.6), or removes -n of them for a negative n; every change to an object's counters goes through it.
func (g *Game) addCounters(id ObjectID, kind CounterKind, n int) { g.objects[id].counters[kind] += n }

// addPlayerCounters gives the player n counters of the kind (122.6); every change to a player's counters goes through it.
func (g *Game) addPlayerCounters(p PlayerID, kind CounterKind, n int) {
	g.players[p].counters[kind] += n
}
