package world

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

// What the layers ask of the State.

// Battlefield returns the permanents, in the order they entered the battlefield.
func (w *State) Battlefield() []model.ObjectID { return w.Objects.Battlefield() }

// PhasedOut returns the permanents that are phased out (702.26).
func (w *State) PhasedOut() []model.ObjectID { return w.Objects.PhasedOut() }

// Emblems returns the emblems, in the order they were put into the command zone, where their abilities function (114.4).
func (w *State) Emblems() []model.ObjectID { return w.Objects.Emblems() }

// CommandZone returns the cards the player owns in the command zone (408.1).
func (w *State) CommandZone(p model.PlayerID) []model.ObjectID { return w.Objects.CommandZone(p) }

// Count returns the number of players, those who left included.
func (w *State) Count() model.PlayerID { return w.Players.Count() }

// Graveyard returns the cards in the player's graveyard (404).
func (w *State) Graveyard(p model.PlayerID) []model.ObjectID { return w.Objects.Graveyard(p) }

// Layered returns what the layers read of the object, to be read only.
func (w *State) Layered(id model.ObjectID) *layers.Object { return &w.Objects.Object(id).Object }

// Owner returns the owner of the object (108.3).
func (w *State) Owner(id model.ObjectID) model.PlayerID { return w.Objects.Owner(id) }

// EffectCount returns the number of the continuous effects of resolutions.
func (w *State) EffectCount() int { return w.Effects.Count() }

// Effect returns the effect of the index, to be read only.
func (w *State) Effect(i int) *layers.Effect { return w.Effects.Layered(i) }

// InGame reports whether the player is in the game (800.4).
func (w *State) InGame(p model.PlayerID) bool { return w.Players.InGame(p) }

// Sampling returns how often the layers compute again what they read from a cache, and who they tell of a difference.
func (w *State) Sampling() (every int, report func(err error)) {
	return w.Checks.RecomputeEvery, w.Checks.Report
}

// ObjectIn returns the object as a card sees it with the characteristics and in the state.
func (w *State) ObjectIn(id model.ObjectID, c *layers.Characteristics, st layers.ObjectState) model.Object {
	return w.Objects.ObjectIn(id, c, st)
}

// Indicates reports whether the filter matches the object with the characteristics and in the state, as the view reads it.
func (w *State) Indicates(filter func(v model.View, o model.Object) bool, v model.View, id model.ObjectID, c *layers.Characteristics, st layers.ObjectState) bool {
	return w.Objects.Indicates(filter, v, id, c, st)
}

// ViewOfTable returns the game as the source sees it over the table the layers have made so far (613.8a).
func (w *State) ViewOfTable(into model.View, source model.ObjectID, you model.PlayerID, table []layers.Row) model.View {
	return w.viewer.ViewOfTable(into, source, you, table)
}
