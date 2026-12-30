package layers

import "mtg-engine/model"

// board is what the layers ask of the objects of the game.
type board interface {
	// Battlefield lists the permanents in the order they entered the battlefield, and PhasedOut the phased-out ones (702.26b).
	Battlefield() []model.ObjectID
	PhasedOut() []model.ObjectID
	Emblems() []model.ObjectID // in the order they were put into the command zone, where their abilities function (114.4)
	Graveyard(p model.PlayerID) []model.ObjectID
	Count() model.PlayerID             // of the players, from 0, those who left included, whose graveyards are empty
	Layered(id model.ObjectID) *Object // read only
	Owner(id model.ObjectID) model.PlayerID
	// ObjectIn returns the object as a card sees it, with the characteristics, in the state.
	ObjectIn(id model.ObjectID, c *Characteristics, st ObjectState) model.Object
	// Indicates reports whether the filter, which reads the game as v sees it, matches that object. It pays for itself: a card's object is large, and handed back
	// by ObjectIn and then to the filter it is copied once more, which made whole games 4 to 7% slower than before the layers were a type (BenchmarkGame).
	Indicates(filter func(v model.View, o model.Object) bool, v model.View, id model.ObjectID, c *Characteristics, st ObjectState) bool
}

// resolutions is what the layers ask of the continuous effects the resolutions of the game created, which are in the order they were created,
// their timestamp order (613.7b).
type resolutions interface {
	EffectCount() int
	Effect(i int) *Effect // read only
}

// copiedGame is what reading the copiable values of an object asks.
type copiedGame interface {
	board
	resolutions
}

// seats is what the layers ask of the players.
type seats interface {
	InGame(p model.PlayerID) bool
}

// views is what the layers ask of the game as a card's text sees it.
type views interface {
	// ViewOfTable returns the game as the source sees it for the player while the layers apply to the table: its objects are as the layers have made them so far,
	// read in place (613.8a). It fills again the view it returned before, if it is given one, rather than make another.
	ViewOfTable(v model.View, source model.ObjectID, you model.PlayerID, table []Row) model.View
}

// checks is what the layers ask of the game's checks.
type checks interface {
	// Sampling returns how often a read is checked (engine's Checks.RecomputeEvery) and what is told of a difference (Checks.Report).
	Sampling() (every int, report func(err error))
}

// summaryGame is what deducing and keeping the summary of a game asks.
type summaryGame interface {
	board
	resolutions
	checks
}

// tableGame is what computing a table asks.
type tableGame interface {
	board
	resolutions
	seats
	views
}

// fingerprintWriter is what the layers write their state in for the game's fingerprint.
type fingerprintWriter interface {
	Num(n int)
}

// game is what the layers read of a game (613.1).
type game interface {
	board
	resolutions
	seats
	views
	checks
}
