package permanents

import (
	"slices"

	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// Who controls a permanent changes as the control effects do (110.2, 613.1b). The permanents note it as the game settles:
// whoever hasn't controlled one continuously since their most recent turn began has a summoning sick creature (302.6).

// writer is what the permanents write their state in, for the game's fingerprint.
type writer interface {
	Num(n int)
	Line(part string)
	LineOf(part string, index int)
	// Object writes the object as it was.
	Object(o *model.Object)
}

// CopyInto returns a copy of the permanents that shares with them no memory changed in place, made in what into holds where it is large enough.
func (pm *Permanents) CopyInto(into Permanents) Permanents {
	c := *pm
	into.controlledByEffects = append(into.controlledByEffects[:0], pm.controlledByEffects...)
	c.controlledByEffects = into.controlledByEffects
	into.entries = append(into.entries[:0], pm.entries...)
	c.entries = into.entries
	into.departures = append(into.departures[:0], pm.departures...)
	c.departures = into.departures
	return c
}

// Fingerprint writes the control the permanents noted and those that entered or left the battlefield this turn.
func (pm *Permanents) Fingerprint(w writer) {
	w.Line("controlledByEffects")
	for _, c := range pm.controlledByEffects {
		w.Num(int(c.ID()))
		w.Num(int(c.By()))
	}
	for i := range pm.entries {
		w.LineOf("entries", i)
		w.Object(&pm.entries[i].as)
	}
	for i := range pm.departures {
		w.LineOf("departures", i)
		w.Object(&pm.departures[i].as)
	}
}

// NoteControlChanges notes each permanent that came under the control of a player other than the one who controlled it as they were last noted, and returns each of them once,
// with that player. It has come under its new controller's control this turn, so they haven't controlled it continuously since their most recent turn began (302.6).
// A phased-out permanent that would phase in under another player than before is returned too, as the player it would phase in under may have left the game (800.4c, 702.26n),
// though it is no permanent for 302.6 (702.26b).
//
// What it compares with is [Permanents.controlledByEffects]; the controller a permanent entered under, which no effect changes, is the raw one: only its exile
// as it would change to the control of a player who left changes it (800.4b). It does nothing while no effect changes a controller, and none did.
func (pm *Permanents) NoteControlChanges(w *world.State) []objects.Controlled {
	control := w.Layers.Summary(w).Control
	if !control && len(pm.controlledByEffects) == 0 {
		if w.Checks.Sampled(&w.Checks.ControlChanges) {
			w.Layers.RecomputeControl(w, "the control changes not looked for")
		}
		return nil
	}
	var now []objects.Controlled // a slice of its own: the list stored is still read, below, once this one is built
	if control {
		for _, r := range w.Layers.BattlefieldLayers(w) {
			if r.State.Controller != w.Objects.Object(r.ID).Controller {
				now = append(now, objects.ControlledOf(r.ID, r.State.Controller))
			}
		}
	}
	// by returns who controlled the permanent as of the list, who raw says if it isn't one.
	by := func(list []objects.Controlled, id model.ObjectID) model.PlayerID {
		if i := slices.IndexFunc(list, func(c objects.Controlled) bool { return c.ID() == id }); i >= 0 {
			return list[i].By()
		}
		return w.Objects.Object(id).Controller
	}
	for _, c := range pm.controlledByEffects {
		if w.Objects.IsPhasedOut(c.ID()) {
			if by, ok := w.Layers.GivenWhilePhasedOut(w, c.ID()); ok {
				now = append(now, objects.ControlledOf(c.ID(), by)) // 702.26d: phasing in under the effect that gives it is no change of control
			}
		}
	}
	var changed []objects.Controlled
	for _, c := range slices.Concat(pm.controlledByEffects, now) {
		if slices.ContainsFunc(changed, func(d objects.Controlled) bool { return d.ID() == c.ID() }) || w.Objects.Permanent(c.ID()) == nil && !w.Objects.IsPhasedOut(c.ID()) {
			continue
		}
		if was, is := by(pm.controlledByEffects, c.ID()), by(now, c.ID()); was != is {
			changed = append(changed, objects.ControlledOf(c.ID(), was))
			if w.Objects.Permanent(c.ID()) != nil {
				w.Objects.SetControlledSinceTurn(c.ID(), w.Turn.Number()) // 302.6
			}
		}
	}
	pm.controlledByEffects = now
	return changed
}
