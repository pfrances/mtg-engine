package model

// Duration is how long a continuous effect created by a resolving spell or ability lasts (611.2a): until a point, and for as long as a condition holds if it has one (611.2b).
// "Your" in a point is the controller of what resolves.
type Duration struct {
	Point DurationPoint
	// Player is the player whose turn DurationPointThatPlayersNextTurn says ([UntilNextTurnOf]).
	Player PlayerID
	// Condition is what "for as long as" says (611.2b): the effect applies only while it holds, which is asked as the source and the controller of the ability that resolves see the game,
	// and ends the moment it doesn't, for good. If it is false as the effect would begin, the effect begins only once it holds, later in the same resolution, and does nothing otherwise. nil for none.
	Condition func(v View) bool
	// Next reports whether the effect is for the next occurrence only of what its rules are about, and ends once that occurrence has used it, if its point doesn't end it first:
	//   - the next spell its cost effect applies to ("the next spell you cast this turn costs {1} less", 611.2f);
	//   - the next untap step in which it keeps a permanent from untapping, for a [DoesntUntap] about [TheseObjects], for each permanent apart. That step is the untap step of whoever controls
	//     the permanent then ("their controller's next untap step"), which uses the effect up for that player's permanents alone. A [DoesntUntap] with InYourUntapStep is "your next untap step"
	//     (exert, 701.43a): that of the effect's "you", which uses it up for all its permanents, whoever controls them (701.43b). It isn't "that player's" (Sleep), which fixes another
	//     player as the effect begins, which no Next effect can say yet.
	//
	// An occurrence that is skipped doesn't use it (614.10a). Its rules are the kinds the engine uses up, and it has no Mods or Replacements.
	Next bool
}

// DurationPoint is the point of the game a [Duration] ends an effect at, if its condition doesn't end it first.
type DurationPoint int

const (
	// DurationPointEndOfTurn is "this turn": the cleanup step (514.2).
	DurationPointEndOfTurn DurationPoint = iota + 1
	// DurationPointYourNextTurn is "Until your next turn": as that turn begins, or when it would have begun if you have left the game (800.4m).
	DurationPointYourNextTurn
	// DurationPointEndOfYourNextTurn is "Until the end of your next turn".
	DurationPointEndOfYourNextTurn
	// DurationPointEndOfGame is no point at all: an effect about given objects lasts, and applies to nothing once they have all ceased to exist (400.7), which is
	// "for as long as it remains exiled"; it is dropped then. One with a condition ends when it doesn't hold.
	DurationPointEndOfGame
	// DurationPointYourNextEndStep is "until your next end step": as that step begins (500.4), or when your turn would have begun if you have left the game (800.4m).
	DurationPointYourNextEndStep
	// DurationPointThatPlayersNextTurn is "Until that player's next turn", as DurationPointYourNextTurn for the player the Duration names.
	DurationPointThatPlayersNextTurn
)

var (
	// UntilEndOfTurn is "this turn".
	UntilEndOfTurn = Duration{Point: DurationPointEndOfTurn} //nolint:gochecknoglobals // a value of a struct type, which Go can't declare const; read-only
	// UntilYourNextTurn is "Until your next turn".
	UntilYourNextTurn = Duration{Point: DurationPointYourNextTurn} //nolint:gochecknoglobals // a value of a struct type, which Go can't declare const; read-only
	// UntilEndOfYourNextTurn is "Until the end of your next turn".
	UntilEndOfYourNextTurn = Duration{Point: DurationPointEndOfYourNextTurn} //nolint:gochecknoglobals // a value of a struct type, which Go can't declare const; read-only
	// UntilYourNextEndStep is "until your next end step".
	UntilYourNextEndStep = Duration{Point: DurationPointYourNextEndStep} //nolint:gochecknoglobals // a value of a struct type, which Go can't declare const; read-only
	// UntilEndOfGame is the duration of an effect that is about [TheseObjects], which no longer applies to anything once they have all changed zones: "for as long as it remains exiled".
	// An effect whose objects have all ceased to exist is dropped, as it can no longer apply to anything (400.7).
	UntilEndOfGame = Duration{Point: DurationPointEndOfGame} //nolint:gochecknoglobals // a value of a struct type, which Go can't declare const; read-only
)

// UntilNextTurnOf is "Until that player's next turn", p being that player.
func UntilNextTurnOf(p PlayerID) Duration {
	return Duration{Point: DurationPointThatPlayersNextTurn, Player: p}
}

// Next returns the duration of an effect for the next occurrence only of what it is about, within d: Next(UntilEndOfTurn) is "the next ... this turn".
func Next(d Duration) Duration {
	d.Next = true
	return d
}

// ForAsLongAs is "for as long as [condition]" (611.2b): see [Duration].Condition.
func ForAsLongAs(condition func(v View) bool) Duration {
	return Duration{Point: DurationPointEndOfGame, Condition: condition}
}
