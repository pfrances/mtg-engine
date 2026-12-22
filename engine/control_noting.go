package engine

import (
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
)

// Who controls a permanent changes as the control effects do (110.2, 613.1b). The permanents note it as the game settles:
// whoever hasn't controlled one continuously since their most recent turn began has a summoning sick creature (302.6).

// controlLayers is what noting the changes of control asks the layers of control (613.1b).
type controlLayers interface {
	ControlChanged() bool // whether an effect changes the control of anything
	RecomputeControl(what string)
	BattlefieldLayers() []layers.Row // read only
	GivenWhilePhasedOut(id ObjectID) (PlayerID, bool)
}

// controlNoted is what noting the changes of control asks of the objects, and notes on a permanent that changes controllers.
type controlNoted interface {
	IsPermanent(id ObjectID) bool // on the battlefield
	IsPhasedOut(id ObjectID) bool
	RawController(id ObjectID) PlayerID // the one it entered under, which no effect has changed
	SetEnteredTurn(id ObjectID, turn int)
}

// controlTurn is the turn that control changes in (302.6).
type controlTurn interface {
	Number() int
}

// controlChecks is what noting the changes of control asks of the game's checks.
type controlChecks interface {
	RecomputesControlChanges() bool // whether this read of the fast path is one [Checks.RecomputeEvery] samples
}

// controlNoting is what noting the changes of control asks in all.
type controlNoting interface {
	controlLayers
	controlNoted
	controlTurn
	controlChecks
}

// permanentsWriter is what the permanents write their state in, for the game's fingerprint.
type permanentsWriter interface {
	Num(n int)
	Line(part string)
}

// copyInto returns a copy of the permanents that shares with them no memory changed in place, made in what into holds where it is large enough.
func (pm *permanents) copyInto(into permanents) permanents {
	c := *pm
	c.controlledByEffects = refill(into.controlledByEffects, pm.controlledByEffects)
	return c
}

// fingerprintControl writes the control the permanents noted.
func (pm *permanents) fingerprintControl(w permanentsWriter) {
	w.Line("controlledByEffects")
	for _, c := range pm.controlledByEffects {
		w.Num(int(c.ID()))
		w.Num(int(c.By()))
	}
}

// noteControlChanges notes each permanent that came under the control of a player other than the one who controlled it as they were last noted, and returns each of them once,
// with that player. It has come under its new controller's control this turn, so they haven't controlled it continuously since their most recent turn began (302.6).
// A phased-out permanent that would phase in under another player than before is returned too, as the player it would phase in under may have left the game (800.4c, 702.26n),
// though it is no permanent for 302.6 (702.26b).
//
// What it compares with is [permanents.controlledByEffects]; the controller a permanent entered under, which no effect has changed and only its leaving the battlefield does,
// is the raw one. It does nothing while no effect changes a controller, and none did.
func (pm *permanents) noteControlChanges(g controlNoting) []objects.Controlled {
	control := g.ControlChanged()
	if !control && len(pm.controlledByEffects) == 0 {
		if g.RecomputesControlChanges() {
			g.RecomputeControl("the control changes not looked for")
		}
		return nil
	}
	var now []objects.Controlled // a slice of its own: the list stored is still read, below, once this one is built
	if control {
		for _, r := range g.BattlefieldLayers() {
			if r.State.Controller != g.RawController(r.ID) {
				now = append(now, objects.ControlledOf(r.ID, r.State.Controller))
			}
		}
	}
	// by returns who controlled the permanent as of the list, who raw says if it isn't one.
	by := func(list []objects.Controlled, id ObjectID) PlayerID {
		if i := slices.IndexFunc(list, func(c objects.Controlled) bool { return c.ID() == id }); i >= 0 {
			return list[i].By()
		}
		return g.RawController(id)
	}
	for _, c := range pm.controlledByEffects {
		if g.IsPhasedOut(c.ID()) {
			if by, ok := g.GivenWhilePhasedOut(c.ID()); ok {
				now = append(now, objects.ControlledOf(c.ID(), by)) // 702.26d: phasing in under the effect that gives it is no change of control
			}
		}
	}
	var changed []objects.Controlled
	for _, c := range slices.Concat(pm.controlledByEffects, now) {
		if slices.ContainsFunc(changed, func(d objects.Controlled) bool { return d.ID() == c.ID() }) || !g.IsPermanent(c.ID()) && !g.IsPhasedOut(c.ID()) {
			continue
		}
		if was, is := by(pm.controlledByEffects, c.ID()), by(now, c.ID()); was != is {
			changed = append(changed, objects.ControlledOf(c.ID(), was))
			if g.IsPermanent(c.ID()) {
				g.SetEnteredTurn(c.ID(), g.Number()) // 302.6
			}
		}
	}
	pm.controlledByEffects = now
	return changed
}
