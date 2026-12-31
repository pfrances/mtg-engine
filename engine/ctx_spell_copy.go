package engine

import (
	"mtg-engine/engine/internal/targeting"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/model"
)

// CopySpell puts a copy of the spell on the stack under your control (707.10), with what was chosen as it was cast, its targets becoming the copy's (115.1).
func (r *resolution) CopySpell(id model.ObjectID) model.ObjectID {
	return r.copySpell(id, false)
}

// CopySpellWithNewTargets copies the spell as [resolution.CopySpell] does, and you may choose new targets for the copy (707.10c).
func (r *resolution) CopySpellWithNewTargets(id model.ObjectID) model.ObjectID {
	return r.copySpell(id, true)
}

func (r *resolution) copySpell(id model.ObjectID, newTargets bool) model.ObjectID {
	// TODO(#125, 707.10b): an ability on the stack is not copied.
	if r.over || !r.g.world.Players.InGame(r.you) || !r.g.world.Objects.Known(id) || r.g.world.Objects.IsAbility(id) || r.g.world.Objects.Object(id).Zone != model.ZoneStack {
		return 0
	}
	made := zonechange.CopySpell(&r.g.world, (*asks)(r.g), id, r.you, r.g.world.Objects.Object(id).CopiedCast())
	if newTargets {
		targeting.ChooseNewTargets(&r.g.world, (*asks)(r.g), made, r.you)
	}
	targeting.RecordTargeted(&r.g.world, (*asks)(r.g), made)
	return made
}
