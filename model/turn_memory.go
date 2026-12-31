package model

// RemembersThisTurn reports whether what the ability does depends on what that ability of its object has done earlier in the turn.
func (a TriggeredAbility) RemembersThisTurn() bool { return a.sample.remembersThisTurn() }

func (e Effect) remembersThisTurn() bool {
	return e.once != nil || e.announcement.NotChosenThisTurn || e.counting != nil
}
