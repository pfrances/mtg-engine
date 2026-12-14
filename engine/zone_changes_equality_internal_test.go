package engine

import (
	"fmt"
	"slices"
	"testing"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// TestZoneChangesDoAsTheGameDid checks that the zone changes do what the code of the game they replace does, on each state of the corpus sampled (#277).
// It goes with the old code.
func TestZoneChangesDoAsTheGameDid(t *testing.T) {
	t.Parallel()

	for _, s := range mustSample(t, "set up", "a batch open", "control of control", "tapped and phased out", "a turn with much to end", "a player gone before their turn", "bestowed", "a lone attacker") {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			mustAct(t, s, oldZones.calls)
			if diff := mustCompare(t, s, oldZones.run, newZones.run); diff != "" {
				t.Errorf("%s: the old and the new code of the zone changes differ (-old +new):\n%s", s.name, diff)
			}
		})
	}
}

// zoneCode is the code of one side: the old methods of the game, or those of its zone changes.
type zoneCode struct {
	move         func(g *Game, m objects.ZoneMove) model.LeftZone
	moveAll      func(g *Game, ms []objects.ZoneMove) []model.LeftZone
	propose      func(g *Game, m objects.ZoneMove) (proposedMove, bool)
	remove       func(g *Game, id ObjectID)
	takeOut      func(g *Game, id ObjectID)
	know         func(g *Game, id ObjectID)
	knowAs       func(g *Game, id ObjectID, c layers.Characteristics)
	knowTogether func(g *Game, ids []ObjectID)
	putCard      func(g *Game, c CardID, to zone, controller PlayerID) ObjectID
	putAbility   func(g *Game, source ObjectID, ability objects.OnStack, controller PlayerID) ObjectID
	newCard      func(g *Game, def *cardtext.Entry, owner PlayerID, commander bool) CardID
	createToken  func(g *Game, def *cardtext.Entry, controller PlayerID) ObjectID
	copyCard     func(g *Game, id ObjectID) ObjectID
	setTapped    func(g *Game, id ObjectID, tapped bool)
}

var oldZones = zoneCode{ //nolint:gochecknoglobals // a read-only table of the test
	move:    (*Game).move,
	moveAll: (*Game).moveAll,
	propose: (*Game).proposeMove,
	remove:  (*Game).removeObject,
	takeOut: func(g *Game, id ObjectID) {
		g.batch.begin()
		defer g.batch.end((*batchPort)(g))
		g.takeOut(id)
	},
	know:         (*Game).know,
	knowAs:       (*Game).knowAs,
	knowTogether: (*Game).knowTogether,
	putCard:      (*Game).putCard,
	putAbility:   (*Game).putAbility,
	newCard:      (*Game).newCard,
	createToken:  (*Game).createToken,
	copyCard:     (*Game).copyCard,
	setTapped:    (*Game).setTapped,
}

var newZones = zoneCode{ //nolint:gochecknoglobals // a read-only table of the test
	move: func(g *Game, m objects.ZoneMove) model.LeftZone { return g.zoneChanges.move((*zoneChangesPort)(g), m) },
	moveAll: func(g *Game, ms []objects.ZoneMove) []model.LeftZone {
		return g.zoneChanges.moveAll((*zoneChangesPort)(g), ms)
	},
	propose: func(g *Game, m objects.ZoneMove) (proposedMove, bool) {
		return g.zoneChanges.proposeMove((*zoneChangesPort)(g), m)
	},
	remove: func(g *Game, id ObjectID) { g.zoneChanges.removeObject((*zoneChangesPort)(g), id) },
	takeOut: func(g *Game, id ObjectID) {
		g.batch.begin()
		defer g.batch.end((*batchPort)(g))
		g.zoneChanges.takeOut((*zoneChangesPort)(g), id)
	},
	know: func(g *Game, id ObjectID) { g.zoneChanges.know((*zoneChangesPort)(g), id) },
	knowAs: func(g *Game, id ObjectID, c layers.Characteristics) {
		g.zoneChanges.knowAs((*zoneChangesPort)(g), id, c)
	},
	knowTogether: func(g *Game, ids []ObjectID) { g.zoneChanges.knowTogether((*zoneChangesPort)(g), ids) },
	putCard: func(g *Game, c CardID, to zone, controller PlayerID) ObjectID {
		return g.zoneChanges.putCard((*zoneChangesPort)(g), c, to, controller)
	},
	putAbility: func(g *Game, source ObjectID, ability objects.OnStack, controller PlayerID) ObjectID {
		return g.zoneChanges.putAbility((*zoneChangesPort)(g), source, ability, controller)
	},
	newCard: func(g *Game, def *cardtext.Entry, owner PlayerID, commander bool) CardID {
		return g.zoneChanges.newCard((*zoneChangesPort)(g), def, owner, commander)
	},
	createToken: func(g *Game, def *cardtext.Entry, controller PlayerID) ObjectID {
		return g.zoneChanges.createToken((*zoneChangesPort)(g), def, controller)
	},
	copyCard: func(g *Game, id ObjectID) ObjectID { return g.zoneChanges.copyCard((*zoneChangesPort)(g), id) },
	setTapped: func(g *Game, id ObjectID, tapped bool) {
		g.zoneChanges.setTapped((*zoneChangesPort)(g), id, tapped)
	},
}

func (code zoneCode) run(g *Game) any {
	g = g.Clone()
	return came(g, code.calls(g))
}

// zoneFixture are the objects the calls are about.
type zoneFixture struct {
	p, q                                         PlayerID
	bears, anthem, lender, lent, rocks, aura     ObjectID
	walker, inHand, hammer, host, token, tokens  ObjectID
	chameleon, cutthroat, commander, theirs      ObjectID
	forest, instant, creature, transformed, away ObjectID
	phasedLent                                   ObjectID
	counted                                      ObjectID   // a creature card in hand that enters with counters
	magic, stolen                                ObjectID   // the Aura whose control of the creature prevails over an earlier one's
	cards                                        []ObjectID // creature cards in hand, more than the room kept for those read together
}

// fixture makes the objects the calls are about.
func (code zoneCode) fixture(g *Game) zoneFixture {
	p, q := inGamePlayers(g)
	f := zoneFixture{p: p, q: q}
	f.bears = PutOntoBattlefield(g, p, "Grizzly Bears")
	f.anthem = PutOntoBattlefield(g, p, "Glorious Anthem")
	f.forest = PutOntoBattlefield(g, p, "Forest")
	f.lender = PutOntoBattlefield(g, q, "Grizzly Bears")
	f.lent, f.phasedLent = PutOntoBattlefield(g, q, "Grizzly Bears"), PutOntoBattlefield(g, q, "Grizzly Bears")
	for _, id := range []ObjectID{f.lent, f.phasedLent} {
		Create(g, id, p, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{id}, Mods: []model.Mod{model.GainControl{}}})
	}
	Simultaneously(g, func() { g.phasing.phaseOut((*phasingPort)(g), []ObjectID{f.phasedLent}) })
	f.stolen = PutOntoBattlefield(g, q, "Grizzly Bears")
	Attach(g, PutOntoBattlefield(g, p, "Control Magic"), f.stolen)
	f.magic = PutOntoBattlefield(g, q, "Control Magic")
	Attach(g, f.magic, f.stolen)
	f.away = PutOntoBattlefield(g, p, "Grizzly Bears")
	Simultaneously(g, func() { g.phasing.phaseOut((*phasingPort)(g), []ObjectID{f.away}) })
	// A permanent that gives +1/+1 to tapped creatures, so that the table of the layers reads whether one is tapped.
	PutCardOntoBattlefield(g, p, tappedAnthemCard())
	PutOntoBattlefield(g, p, "Zulaport Cutthroat")
	f.host = PutOntoBattlefield(g, p, "Grizzly Bears")
	f.hammer = PutOntoBattlefield(g, p, "Colossus Hammer")
	Attach(g, f.hammer, f.host)
	f.token = PutTokenOntoBattlefield(g, p, "Grizzly Bears")
	f.tokens = PutTokenOntoBattlefield(g, p, "Grizzly Bears")
	PutIntoGraveyard(g, f.tokens)
	f.tokens = g.objects.Graveyard(p)[len(g.objects.Graveyard(p))-1]
	PutOntoBattlefield(g, p, "Biotransference")
	PutOntoBattlefield(g, p, "Docent of Perfection")
	f.transformed = g.objects.Battlefield()[len(g.objects.Battlefield())-1]
	g.objects.CountTransformation(f.transformed)
	f.walker = PutInHand(g, p, "Vraska, Betrayal's Sting")[0]
	f.inHand = PutInHand(g, p, "Grizzly Bears")[0]
	f.aura = PutInHand(g, p, "Control Magic")[0]
	f.chameleon = PutInHand(g, p, "Chameleon, Master of Disguise")[0]
	f.commander = PutCommanderInCommandZone(g, p, creatureCard("Captain", 3))
	f.theirs = PutCommanderInCommandZone(g, q, creatureCard("Lieutenant", 3))
	f.commander = code.move(g, objects.ZoneMove{ID: f.commander, Enters: layers.ObjectState{Zone: zoneBattlefield, Controller: p}}).Became
	f.theirs = code.move(g, objects.ZoneMove{ID: f.theirs, Enters: layers.ObjectState{Zone: zoneBattlefield, Controller: q}}).Became
	f.cutthroat = PutOntoBattlefield(g, p, "Zulaport Cutthroat") // the creature entered last, which an eager chooser has Chameleon copy
	f.instant = PutCardInHand(g, p, model.Instant(model.CopiableValues{Name: "Idle Thought", Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(model.Ctx) {})}}}))
	f.creature = PutInHand(g, p, "Grizzly Bears")[0]
	PutInGraveyard(g, p, "Island")
	f.counted = PutCardInHand(g, p, model.Permanent(model.CopiableValues{
		Name: "Counted", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{model.EntersWithCounters("This creature enters with two +1/+1 counters on it.", model.CounterKindPlusOnePlusOne, 2)},
	}))
	f.rocks = g.objects.Graveyard(p)[len(g.objects.Graveyard(p))-1]
	f.cards = PutInHand(g, p, "Grizzly Bears", "Grizzly Bears", "Grizzly Bears", "Grizzly Bears", "Grizzly Bears", "Grizzly Bears")
	return f
}

// calls makes the objects the calls are about, and returns the calls.
func (code zoneCode) calls(g *Game) []call {
	f := code.fixture(g)
	p, q := f.p, f.q
	to := func(id ObjectID, z zone) objects.ZoneMove {
		return objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: z, Controller: p}}
	}
	move := func(name string, m objects.ZoneMove) call {
		return call{name: name, acts: true, do: func(c *Game) any { return code.move(c, m) }}
	}
	eagerly := func(name string, do func(c *Game) any) call {
		return call{name: name, acts: true, do: func(c *Game) any {
			eager, side := &eagerChooser{}, c.chooser
			c.chooser = eager
			result := do(c)
			c.chooser = side
			return []any{result, eager.asked}
		}}
	}
	noop := func(name string, m objects.ZoneMove) call {
		return call{name: name, do: func(c *Game) any { return code.move(c, m) }}
	}
	lost := f.tokens
	bottom := to(f.bears, zoneLibrary)
	bottom.Bottom = true
	tapped := to(f.inHand, zoneBattlefield)
	tapped.Tapped = true
	ofPhasedOut := to(f.away, zoneExile)
	ofPhasedOut.OfPhasedOut = true
	ofPhasedLent := to(f.phasedLent, zoneExile)
	ofPhasedLent.OfPhasedOut = true
	paid := to(f.walker, zoneBattlefield)
	paid.Cast = objects.CastRecord{LifeSymbols: 1, X: 2, Paid: []ObjectID{f.rocks}}
	onLand := to(f.aura, zoneBattlefield)
	onLand.AttachTo = f.forest
	onBears := to(f.aura, zoneBattlefield)
	onBears.AttachTo = f.bears
	lone := objects.ZoneMove{ID: f.walker, Enters: layers.ObjectState{Zone: zoneGraveyard, Controller: q, Form: model.FormBackFace}, Cast: objects.CastRecord{X: 3}}

	calls := []call{
		move("a permanent dies", to(f.bears, zoneGraveyard)),
		move("a permanent is exiled", to(f.bears, zoneExile)),
		move("a permanent returns to hand", to(f.bears, zoneHand)),
		move("a permanent goes to the bottom of the library", bottom),
		move("a permanent with what is attached to it dies", to(f.host, zoneGraveyard)),
		move("a permanent another controls dies", to(f.lent, zoneGraveyard)),
		move("an anthem leaves", to(f.anthem, zoneGraveyard)),
		move("a card enters", to(f.inHand, zoneBattlefield)),
		move("a card enters tapped", tapped),
		move("a card enters under another's control", objects.ZoneMove{ID: f.inHand, Enters: layers.ObjectState{Zone: zoneBattlefield, Controller: q}}),
		move("a card put into the graveyard with a controller, a form and a cast record", lone),
		move("a card put onto the stack", to(f.inHand, zoneStack)),
		{name: "a creature enters with the counters its own replacement effect gives it", acts: true, do: func(c *Game) any {
			entered := code.move(c, to(f.counted, zoneBattlefield)).Became
			return c.objects.Object(entered).Counters.Of(CounterKindPlusOnePlusOne)
		}},
		move("a planeswalker enters with loyalty", to(f.walker, zoneBattlefield)),
		move("a planeswalker enters with less for the life paid", paid),
		move("an Aura attaches as its player chooses", to(f.aura, zoneBattlefield)),
		move("an Aura attaches to its target", onBears),
		noop("an Aura can't attach to its target", onLand),
		eagerly("an Aura spell that can't attach is put into the graveyard", func(c *Game) any {
			on := code.move(c, to(f.aura, zoneStack)).Became
			m := to(on, zoneBattlefield)
			m.AttachTo = f.forest
			return code.move(c, m)
		}),
		eagerly("a card enters as a copy", func(c *Game) any { return code.move(c, to(f.chameleon, zoneBattlefield)) }),
		eagerly("a commander dies", func(c *Game) any { return code.move(c, to(f.commander, zoneHand)) }),
		move("a commander stays in the graveyard", to(f.commander, zoneGraveyard)),
		move("a token dies", to(f.token, zoneGraveyard)),
		noop("a token in the graveyard doesn't move", to(lost, zoneBattlefield)),
		noop("a phased-out permanent doesn't move", to(f.away, zoneExile)),
		move("a phased-out permanent is exiled", ofPhasedOut),
		move("a phased-out permanent another controls is exiled", ofPhasedLent),
		noop("an object that is gone", to(100000, zoneHand)),
		noop("no object", to(0, zoneHand)),

		{name: "propose", do: func(c *Game) any {
			var proposed []string
			for _, m := range []objects.ZoneMove{to(f.bears, zoneGraveyard), bottom, tapped, to(f.lent, zoneHand), to(f.inHand, zoneBattlefield), to(lost, zoneHand), to(f.away, zoneExile), ofPhasedOut, to(f.token, zoneExile), to(100000, zoneHand)} {
				pm, ok := code.propose(c, m)
				proposed = append(proposed, fmt.Sprint(pm.from, pm.event, pm.m.ID, ok))
			}
			return proposed
		}},

		{name: "move nothing at once", do: func(c *Game) any { return code.moveAll(c, nil) }},
		{name: "several die at once, one given twice, one that doesn't move", acts: true, do: func(c *Game) any {
			return code.moveAll(c, []objects.ZoneMove{to(f.anthem, zoneGraveyard), to(f.bears, zoneGraveyard), to(f.anthem, zoneExile), to(lost, zoneHand), to(f.host, zoneGraveyard), to(f.lent, zoneGraveyard), to(f.token, zoneGraveyard)})
		}},
		{name: "an Aura giving control leaves with the creature", acts: true, do: func(c *Game) any {
			return code.moveAll(c, []objects.ZoneMove{to(f.magic, zoneGraveyard), to(f.stolen, zoneExile)})
		}},
		eagerly("commanders of two players return to hand at once", func(c *Game) any {
			return code.moveAll(c, []objects.ZoneMove{to(f.theirs, zoneHand), to(f.commander, zoneHand)})
		}),
		{name: "an Aura that stays among others", acts: true, do: func(c *Game) any {
			return code.moveAll(c, []objects.ZoneMove{onLand, to(f.bears, zoneHand)})
		}},
		{name: "cards leave a hand the layers reach", acts: true, do: func(c *Game) any {
			var ms []objects.ZoneMove
			for _, id := range f.cards {
				ms = append(ms, to(id, zoneGraveyard))
			}
			ms = append(ms, to(f.anthem, zoneGraveyard))
			return code.moveAll(c, ms)
		}},

		{name: "every permanent of the active player leaves at once, attackers among them", acts: true, do: func(c *Game) any {
			var ms []objects.ZoneMove
			for _, id := range c.permanentsControlledBy(c.turn.Active()) {
				ms = append(ms, to(id, zoneExile))
			}
			return code.moveAll(c, ms)
		}},
		{name: "a permanent ceases to exist", acts: true, do: func(c *Game) any { code.remove(c, f.host); return nil }},
		{name: "a card ceases to exist", acts: true, do: func(c *Game) any { code.remove(c, f.inHand); return nil }},
		{name: "a permanent another controls ceases to exist", acts: true, do: func(c *Game) any { code.remove(c, f.lent); return nil }},
		{name: "a phased-out permanent ceases to exist", acts: true, do: func(c *Game) any { code.remove(c, f.phasedLent); return nil }},
		{name: "an ability leaves the stack", acts: true, do: func(c *Game) any {
			id := code.putAbility(c, f.transformed, cardtext.NoAbility{}, q)
			code.remove(c, id)
			return []any{id, c.objects.Object(id).SourceTurnedOver(), c.objects.Object(id).LastKnown != nil}
		}},
		{name: "a token not yet on the battlefield is taken out", acts: true, do: func(c *Game) any {
			id := c.objects.Add(objects.Spec{Zone: zoneNone, Card: c.objects.Object(f.token).Card()})
			code.takeOut(c, id)
			return []any{id, c.objects.Object(id).Gone, c.objects.Object(id).LastKnown == nil}
		}},
		{name: "take out", acts: true, do: func(c *Game) any {
			code.takeOut(c, f.lent)
			code.takeOut(c, f.host)
			return nil
		}},
		{name: "know", acts: true, do: func(c *Game) any {
			code.know(c, f.lent)
			code.know(c, f.phasedLent)
			code.know(c, f.inHand)
			return c.objects.Object(f.lent).Controller
		}},
		{name: "know as given", acts: true, do: func(c *Game) any {
			var other layers.Characteristics
			other.Name = "Other"
			code.knowAs(c, f.lent, other)
			return nil
		}},
		{name: "know together", acts: true, do: func(c *Game) any {
			code.knowTogether(c, append(slices.Clone(f.cards), f.lent, f.bears, f.phasedLent, f.rocks, lost))
			code.know(c, f.bears)
			return nil
		}},

		{name: "a token is created", acts: true, do: func(c *Game) any {
			def, _ := c.catalog.lookup("Grizzly Bears")
			return code.createToken(c, def, q)
		}},
		{name: "a planeswalker token is created", acts: true, do: func(c *Game) any {
			def, _ := c.catalog.lookup("Vraska, Betrayal's Sting")
			return code.createToken(c, def, p)
		}},
		{name: "a token that doesn't enter isn't created", acts: true, do: func(c *Game) any {
			PutCardOntoBattlefield(c, p, turnedAwayCard())
			def, _ := c.catalog.lookup("Grizzly Bears")
			return code.createToken(c, def, p)
		}},
		{name: "a card is added", acts: true, do: func(c *Game) any {
			def, _ := c.catalog.lookup("Zulaport Cutthroat")
			id := code.newCard(c, def, q, true)
			return code.putCard(c, id, zoneExile, p)
		}},
		{name: "a card is put onto the battlefield", acts: true, do: func(c *Game) any {
			def, _ := c.catalog.lookup("Grizzly Bears")
			return code.putCard(c, code.newCard(c, def, q, false), zoneBattlefield, p)
		}},
		{name: "a card is copied", acts: true, do: func(c *Game) any {
			id := code.move(c, to(f.instant, zoneGraveyard)).Became
			return code.copyCard(c, id)
		}},
		{name: "copy what can't be copied", do: func(c *Game) any {
			return []ObjectID{code.copyCard(c, f.bears), code.copyCard(c, f.away)}
		}},
		{name: "a copy of a permanent spell becomes a token", acts: true, do: func(c *Game) any {
			card := code.move(c, to(f.creature, zoneGraveyard)).Became
			spell := code.move(c, to(code.copyCard(c, card), zoneStack)).Became
			return code.move(c, to(spell, zoneBattlefield))
		}},
		{name: "a copy doesn't move as a token", acts: true, do: func(c *Game) any {
			id := code.move(c, to(f.instant, zoneGraveyard)).Became
			return code.move(c, to(code.copyCard(c, id), zoneExile))
		}},

		{name: "tap", acts: true, do: func(c *Game) any { code.setTapped(c, f.bears, true); return c.Power(f.bears) }},
		{name: "tap and untap", do: func(c *Game) any {
			code.setTapped(c, f.cutthroat, true)
			tapped := c.Power(f.cutthroat)
			code.setTapped(c, f.cutthroat, false)
			return []int{tapped, c.Power(f.cutthroat)}
		}},
	}
	return calls
}

// eagerChooser takes the last option of each choice that may be left, as many as it must and at least one.
type eagerChooser struct{ asked []string }

func (e *eagerChooser) Choose(_ *Game, c Choice) (chosen []int, now bool) {
	for i := range max(c.Least, min(c.Most, 1)) {
		chosen = append(chosen, max(len(c.Options)-1-i, 0))
	}
	e.asked = append(e.asked, fmt.Sprintf("%+v: %v", c, chosen))
	return chosen, true
}

// tappedAnthemCard returns an enchantment that gives tapped creatures +1/+1.
func tappedAnthemCard() *model.OracleCard {
	return model.Permanent(model.CopiableValues{Name: "Tapped Anthem", Types: model.NewTypeSet(model.CardTypeEnchantment), Abilities: []model.Ability{
		model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Where: func(_ model.View, o model.Object) bool { return o.Tapped }}},
			Mods:    []model.Mod{model.ModifyPT{PT: model.PT{Power: 1, Toughness: 1}}},
		}},
	}})
}

// turnedAwayCard returns an enchantment that puts into exile what would enter the battlefield from nowhere, as a token does.
func turnedAwayCard() *model.OracleCard {
	return model.Permanent(model.CopiableValues{Name: "Turned Away", Types: model.NewTypeSet(model.CardTypeEnchantment), Abilities: []model.Ability{
		model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedMove]{
			Text:    "If a token would be created, exile it instead.",
			Applies: func(_ model.View, m model.ProposedMove) bool { return m.From == 0 && m.To == model.ZoneBattlefield },
			Modify: func(_ model.Replacing, m model.ProposedMove) model.ProposedMove {
				m.To = model.ZoneExile
				return m
			},
		}}}}},
	}})
}

// TestZoneChangesCompareWhatTheyKnowTogether checks that the zone changes compare the characteristics of an object, read from the table it shares with the others
// leaving together, with its own, calling [zoneChanges.knowTogether] directly, where [TestChecksCompareCharacteristicsReadTogether] has a player leave the game (#248, #277).
// It goes with the old code.
func TestZoneChangesCompareWhatTheyKnowTogether(t *testing.T) {
	t.Parallel()

	var told reports
	g := mustFingerprintedGameChecked(t, Checks{RecomputeEvery: 1, Report: told.add}) // player 1's Grizzly Bears card is in their graveyard
	bears := g.Graveyard(1)[len(g.Graveyard(1))-1]
	PutOntoBattlefield(g, 1, "Teferi, Mage of Zhalfir")
	forged, _ := g.catalog.Card("Biotransference")
	forged.Abilities = slices.Clone(forged.Abilities)
	static, ok := forged.Abilities[0].(model.Static)
	if !ok {
		t.Fatalf("Biotransference's first ability is %T, want a static one", forged.Abilities[0])
	}
	static.Zones = model.NewZoneSet(zoneBattlefield, zoneGraveyard)
	forged.Abilities[0] = static
	id := g.zoneChanges.putCard((*zoneChangesPort)(g), g.zoneChanges.newCard((*zoneChangesPort)(g), cardtext.Compile(model.Permanent(forged)), 1, false), zoneGraveyard, 1) // which [PutCardInHand] would refuse
	g.layers.Changed()
	told.reset()

	g.zoneChanges.knowTogether((*zoneChangesPort)(g), []ObjectID{bears, id})
	if !told.recomputed() {
		t.Errorf("knowing the Bears card with Biotransference functioning in the graveyard told %v, want the Bears card read together told, and nothing else", told.all())
	}
}
