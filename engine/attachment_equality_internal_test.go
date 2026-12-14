package engine

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

// TestAttachmentDoesAsTheGameDid checks that the attachment does what the code of the game it replaces does, on each state of the corpus (#277).
// It goes with the old code.
func TestAttachmentDoesAsTheGameDid(t *testing.T) {
	t.Parallel()

	for _, s := range sampledStates(t) {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			if diff := mustCompare(t, s, oldAttachment.run, newAttachment.run); diff != "" {
				t.Errorf("%s: the old and the new code of the attachment differ (-old +new):\n%s", s.name, diff)
			}
		})
	}
}

// sampledStates returns, for calls that make their own objects, the states of the corpus built with something attached, a batch open or damage shielded, and one in thirty-two of those played.
func sampledStates(t *testing.T) []state {
	t.Helper()

	states := mustCorpus(t)
	built := slices.IndexFunc(states, func(s state) bool { return strings.HasSuffix(s.name, " set up") })
	named := []string{"set up", "a batch open", "a turn with much to end", "abilities granted", "control of control", "bestowed", "phased out with their Auras", "hosts left in an open batch", "damage with shields"}
	var sampled []state
	for i, s := range states {
		if i < built && i%32 == 0 || slices.ContainsFunc(named, func(n string) bool { return strings.HasSuffix(s.name, " "+n) }) {
			sampled = append(sampled, s)
		}
	}
	return sampled
}

// attachmentCode is the code of one side: the old methods of the game, or those of its attachment.
type attachmentCode struct {
	attachedTo          func(g *Game, id ObjectID) ObjectID
	bestowed            func(g *Game, id ObjectID) bool
	canBeAttached       func(g *Game, id, to ObjectID) bool
	canBeAttachedIn     func(g *Game, id ObjectID, st layers.ObjectState, you PlayerID, to ObjectID) bool
	canBeAttachedAs     func(v *view, c *layers.Characteristics, types TypeSet, to ObjectID) bool
	illegalAttachments  func(g *Game) (graveyard, unattached []ObjectID)
	attach              func(g *Game, id, to ObjectID) bool
	unattach            func(g *Game, id ObjectID)
	unattachFrom        func(g *Game, hosts []ObjectID)
	attachingAsItEnters func(g *Game, m *zoneMove) (model.LeftZone, bool)
}

var oldAttachment = attachmentCode{ //nolint:gochecknoglobals // a read-only table of the test
	attachedTo:          (*Game).AttachedTo,
	bestowed:            (*Game).bestowed,
	canBeAttached:       (*Game).canBeAttached,
	canBeAttachedIn:     (*Game).canBeAttachedIn,
	canBeAttachedAs:     (*view).canBeAttachedAs,
	illegalAttachments:  (*Game).illegalAttachments,
	attach:              (*Game).attach,
	unattach:            (*Game).unattach,
	unattachFrom:        (*Game).unattachFrom,
	attachingAsItEnters: (*Game).attachingAsItEnters,
}

var newAttachment = attachmentCode{ //nolint:gochecknoglobals // a read-only table of the test
	attachedTo: func(g *Game, id ObjectID) ObjectID { return g.attachment.attachedTo((*attachmentPort)(g), id) },
	bestowed:   func(g *Game, id ObjectID) bool { return g.attachment.bestowed((*attachmentPort)(g), id) },
	canBeAttached: func(g *Game, id, to ObjectID) bool {
		return g.attachment.canBeAttached((*attachmentPort)(g), id, to)
	},
	canBeAttachedIn: func(g *Game, id ObjectID, st layers.ObjectState, you PlayerID, to ObjectID) bool {
		return g.attachment.canBeAttachedIn((*attachmentPort)(g), id, st, you, to)
	},
	canBeAttachedAs: func(v *view, c *layers.Characteristics, types TypeSet, to ObjectID) bool {
		return v.g.attachment.canBeAttachedAs((*attachmentView)(v), c, types, to)
	},
	illegalAttachments: func(g *Game) (graveyard, unattached []ObjectID) {
		return g.attachment.illegalAttachments((*attachmentPort)(g))
	},
	attach:   func(g *Game, id, to ObjectID) bool { return g.attachment.attach((*attachmentPort)(g), id, to) },
	unattach: func(g *Game, id ObjectID) { g.attachment.unattach((*attachmentPort)(g), id) },
	unattachFrom: func(g *Game, hosts []ObjectID) {
		g.attachment.unattachFrom((*attachmentPort)(g), hosts)
	},
	attachingAsItEnters: func(g *Game, m *zoneMove) (model.LeftZone, bool) {
		return g.attachment.attachingAsItEnters((*attachmentPort)(g), m)
	},
}

// attachFixture is what the calls of the attachment are about.
type attachFixture struct {
	bears, theirs, creatureOfNone ObjectID // creatures of players 0 and 1, and one that is also an Equipment
	magic, hammer, rune, whip     ObjectID // permanents attached to nothing
	enchanting, equipping         ObjectID // an Aura and an Equipment attached to bears
	stuck                         ObjectID // an Equipment attached to something that is no creature (704.5n)
	land, phasedOut               ObjectID
	inGraveyard, inHand, onStack  ObjectID // Auras that could enter attached
	notAnAura                     ObjectID // a card in a graveyard that is no Aura
	nothingToEnchant              ObjectID // an Aura in a graveyard whose enchant ability matches nothing
}

func mustAttachFixture(g *Game) attachFixture {
	f := attachFixture{
		bears:  PutOntoBattlefield(g, 0, "Grizzly Bears"),
		theirs: PutOntoBattlefield(g, 1, "Grizzly Bears"),
		magic:  PutOntoBattlefield(g, 1, "Control Magic"),
		hammer: PutOntoBattlefield(g, 0, "Colossus Hammer"),
		rune:   PutOntoBattlefield(g, 0, "Rune of Flight"),
		whip:   PutOntoBattlefield(g, 1, "Fire Whip"),
		land:   PutOntoBattlefield(g, 0, "Forest"),
	}
	f.enchanting = PutOntoBattlefield(g, 0, "Rune of Flight")
	f.equipping = PutOntoBattlefield(g, 0, "Colossus Hammer")
	f.stuck = PutOntoBattlefield(g, 0, "Colossus Hammer")
	g.objects.byID[f.enchanting].AttachedTo = f.bears
	g.objects.byID[f.equipping].AttachedTo = f.bears
	g.objects.byID[f.stuck].AttachedTo = f.land
	g.settling.layersChanged((*settlingPort)(g))
	// Fire Whip's "you" is who controls it now, not the player it entered under (109.5, 613.1b).
	Create(g, f.whip, 0, model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{f.whip}, Mods: []model.Mod{model.GainControl{}}})
	f.creatureOfNone = PutCardOntoBattlefield(g, 0, equipmentCreatureCard())
	f.phasedOut = PutOntoBattlefield(g, 0, "Grizzly Bears")
	Simultaneously(g, func() { g.phaseOut([]ObjectID{f.phasedOut}) })
	PutInGraveyard(g, 0, "Control Magic")
	f.inGraveyard = g.Graveyard(0)[len(g.Graveyard(0))-1]
	PutInGraveyard(g, 0, "Grizzly Bears")
	f.notAnAura = g.Graveyard(0)[len(g.Graveyard(0))-1]
	PutInGraveyard(g, 0, "Stop Cold")
	f.nothingToEnchant = g.Graveyard(0)[len(g.Graveyard(0))-1]
	f.inHand = PutInHand(g, 1, "Rune of Flight")[0]
	f.onStack = g.move(zoneMove{id: PutInHand(g, 0, "Control Magic")[0], enters: layers.ObjectState{Zone: zoneStack}}).Became
	return f
}

// equipmentCreatureCard is an Equipment that is also a creature, which can't be attached (301.5c). No card of the catalog is one.
func equipmentCreatureCard() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Living Blade", Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature),
		Subtypes: model.ListOf(model.SubtypeEquipment), Power: 1, Toughness: 1,
	})
}

// run has the code do what the attachment does, and returns what it comes to: the reads on a clone of the game with its own objects, each change on a clone of that one.
// The game itself is left as it is, as playing on a game with a spell on the stack that targets nothing is no comparison.
func (code attachmentCode) run(g *Game) any {
	g = g.Clone()
	f := mustAttachFixture(g)
	// The reads change nothing: they aren't computed again, as they are many.
	checks := g.checks
	g.checks = Checks{}
	came := []any{code.reads(g, f)}
	g.checks = checks
	changes := []func(c *Game) any{}
	for _, pair := range [][2]ObjectID{
		{f.hammer, f.bears}, {f.hammer, f.theirs}, {f.hammer, f.land}, {f.equipping, f.bears}, {f.equipping, f.theirs}, {f.magic, f.theirs}, {f.magic, f.bears},
		{f.magic, f.hammer}, {f.rune, f.magic}, {f.rune, f.rune}, {f.whip, f.bears}, {f.whip, f.theirs}, {f.creatureOfNone, f.bears},
		{f.inGraveyard, f.bears}, {f.phasedOut, f.bears}, {f.hammer, f.phasedOut}, {100000, f.bears},
	} {
		changes = append(changes, func(c *Game) any { return code.attach(c, pair[0], pair[1]) })
	}
	for _, id := range g.objects.battlefield {
		if g.objects.byID[id].AttachedTo != 0 {
			// A bestowed Aura that becomes unattached is bestowed no more (702.103f), though its bestow cost was paid.
			changes = append(changes, func(c *Game) any { code.unattach(c, id); return code.bestowed(c, id) })
		}
	}
	changes = append(changes, func(c *Game) any { code.unattach(c, f.hammer); return nil },
		func(c *Game) any { code.unattachFrom(c, []ObjectID{f.bears, f.land}); return nil },
		func(c *Game) any { code.unattachFrom(c, nil); return nil })
	for _, enters := range code.entrances(f) {
		changes = append(changes, func(c *Game) any {
			m := enters
			left, ok := code.attachingAsItEnters(c, &m)
			return fmt.Sprint(left, ok, m.attachTo)
		})
	}
	// In a batch, a permanent that entered after the battlefield was read is no host: the Aura chooses among those there before the event (303.4f).
	changes = append(changes, func(c *Game) any {
		c.batch.begin()
		c.beforeEvent()
		PutOntoBattlefield(c, 0, "Hill Giant")
		m := code.entrances(f)[0]
		left, ok := code.attachingAsItEnters(c, &m)
		c.batch.end((*batchPort)(c))
		return fmt.Sprint(left, ok, m.attachTo)
	})
	for _, change := range changes {
		clone := g.Clone()
		came = append(came, change(clone), string(clone.fingerprint(nil)), (&side{game: clone}).objects())
	}
	return came
}

// entrances are moves that take each way through what an Aura enters attached to.
func (attachmentCode) entrances(f attachFixture) []zoneMove {
	battlefield := func(p PlayerID) layers.ObjectState { return layers.ObjectState{Zone: zoneBattlefield, Controller: p} }
	return []zoneMove{
		{id: f.inGraveyard, enters: battlefield(0)}, // chooses among the creatures (303.4f)
		{id: f.inHand, enters: battlefield(1)},      // any permanent
		{id: f.inGraveyard, enters: battlefield(0), attachTo: f.theirs},
		{id: f.inGraveyard, enters: battlefield(0), attachTo: f.land},
		{id: f.nothingToEnchant, enters: layers.ObjectState{Zone: zoneExile}}, // not entering the battlefield
		{id: f.notAnAura, enters: battlefield(0)},
		{id: f.onStack, enters: battlefield(0), attachTo: f.land}, // to its owner's graveyard (303.4g)
		{id: f.nothingToEnchant, enters: battlefield(0), attachTo: f.land},
	}
}

// reads returns what the code reads of the game, each object against each permanent.
func (code attachmentCode) reads(g *Game, f attachFixture) []string {
	var came []string
	for id := range ObjectID(len(g.objects.byID) + 2) {
		came = append(came, fmt.Sprintf("%d is attached to %d", id, code.attachedTo(g, id)))
		if !g.objects.known(id) {
			continue
		}
		came = append(came, fmt.Sprintf("%d is bestowed: %t", id, code.bestowed(g, id)))
	}
	subjects := append(slices.Clone(g.objects.battlefield), f.inGraveyard, f.inHand, f.phasedOut)
	table := g.layers.BattlefieldLayers((*layerInput)(g))
	for _, a := range subjects {
		for _, to := range append(slices.Clone(g.objects.battlefield), f.phasedOut) {
			came = append(came, fmt.Sprintf("%d to %d: %t", a, to, code.canBeAttached(g, a, to)))
			for p := range PlayerID(2) {
				st := g.objects.byID[a].ObjectState
				st.Zone, st.Controller = zoneBattlefield, p
				came = append(came, fmt.Sprintf("%d entering to %d under %d: %t", a, to, p, code.canBeAttachedIn(g, a, st, p, to)))
			}
		}
	}
	for _, a := range table {
		for _, to := range table {
			v := g.view(a.ID, a.State.Controller)
			v.table = table
			came = append(came, fmt.Sprintf("row %d to row %d: %t", a.ID, to.ID, code.canBeAttachedAs(v, a.Characteristics, to.Characteristics.Types, to.ID)))
		}
	}
	graveyard, unattached := code.illegalAttachments(g)
	return append(came, fmt.Sprint("illegal: ", graveyard, unattached))
}
