package engine

import (
	"fmt"
	"testing"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

// TestPermanentsDoAsTheGameDid checks that the permanents do what the code of the game they replace does, on each state of the corpus sampled (#277).
// It goes with the old code.
func TestPermanentsDoAsTheGameDid(t *testing.T) {
	t.Parallel()

	for _, s := range mustSample(t, "set up", "a batch open", "control of control", "tapped and phased out", "a turn with much to end", "a player gone before their turn") {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			mustAct(t, s, oldPermanents.calls)
			if diff := mustCompare(t, s, oldPermanents.run, newPermanents.run); diff != "" {
				t.Errorf("%s: the old and the new code of the permanents differ (-old +new):\n%s", s.name, diff)
			}
		})
	}
}

// permanentCode is the code of one side: the old methods of the game, or those of its permanents.
type permanentCode struct {
	isTapped          func(g *Game, id ObjectID) (bool, bool)
	isSummoningSick   func(g *Game, id ObjectID) bool
	destroy           func(g *Game, ids ...ObjectID) []model.LeftZone
	sacrifice         func(g *Game, id ObjectID) model.LeftZone
	sacrificeEach     func(g *Game, players []PlayerID, matches func(PlayerID, ObjectID) bool, n int, resolving ObjectID) []model.LeftZone
	chooseToSacrifice func(g *Game, p PlayerID, candidates []ObjectID, n int, resolving ObjectID) []ObjectID
	untap             func(g *Game, p PlayerID)
}

var oldPermanents = permanentCode{ //nolint:gochecknoglobals // a read-only table of the test
	isTapped:          (*Game).IsTapped,
	isSummoningSick:   (*Game).isSummoningSick,
	destroy:           (*Game).destroy,
	sacrifice:         (*Game).sacrifice,
	sacrificeEach:     (*Game).sacrificeEach,
	chooseToSacrifice: (*Game).chooseToSacrifice,
	untap:             (*Game).untap,
}

var newPermanents = permanentCode{ //nolint:gochecknoglobals // a read-only table of the test
	isTapped:        func(g *Game, id ObjectID) (bool, bool) { return g.permanents.isTapped((*permanentsPort)(g), id) },
	isSummoningSick: func(g *Game, id ObjectID) bool { return g.permanents.isSummoningSick((*permanentsPort)(g), id) },
	destroy: func(g *Game, ids ...ObjectID) []model.LeftZone {
		return g.permanents.destroy((*permanentsPort)(g), ids...)
	},
	sacrifice: func(g *Game, id ObjectID) model.LeftZone { return g.permanents.sacrifice((*permanentsPort)(g), id) },
	sacrificeEach: func(g *Game, players []PlayerID, matches func(PlayerID, ObjectID) bool, n int, resolving ObjectID) []model.LeftZone {
		return g.permanents.sacrificeEach((*permanentsPort)(g), players, matches, n, resolving)
	},
	chooseToSacrifice: func(g *Game, p PlayerID, candidates []ObjectID, n int, resolving ObjectID) []ObjectID {
		return g.permanents.chooseToSacrifice((*permanentsPort)(g), p, candidates, n, resolving)
	},
	untap: func(g *Game, p PlayerID) { g.permanents.untap((*permanentsPort)(g), p) },
}

func (code permanentCode) run(g *Game) any {
	g = g.Clone()
	return came(g, code.calls(g))
}

// calls makes the permanents the calls are about, and returns them.
func (code permanentCode) calls(g *Game) []call {
	p, q := inGamePlayers(g)
	bears, other := PutOntoBattlefield(g, p, "Grizzly Bears"), PutOntoBattlefield(g, p, "Grizzly Bears")
	// One with haste that has just entered (702.10b).
	elf := g.move(zoneMove{id: PutInHand(g, p, "Bloodbraid Elf")[0], enters: layers.ObjectState{Zone: zoneBattlefield, Controller: p}}).Became
	lent := PutOntoBattlefield(g, q, "Grizzly Bears")
	Create(g, lent, p, model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{lent}, Mods: []model.Mod{model.GainControl{}}})
	PutOntoBattlefield(g, q, "Avacyn, Angel of Hope") // q's permanents are indestructible (702.12b)
	theirs := PutOntoBattlefield(g, q, "Grizzly Bears")
	// A permanent its own ability keeps tapped, and one a resolution keeps from untapping, then one kept by both.
	monolith := PutOntoBattlefield(g, p, "Grim Monolith")
	Create(g, other, p, model.Next(model.UntilEndOfGame), model.Continuous{
		Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects{other, monolith}, Mod: model.DoesntUntap{}}},
	})
	for _, id := range []ObjectID{bears, other, monolith, theirs} {
		Tap(g, id)
	}
	ofCreatures := func(_ PlayerID, id ObjectID) bool { return g.isCreature(id) }
	calls := []call{
		{name: "read", do: func(c *Game) any {
			var read []string
			for id := ObjectID(-1); id <= ObjectID(len(c.objects.byID)); id++ {
				tapped, ok := code.isTapped(c, id)
				read = append(read, fmt.Sprint(id, tapped, ok))
				if c.objects.known(id) {
					read = append(read, fmt.Sprint(id, code.isSummoningSick(c, id)))
				}
			}
			return read
		}},
		{name: "destroy", acts: true, do: func(c *Game) any { return code.destroy(c, bears, theirs, bears, 0, 100000, lent) }},
		{name: "destroy none", do: func(c *Game) any { return code.destroy(c) }},
		{name: "destroy what can't be", do: func(c *Game) any { return code.destroy(c, theirs) }},
		{name: "sacrifice", acts: true, do: func(c *Game) any { return code.sacrifice(c, bears) }},
		{name: "sacrifice as each chooses", acts: true, do: func(c *Game) any {
			return code.sacrificeEach(c, []PlayerID{q, p}, ofCreatures, 1, elf)
		}},
		{name: "sacrifice each of too few", acts: true, do: func(c *Game) any {
			return code.sacrificeEach(c, []PlayerID{p}, ofCreatures, 50, elf)
		}},
		{name: "sacrifice nothing", do: func(c *Game) any {
			return code.sacrificeEach(c, []PlayerID{p, q}, func(PlayerID, ObjectID) bool { return false }, 1, elf)
		}},
		{name: "choose what to sacrifice", acts: true, do: func(c *Game) any {
			return code.chooseToSacrifice(c, p, []ObjectID{bears, other, elf}, 2, elf)
		}},
		{name: "untap", acts: true, do: func(c *Game) any { code.untap(c, p); return nil }},
		{name: "untap twice", acts: true, do: func(c *Game) any { code.untap(c, p); code.untap(c, p); return nil }},
		{name: "untap the other", acts: true, do: func(c *Game) any { code.untap(c, q); return nil }},
	}
	return calls
}
