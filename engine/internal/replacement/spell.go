package replacement

import "mtg-engine/model"

// ForSpell returns the replacement effects that come with a spell as it is cast, which apply to it for as long as it is that object (614.1a),
// given those of the alternative cost paid for it ([model.AlternativeCost.Replaces]), whether the permission it is cast through exiles it instead,
// what has that permission and the spell's controller: Kess's "If a spell cast this way would be put into a graveyard, exile it instead",
// however it leaves the stack, countered too (701.6a).
// Their source is what has the permission, not the spell, so they don't watch their source ([model.Replacement].This): they come with the spell, as the object's own do.
func ForSpell(cost []model.Replacement[model.ProposedZoneChange], exileInstead bool, source model.ObjectID, you model.PlayerID) []Of[model.ProposedZoneChange] {
	var rs []Of[model.ProposedZoneChange]
	for _, r := range cost {
		rs = append(rs, Of[model.ProposedZoneChange]{Replacement: r, Source: source, You: you})
	}
	if exileInstead {
		exile := model.Replacement[model.ProposedZoneChange]{
			Text:    "If a spell cast this way would be put into a graveyard, exile it instead.",
			Applies: func(_ model.View, m model.ProposedZoneChange) bool { return m.To == model.ZoneGraveyard },
			Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
				m.To = model.ZoneExile
				return m
			},
		}
		rs = append(rs, Of[model.ProposedZoneChange]{Replacement: exile, Source: source, You: you})
	}
	return rs
}
