package engine

import (
	"fmt"
	"slices"
	"testing"

	"mtg-engine/engine/internal/layers"
)

// TestPhasingDoesAsTheGameDid checks that the phasing does what the code of the game it replaces does, on each state of the corpus sampled (#277).
// It goes with the old code.
func TestPhasingDoesAsTheGameDid(t *testing.T) {
	t.Parallel()

	for _, s := range mustSample(t, "set up", "a batch open", "a lone attacker", "phased out with their Auras", "tapped and phased out", "a player gone before their turn") {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			mustAct(t, s, oldPhasing.calls)
			if diff := mustCompare(t, s, oldPhasing.run, newPhasing.run); diff != "" {
				t.Errorf("%s: the old and the new code of the phasing differ (-old +new):\n%s", s.name, diff)
			}
		})
	}
}

// phasingCode is the code of one side: the old methods of the game, or those of its phasing.
type phasingCode struct {
	isPhasedOut       func(g *Game, id ObjectID) bool
	phaseOut, phaseIn func(g *Game, ids []ObjectID)
	phaseInUnder      func(g *Game, p PlayerID)
}

var oldPhasing = phasingCode{ //nolint:gochecknoglobals // a read-only table of the test
	isPhasedOut:  (*Game).IsPhasedOut,
	phaseOut:     (*Game).phaseOut,
	phaseIn:      (*Game).phaseIn,
	phaseInUnder: (*Game).phaseInUnder,
}

var newPhasing = phasingCode{ //nolint:gochecknoglobals // a read-only table of the test
	isPhasedOut:  func(g *Game, id ObjectID) bool { return g.phasing.isPhasedOut((*phasingPort)(g), id) },
	phaseOut:     func(g *Game, ids []ObjectID) { g.phasing.phaseOut((*phasingPort)(g), ids) },
	phaseIn:      func(g *Game, ids []ObjectID) { g.phasing.phaseIn((*phasingPort)(g), ids) },
	phaseInUnder: func(g *Game, p PlayerID) { g.phasing.phaseInUnder((*phasingPort)(g), p) },
}

func (code phasingCode) run(g *Game) any {
	g = g.Clone()
	return came(g, code.calls(g))
}

// calls makes the permanents the calls are about, and returns them.
func (code phasingCode) calls(g *Game) []call {
	p, q := inGamePlayers(g)
	// A creature that another player's Aura controls, with an Equipment that has an Aura of its own: they phase out with it (702.26g).
	bears := PutOntoBattlefield(g, p, "Grizzly Bears")
	magic := PutOntoBattlefield(g, q, "Control Magic")
	hammer := PutOntoBattlefield(g, p, "Colossus Hammer")
	flight := PutOntoBattlefield(g, p, "Rune of Flight")
	Attach(g, magic, bears)
	Attach(g, hammer, bears)
	Attach(g, flight, hammer)
	// An Equipment phased out on its own from a creature that has left since: it phases in unattached (702.26i).
	host, sword := PutOntoBattlefield(g, q, "Grizzly Bears"), PutOntoBattlefield(g, q, "Colossus Hammer")
	Attach(g, sword, host)
	code.phaseOut(g, []ObjectID{sword})
	g.move(zoneMove{id: host, enters: layers.ObjectState{Zone: zoneGraveyard}})
	away := PutOntoBattlefield(g, p, "Grizzly Bears")
	code.phaseOut(g, []ObjectID{away})
	inHand := PutInHand(g, p, "Grizzly Bears")[0]
	battlefield := slices.Clone(g.objects.battlefield)
	return []call{
		{name: "read", do: func(c *Game) any {
			var read []string
			for id := ObjectID(-1); id <= ObjectID(len(c.objects.byID)); id++ {
				read = append(read, fmt.Sprint(id, code.isPhasedOut(c, id)))
			}
			return read
		}},
		{name: "phase out", acts: true, do: func(c *Game) any { code.phaseOut(c, []ObjectID{bears, bears, inHand, 100000, 0}); return nil }},
		{name: "phase out both ways", acts: true, do: func(c *Game) any { code.phaseOut(c, []ObjectID{hammer, bears}); return nil }},
		{name: "phase out everything", acts: true, do: func(c *Game) any { code.phaseOut(c, battlefield); return nil }},
		{name: "phase out nothing", do: func(c *Game) any { code.phaseOut(c, []ObjectID{inHand, away}); return nil }},
		{name: "phase in", acts: true, do: func(c *Game) any { code.phaseIn(c, slices.Clone(c.objects.phasedOut)); return nil }},
		// An Equipment phased out on its own stays out as the creature it is attached to phases out and in (702.26g).
		{name: "phase in without what phased out before", acts: true, do: func(c *Game) any {
			code.phaseOut(c, []ObjectID{hammer})
			code.phaseOut(c, []ObjectID{bears})
			code.phaseIn(c, []ObjectID{bears})
			return nil
		}},
		{name: "phase in what lost its host", acts: true, do: func(c *Game) any { code.phaseIn(c, []ObjectID{sword}); return nil }},
		{name: "phase out then in", do: func(c *Game) any {
			code.phaseOut(c, []ObjectID{bears})
			code.phaseIn(c, []ObjectID{bears})
			return nil
		}},
		{name: "phase in under", acts: true, do: func(c *Game) any {
			code.phaseOut(c, []ObjectID{bears})
			code.phaseInUnder(c, p)
			return nil
		}},
		{name: "phase in under each", do: func(c *Game) any {
			for i := range c.players.Count() {
				code.phaseInUnder(c, i)
			}
			return nil
		}},
	}
}
