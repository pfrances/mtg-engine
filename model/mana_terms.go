package model

// ManaTerms are what mana carries besides its type (106.6). Its zero value is none: the mana empties from its pool as a step or phase ends (500.5).
type ManaTerms struct {
	// UntilEndOfTurn is "until end of turn, you don't lose this mana as steps and phases end": it stays until the cleanup step ends it (514.2).
	UntilEndOfTurn bool
}

// IsZero reports whether there are none.
func (t ManaTerms) IsZero() bool { return !t.UntilEndOfTurn }
