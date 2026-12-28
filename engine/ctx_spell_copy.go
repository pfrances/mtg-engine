package engine

import (
	"mtg-engine/engine/internal/targeting"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/model"
)

// CopySpell puts a copy of the spell on the stack under your control (707.10), with what was chosen as it was cast, its targets becoming the copy's (115.1).
func (r *resolution) CopySpell(id model.ObjectID) model.ObjectID {
	// TODO(#125, 707.10b): an ability on the stack is not copied.
	if r.over || !r.g.players.InGame(r.you) || !r.g.objects.Known(id) || r.g.objects.IsAbility(id) || r.g.objects.Object(id).Zone != model.ZoneStack {
		return 0
	}
	made := zonechange.CopySpell((*zoneChangesPort)(r.g), id, r.you, r.g.objects.Object(id).CopiedCast())
	targeting.RecordTargeted((*targetingPort)(r.g), made)
	return made
}
