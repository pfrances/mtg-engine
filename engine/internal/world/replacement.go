package world

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// What the replacement of an event asks of the State, besides its derived reads and what the layers and the rules in force ask of it too.

// KeptBefore returns the battlefield as it was before the event of the batch happening now (614.4), nil if the batch keeps none.
func (w *State) KeptBefore() *replacement.Before { return w.Batch.KeptBefore() }

// KeepBefore has the batch keep it, for its later events.
func (w *State) KeepBefore(b *replacement.Before) { w.Batch.KeepBefore(b) }

// BattlefieldAndGraveyards returns the permanents, then the cards in graveyards, in one slice of their own, and how many of them are permanents.
func (w *State) BattlefieldAndGraveyards() (ids []model.ObjectID, onBattlefield int) {
	return w.Objects.BattlefieldAndGraveyards()
}

// AppendResolutions appends the replacement effects of the effects resolutions created (611.2), in the order of the effects.
func (w *State) AppendResolutions(rs []replacement.Scoped) []replacement.Scoped {
	return w.Effects.AppendReplacements(rs)
}

// ObjectState returns the state the object is in, without what the layers give it.
func (w *State) ObjectState(id model.ObjectID) layers.ObjectState {
	return w.Objects.Object(id).ObjectState
}

// WatchesItselfIn reports whether the face the object has in the form has a replacement effect that watches its own events.
func (w *State) WatchesItselfIn(id model.ObjectID, form model.Form) bool {
	return w.Layers.Copiable(w, id, form).WatchesItself
}

// CastReplacements returns the replacement effects the object has as the spell it was cast as (614.1a).
func (w *State) CastReplacements(id model.ObjectID) []replacement.Of[model.ProposedZoneChange] {
	return w.Objects.Object(id).Cast().Replacements
}

// IsCommander reports whether the object is a commander (903.3).
func (w *State) IsCommander(id model.ObjectID) bool { return w.Objects.IsCommander(id) }

// CountersOn returns the counters on the object (122.1).
func (w *State) CountersOn(id model.ObjectID) model.Counters { return w.Objects.Object(id).Counters }

// Active returns the active player (102.1).
func (w *State) Active() model.PlayerID { return w.Turn.Active() }

// NextInGame returns the next player in turn order after p who is still in the game.
func (w *State) NextInGame(p model.PlayerID) model.PlayerID { return w.Players.NextInGame(p) }

// APNAPRank returns where p comes in APNAP order (101.4), the active player being active.
func (w *State) APNAPRank(active, p model.PlayerID) int { return w.Players.APNAPRank(active, p) }

// HasEffect reports whether the effect of a resolution hasn't ended.
func (w *State) HasEffect(id cardtext.EffectID) bool {
	_, ok := w.Effects.Index(id)
	return ok
}

// ShieldLeft returns what is left of the shield of the effect (615.7), 0 if it is no shield or has ended.
func (w *State) ShieldLeft(from cardtext.EffectID) int { return w.Effects.ShieldLeft(from) }
