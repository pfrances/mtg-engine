package world

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// What the continuous effects ask of the State, besides what the layers and the rules in force ask of it too.

// Exists reports whether the ID is that of an object that still exists (400.7).
func (w *State) Exists(id model.ObjectID) bool { return w.Objects.Exists(id) }

// IsPermanent reports whether the object is on the battlefield.
func (w *State) IsPermanent(id model.ObjectID) bool { return w.Objects.Permanent(id) != nil }

// IDs returns the number every ID an object has had is below.
func (w *State) IDs() model.ObjectID { return w.Objects.IDs() }

// TurnNumber returns the number of the turn.
func (w *State) TurnNumber() int { return w.Turn.Number() }

// BattlefieldLayers returns the characteristics of the permanents after the continuous effects that apply to them, to be read only (613.1).
func (w *State) BattlefieldLayers() []layers.Row { return w.Layers.BattlefieldLayers(w) }

// Tick returns a new timestamp (613.7).
func (w *State) Tick() cardtext.Timestamp { return w.Layers.Tick() }

// LayersChanged tells the layers that what they read changed.
func (w *State) LayersChanged() { w.Layers.Changed() }

// Begin starts a single event (704.3): every event recorded until the matching [State.End] is part of one batch.
func (w *State) Begin() { w.Batch.Begin() }

// NoteGrant notes the triggered abilities the parts of an effect have the card in exile gain ([objects.Table.NoteGrant]).
func (w *State) NoteGrant(id model.ObjectID, parts *cardtext.Parts) { w.Objects.NoteGrant(id, parts) }
