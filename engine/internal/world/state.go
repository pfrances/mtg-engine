// Package world keeps the state of a game that no mechanic owns, and that the packages below it must read to tell what an object is: a mechanic takes the [State]
// for each read and write of it, and declares an Asks of its own for what it asks of the others. The packages below, which never import this one,
// ask for what they read through interfaces of their own, which a *State satisfies.
//
// A field enters State only if it is state of the game that no mechanic owns, or if a package below must read it to tell what an object is: that several mechanics read it
// is no reason (docs/adr/0002-shared-state-below-the-mechanics.md).
package world

import (
	"mtg-engine/engine/internal/continuous"
	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/players"
	"mtg-engine/engine/internal/turn"
	"mtg-engine/model"
)

// viewer is what a State asks of the cards' code, which sits above every mechanic: the only link upward the State keeps.
type viewer interface {
	// View returns the game as the source sees it for the player.
	View(source model.ObjectID, you model.PlayerID) model.View
	// ViewOfTable returns the game as the source sees it for the player, over the table of the objects the layers have made so far (613.8a),
	// made in what into holds if it is one the method returned before.
	ViewOfTable(into model.View, source model.ObjectID, you model.PlayerID, table []layers.Row) model.View
}

// State is the state of a game that its mechanics share.
type State struct {
	Objects objects.Table
	Players players.Players
	Turn    turn.Turn
	// Layers are the layers (613): the clock of the timestamp order, and what was deduced of the game.
	Layers layers.Layers
	// Effects are the continuous effects resolutions create (611.2).
	Effects continuous.Effects
	// Batch is what happens at once (603.2), after which the game settles.
	Batch eventbatch.Batch
	// Checks is what the fast paths of the game read of its checks.
	Checks Checks

	viewer viewer
}

// Bind has the State ask v for the cards' views: whoever makes a State or a copy of one binds it before anything reads it.
func (w *State) Bind(v viewer) { w.viewer = v }

// CopyInto returns a copy of the state that shares with it no memory changed in place, made in what into holds where it is large enough.
// The copy is bound to no viewer ([State.Bind]).
func (w *State) CopyInto(into State) State {
	return State{
		Objects: w.Objects.CopyInto(into.Objects),
		Players: w.Players.CopyInto(into.Players),
		Turn:    w.Turn.CopyInto(into.Turn),
		Layers:  w.Layers,
		Effects: w.Effects.CopyInto(into.Effects),
		Batch:   w.Batch.CopyInto(into.Batch),
		Checks:  w.Checks,
	}
}

// Characteristics returns the characteristics the object has, after the continuous effects that apply to it (613.1).
func (w *State) Characteristics(id model.ObjectID) layers.Characteristics {
	return w.Layers.Characteristics(w, id)
}

// CharacteristicsIn returns the characteristics the object would have in the state.
func (w *State) CharacteristicsIn(id model.ObjectID, st layers.ObjectState) layers.Characteristics {
	return w.Layers.CharacteristicsIn(w, id, st)
}

// Name returns the name of the object (201), or "" for one the game never had.
func (w *State) Name(id model.ObjectID) string {
	if !w.Objects.Known(id) {
		return ""
	}
	return w.Characteristics(id).Name
}

// Controller returns the controller of the object, which layer 2 may have changed (613.1b).
func (w *State) Controller(id model.ObjectID) model.PlayerID { return w.Layers.Controller(w, id) }

// HasKeyword reports whether the object has the keyword ability (702.1).
func (w *State) HasKeyword(id model.ObjectID, k model.Keyword) bool {
	return w.Layers.HasKeyword(w, id, k)
}

// CanActAtSorcerySpeed reports whether it is a main phase of player p's turn and the stack is empty (117.1a, 307.1).
func (w *State) CanActAtSorcerySpeed(p model.PlayerID) bool {
	return p == w.Turn.Active() && w.Turn.Step().IsMain() && w.Objects.StackEmpty()
}

// Object returns the object as a card sees it, with the characteristics and the controller it has.
func (w *State) Object(id model.ObjectID) model.Object {
	return w.ObjectWith(id, w.Characteristics(id))
}

// ObjectWith returns the object as a card sees it, with those characteristics, its own or those the layers have made so far (613.1), and the controller it has.
func (w *State) ObjectWith(id model.ObjectID, c layers.Characteristics) model.Object {
	st := w.Objects.Object(id).ObjectState
	st.Controller = w.Controller(id)
	return w.Objects.ObjectIn(id, &c, st)
}

// Record adds the event to the batch of what happens now (603.2), which closes at once unless more is to come (eventbatch.Batch.Record).
func (w *State) Record(e model.Event, g eventbatch.Closing) { w.Batch.Record(w, g, e) }

// End ends what happens at once, which the batch closes on once the outermost ends (eventbatch.Batch.End).
func (w *State) End(g eventbatch.Closing) { w.Batch.End(w, g) }

// Changes returns how many changes there have been to what the layers read, by which the batch tells whether something is left to settle.
func (w *State) Changes() int { return w.Layers.Changes() }
