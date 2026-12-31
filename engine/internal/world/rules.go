package world

import (
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// What the questions about the rules in force ask of the State, besides its derived reads and what the layers ask of it too.

// StoredCount returns how many effects of resolutions are stored (611.2), and StoredEffect what the one at the index changes of the rules, if anything.
func (w *State) StoredCount() int                        { return w.Effects.Count() }
func (w *State) StoredEffect(i int) (rules.Effect, bool) { return w.Effects.RulesEffect(i) }

// Timestamp returns the timestamp of the object (613.7).
func (w *State) Timestamp(id model.ObjectID) cardtext.Timestamp {
	return w.Objects.Object(id).Timestamp
}

// Zone returns the zone the object is in, which no layer changes: reading it computes no characteristics.
func (w *State) Zone(id model.ObjectID) model.Zone { return w.Objects.Object(id).Zone }

// View returns the game as the source sees it for the player.
func (w *State) View(source model.ObjectID, you model.PlayerID) model.View {
	return w.viewer.View(source, you)
}
