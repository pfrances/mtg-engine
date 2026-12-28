package model

// Chosen is what a permanent chose as it entered (607.2d, 614.12a), which its linked abilities read as its [Object.Chosen].
// The zero value is nothing chosen, which "the chosen" value of no ability matches (607.5a).
type Chosen struct {
	CreatureType string // a creature type (205.3m); "" for none
	Color        Color  // one of the five colors (105.4); 0 for none
}

// ChooseCreatureTypeAsEnters returns "As [this permanent] enters, choose a creature type." (614.1c), a card's own ability, with its text:
// the player it would enter under the control of chooses before it enters (614.12a).
func ChooseCreatureTypeAsEnters(text string) Static {
	return itsOwn(0, Replacement[ProposedZoneChange]{
		Text:    text,
		Applies: func(_ View, m ProposedZoneChange) bool { return m.To == ZoneBattlefield },
		Modify: func(r Replacing, m ProposedZoneChange) ProposedZoneChange {
			m.Chosen.CreatureType = r.ChooseCreatureType(m.Controller)
			return m
		},
	})
}

// ChooseColorAsEnters is [ChooseCreatureTypeAsEnters] for "As [this permanent] enters, choose a color.".
func ChooseColorAsEnters(text string) Static {
	return itsOwn(0, Replacement[ProposedZoneChange]{
		Text:    text,
		Applies: func(_ View, m ProposedZoneChange) bool { return m.To == ZoneBattlefield },
		Modify: func(r Replacing, m ProposedZoneChange) ProposedZoneChange {
			m.Chosen.Color = r.ChooseColor(m.Controller)
			return m
		},
	})
}
