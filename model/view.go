package model

// Object is what an object is (109.3) and who controls it (108.4), as a [View] sees it.
type Object struct {
	Characteristics

	ID         ObjectID
	Controller PlayerID
}

// View is the game as an ability sees it: from its source (113.7), for its controller (109.5). It changes nothing.
type View interface {
	// You returns the controller of the ability or spell, whom its text calls "you" (109.5).
	You() PlayerID
	// Source returns the source of the ability (113.7), or the spell itself, which may have ceased to exist.
	Source() ObjectID
	// Object returns the object as it is, or as it last was if it has ceased to exist (608.2h).
	Object(id ObjectID) Object
	// Opponents returns your opponents still in the game, in turn order (102.3).
	Opponents() []PlayerID
	// PoisonCounters returns the number of poison counters the player has (122.1f).
	PoisonCounters(p PlayerID) int
}

// Ctx is what a spell or ability resolving does the game's actions through (608.2), the only way a card changes the game.
// Every choice made during the resolution is made through it.
type Ctx interface {
	View

	// Event returns the event a triggered ability triggered on (603.2); nil for a spell.
	Event() Event
	// X returns the value announced for X (107.3a).
	X() int
	// Target returns the target of the index, in the order of the target specs (115.1).
	Target(i int) Target
	// Legal reports whether the target of the index was still legal as the resolution began (608.2b); with a single target, it always was.
	Legal(i int) bool

	// Draw has the player draw n cards (121.1).
	Draw(p PlayerID, n int)
	// Exile exiles the object (406.2).
	Exile(id ObjectID)
	// GainLife has the player gain n life (119.3).
	GainLife(p PlayerID, n int)
	// GetCounters has the player get n counters of the kind (122.1).
	GetCounters(p PlayerID, kind CounterKind, n int)
	// LoseLife has the player lose n life (119.3).
	LoseLife(p PlayerID, n int)
	// Proliferate has you proliferate (701.34a).
	Proliferate()
	// ReturnToHand returns the object to its owner's hand.
	ReturnToHand(id ObjectID)
}
