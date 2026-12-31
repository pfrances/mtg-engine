package cards

import "mtg-engine/model"

// wouldDie reports whether the move is of a permanent that would die: from the battlefield to a graveyard (700.4).
func wouldDie(m model.ProposedZoneChange) bool {
	return m.From == model.ZoneBattlefield && m.To == model.ZoneGraveyard
}
