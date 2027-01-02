package model

// RemembersEarlierUses reports whether what the ability does depends on what that ability of its object has done earlier.
func (a TriggeredAbility) RemembersEarlierUses() bool { return a.sample.remembersEarlierUses() }

func (e Effect) remembersEarlierUses() bool {
	return e.once != nil || e.announcement.Limit != ModeLimitNone || e.counting != nil
}
