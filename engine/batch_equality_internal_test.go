package engine

import (
	"fmt"
	"slices"
	"testing"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

// TestBatchAndSettlingDoAsTheGameDid checks that each method of the batch and of settling does what the code of the game it replaces does, on each state of the corpus (#277).
// It goes with the old code.
func TestBatchAndSettlingDoAsTheGameDid(t *testing.T) {
	t.Parallel()

	for _, s := range mustCorpus(t) {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			for _, call := range slices.Concat(batchCalls(), settlingCalls()) {
				if diff := mustCompare(t, s, call.oldCode, call.newCode); diff != "" {
					t.Errorf("%s: the old and the new code differ on %s (-old +new):\n%s", s.name, call.name, diff)
				}
			}
		})
	}
}

// TestSettlingChecksTheSkippedControlChanges checks #248 on the new code: it has the checks compare the control changes it doesn't look for, as the old code does.
// It goes with the old code.
func TestSettlingChecksTheSkippedControlChanges(t *testing.T) {
	t.Parallel()

	g, told := gameUnderAMissedControlMagic(t)
	g.settling.noteControlChanges((*settlingPort)(g))
	if !told.recomputed() {
		t.Errorf("noting the control changes, as no control effect is counted, told %v, want the changes skipped told", told.all())
	}
}

// batchCall is one thing the batch or settling does, as the old code and as the new one do it.
type batchCall struct {
	name             string
	oldCode, newCode func(g *Game) any
}

// batchChanges are changes to a game, each made inside a batch that the old or the new code then closes.
func batchChanges() map[string]func(g *Game) {
	return map[string]func(g *Game){
		"nothing": func(*Game) {},
		"events": func(g *Game) {
			g.record(model.StepBegan{Step: StepUpkeep, Active: g.turn.Active()})
			g.record(model.Proliferated{Player: g.turn.Active()})
		},
		"every effect ending": endEveryEffect,
		"events, then every effect ending": func(g *Game) {
			g.record(model.Proliferated{Player: g.turn.Active()})
			endEveryEffect(g)
		},
		"the replacement effects read, with nothing happening": func(g *Game) { g.beforeEvent() },
		"what is no creature leaving, then every effect ending": func(g *Game) {
			for _, id := range slices.Clone(g.objects.battlefield) {
				if g.objects.permanent(id) != nil && !g.isCreature(id) {
					g.move(zoneMove{id: id, enters: layers.ObjectState{Zone: zoneGraveyard}})
				}
			}
			endEveryEffect(g)
		},
		"every permanent given to the next player": func(g *Game) {
			for _, id := range slices.Clone(g.objects.battlefield) {
				next := g.players.NextInGame(g.controller(id))
				Create(g, id, next, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{id}, Mods: []model.Mod{model.GainControl{}}})
			}
		},
		"every creature dying":                      killEveryCreature,
		"every permanent noted as a host that left": func(g *Game) { g.leftHosts = append(g.leftHosts, g.objects.battlefield...) },
		"the layers told":                           func(g *Game) { g.layersChanged() },
	}
}

// batchCalls are the calls of the batch compared on a state.
func batchCalls() []batchCall {
	calls := []batchCall{
		{
			name: "an event alone",
			oldCode: func(g *Game) any {
				g.record(model.StepBegan{Step: StepUpkeep, Active: g.turn.Active()})
				return nil
			},
			newCode: func(g *Game) any {
				g.eventBatch.record((*batchPort)(g), model.StepBegan{Step: StepUpkeep, Active: g.turn.Active()})
				return nil
			},
		},
		{
			name: "what is open closing",
			oldCode: func(g *Game) any {
				for g.simultaneousDepth > 0 {
					g.endSimultaneous()
				}
				return nil
			},
			newCode: func(g *Game) any {
				for g.simultaneousDepth > 0 {
					g.eventBatch.end((*batchPort)(g))
				}
				return nil
			},
		},
		{
			name: "an event while an act unwinds",
			oldCode: func(g *Game) any {
				g.driver.stopping = true
				defer func() { g.driver.stopping = false }()
				g.record(model.Proliferated{})
				return nil
			},
			newCode: func(g *Game) any {
				g.driver.stopping = true
				defer func() { g.driver.stopping = false }()
				g.eventBatch.record((*batchPort)(g), model.Proliferated{})
				return nil
			},
		},
		{
			name: "a host leaving",
			oldCode: func(g *Game) any {
				g.beginSimultaneous()
				g.leftHosts = append(g.leftHosts, g.objects.battlefield...)
				g.endSimultaneous()
				return nil
			},
			newCode: func(g *Game) any {
				g.eventBatch.begin()
				for _, id := range g.objects.battlefield {
					g.eventBatch.hostLeft(id)
				}
				g.eventBatch.end((*batchPort)(g))
				return nil
			},
		},
		{
			name: "the battlefield before the event kept",
			oldCode: func(g *Game) any {
				var kept []bool
				for range 2 { // outside a batch, then in one
					g.before = nil
					kept = append(kept, g.beforeEvent() == g.before)
					g.simultaneousDepth++
				}
				g.before, g.simultaneousDepth = nil, g.simultaneousDepth-2
				return kept
			},
			newCode: func(g *Game) any {
				var kept []bool
				for range 2 {
					g.before = nil
					b := &beforeEvent{}
					g.eventBatch.keepBefore(b)
					kept = append(kept, g.eventBatch.readBefore() == b)
					g.simultaneousDepth++
				}
				g.before, g.simultaneousDepth = nil, g.simultaneousDepth-2
				return kept
			},
		},
	}
	for name, change := range batchChanges() {
		calls = append(calls, batchCall{
			name: "closing a batch of " + name,
			oldCode: func(g *Game) any {
				g.beginSimultaneous()
				change(g)
				g.endSimultaneous()
				return nil
			},
			newCode: func(g *Game) any {
				g.eventBatch.begin()
				change(g)
				g.eventBatch.end((*batchPort)(g))
				return nil
			},
		})
	}
	return calls
}

// settlingCalls are the calls of settling compared on a state. The old code closes a batch after each, so that no game is left to play on unsettled.
func settlingCalls() []batchCall {
	calls := []batchCall{
		{
			name:    "the layers told of a change",
			oldCode: func(g *Game) any { g.layersChanged(); return g.isUnsettled() },
			newCode: func(g *Game) any { g.settling.layersChanged((*settlingPort)(g)); return g.isUnsettled() },
		},
		{
			name: "settling after every creature died",
			oldCode: insideABatch(func(g *Game) any {
				killEveryCreature(g)
				g.settle()
				return afterOnePass(g) // before the batch that closes next settles again
			}),
			newCode: insideABatch(func(g *Game) any {
				killEveryCreature(g)
				g.settling.settle((*settlingPort)(g))
				return afterOnePass(g)
			}),
		},
		{
			name: "a change bracketed",
			oldCode: func(g *Game) any {
				defer g.changingLayers()()
				g.effects = nil
				return nil
			},
			newCode: func(g *Game) any {
				defer g.settling.changingLayers((*settlingPort)(g))()
				g.effects = nil
				return nil
			},
		},
		{
			name:    "settling after every effect ended",
			oldCode: insideABatch(func(g *Game) any { endEveryEffect(g); g.settle(); return nil }),
			newCode: insideABatch(func(g *Game) any { endEveryEffect(g); g.settling.settle((*settlingPort)(g)); return nil }),
		},
		{
			name: "noting the control changes",
			oldCode: func(g *Game) any {
				endEveryEffect(g)
				g.noteControlChanges()
				return slices.Clone(g.controlledByEffects) == nil
			},
			newCode: func(g *Game) any {
				endEveryEffect(g)
				g.settling.noteControlChanges((*settlingPort)(g))
				return slices.Clone(g.controlledByEffects) == nil
			},
		},
		{
			name: "exiling what left players control",
			oldCode: insideABatch(func(g *Game) any {
				was := g.controlledByEffects
				endEveryEffect(g)
				g.exileWhatLeftPlayersControl(was)
				return nil
			}),
			newCode: insideABatch(func(g *Game) any {
				was := g.controlledByEffects
				endEveryEffect(g)
				g.settling.exileWhatLeftPlayersControl((*settlingPort)(g), was)
				return nil
			}),
		},
	}
	for i := range calls {
		if calls[i].name == "a change bracketed" {
			continue // which closes a batch of its own, as the order of its end shows
		}
		calls[i].oldCode, calls[i].newCode = thenClosing(calls[i].oldCode), thenClosing(calls[i].newCode)
	}
	return calls
}

// afterOnePass returns what one call to settle leaves: whether something is left to settle, and the control it noted.
func afterOnePass(g *Game) string {
	return fmt.Sprint(g.isUnsettled(), g.controlledByEffects)
}

// killEveryCreature puts every creature into its owner's graveyard.
func killEveryCreature(g *Game) {
	for _, id := range slices.Clone(g.objects.battlefield) {
		if g.objects.permanent(id) != nil && g.isCreature(id) {
			g.move(zoneMove{id: id, enters: layers.ObjectState{Zone: zoneGraveyard}})
		}
	}
}

// insideABatch returns the call made with a batch open that nothing closes, so that what it moves closes none by the old code in the middle of the call.
func insideABatch(call func(g *Game) any) func(g *Game) any {
	return func(g *Game) any {
		g.simultaneousDepth++
		defer func() { g.simultaneousDepth-- }()
		return call(g)
	}
}

// thenClosing returns the call followed by the old code closing a batch of its own.
func thenClosing(call func(g *Game) any) func(g *Game) any {
	return func(g *Game) any {
		defer func() {
			g.beginSimultaneous()
			g.endSimultaneous()
		}()
		return call(g)
	}
}

// endEveryEffect ends every effect a resolution created, and tells the layers, without settling.
func endEveryEffect(g *Game) {
	g.effects = nil
	g.layersChanged()
}
