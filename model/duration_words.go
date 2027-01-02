package model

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
	// DurationPointEndOfThatPlayersNextTurn is "until the end of that player's next turn", as DurationPointEndOfYourNextTurn for the player the Duration names.
	DurationPointEndOfThatPlayersNextTurn
)
