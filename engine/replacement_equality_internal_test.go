package engine

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

// TestReplacementCollectsAsTheGameDid checks that what the package of replacement effects now collects, and asks of an optional one, is what the code of the game
// it replaces does, on each state of the corpus (#277). It goes with the old code.
func TestReplacementCollectsAsTheGameDid(t *testing.T) {
	t.Parallel()

	for _, s := range sampledStates(t) {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			if diff := mustCompare(t, s, oldReplacing.run, newReplacing.run); diff != "" {
				t.Errorf("%s: the old and the new code of the replacements differ (-old +new):\n%s", s.name, diff)
			}
		})
	}
}

// replacingCode is the code of one side: the old methods of the game, or the functions of the package of replacement effects.
type replacingCode struct {
	beforeEvent   func(g *Game) *replacement.Before
	replacements  func(g *Game, m zoneMove) []replacement.Of[model.ProposedMove]
	replacingMove func(g *Game, m zoneMove, e model.ProposedMove) replacement.Process[model.ProposedMove]
	permission    func(g *Game, perm *rules.Rule[model.CastPermission]) []replacement.Of[model.ProposedMove]
	mayApply      func(g *Game, affected ObjectID, you PlayerID, may model.Action) bool
}

var oldReplacing = replacingCode{ //nolint:gochecknoglobals // a read-only table of the test
	beforeEvent:   (*Game).beforeEvent,
	replacements:  (*Game).replacements,
	replacingMove: (*Game).replacingMove,
	permission:    (*Game).permissionReplacements,
	mayApply:      (*Game).mayApply,
}

var newReplacing = replacingCode{ //nolint:gochecknoglobals // a read-only table of the test
	beforeEvent: func(g *Game) *replacement.Before { return replacement.BeforeEvent((*replacementPort)(g)) },
	replacements: func(g *Game, m zoneMove) []replacement.Of[model.ProposedMove] {
		return replacement.ForMove((*replacementPort)(g), m.id, m.enters)
	},
	replacingMove: func(g *Game, m zoneMove, e model.ProposedMove) replacement.Process[model.ProposedMove] {
		return replacement.NewMoveProcess((*replacementPort)(g), e, m.enters)
	},
	permission: func(_ *Game, perm *rules.Rule[model.CastPermission]) []replacement.Of[model.ProposedMove] {
		return replacement.ForPermission(perm.Mod.ExileInstead, perm.View.Source(), perm.View.You())
	},
	mayApply: func(g *Game, affected ObjectID, you PlayerID, may model.Action) bool {
		return replacement.MayApply((*replacementPort)(g), affected, you, may)
	},
}

// replacingFixture is what the calls of the replacements are about.
type replacingFixture struct {
	bears, mowu, biomancer       ObjectID // a creature, one that watches for its own events, one that watches for others'
	commander                    ObjectID // on the battlefield, under another player's control than its owner's
	springs, servant             ObjectID // a card whose back face alone watches its own entering, and one that enters with a counter
	spell                        ObjectID // on the stack, cast through a permission that exiles it instead
	chameleon, inHand, graveyard ObjectID // cards that may enter as a copy, or just enter
}

func mustReplacingFixture(g *Game) replacingFixture {
	commander := PutCommanderInCommandZone(g, 0, creatureCard("A Commander", 3))
	f := replacingFixture{
		bears:     PutOntoBattlefield(g, 1, "Grizzly Bears"),
		mowu:      PutOntoBattlefield(g, 0, "Mowu, Loyal Companion"),
		biomancer: PutOntoBattlefield(g, 0, "Master Biomancer"),
		commander: g.move(zoneMove{id: commander, enters: layers.ObjectState{Zone: zoneBattlefield, Controller: 1}}).Became,
		springs:   PutInHand(g, 0, "Sink into Stupor")[0],
		servant:   PutOntoBattlefield(g, 0, "Servant of the Scale"),
		chameleon: PutInHand(g, 0, "Chameleon, Master of Disguise")[0],
		inHand:    PutInHand(g, 1, "Grizzly Bears")[0],
	}
	PutInGraveyard(g, 1, "Grizzly Bears")
	f.graveyard = g.Graveyard(1)[len(g.Graveyard(1))-1]
	Create(g, f.bears, 1, model.UntilEndOfTurn, model.Continuous{Replacements: []model.ScopedReplacement{
		{Affected: model.TheseObjects{f.bears, f.inHand}, Effect: exiledInstead()},
		{Players: []PlayerID{1}, Effect: exiledInstead()},
		{Effect: exiledInstead()},
	}})
	f.spell = g.move(zoneMove{id: PutInHand(g, 0, "Grizzly Bears")[0], enters: layers.ObjectState{Zone: zoneStack}}).Became
	g.objects.byID[f.spell].replacements = g.permissionReplacements(exilingPermission(g, f.bears, 0, true))
	return f
}

func exilingPermission(g *Game, source ObjectID, you PlayerID, exile bool) *rules.Rule[model.CastPermission] {
	return &rules.Rule[model.CastPermission]{View: g.view(source, you), Mod: model.CastPermission{ExileInstead: exile}}
}

// run has the code do what the replacements do, and returns what it comes to, on a clone of the game with its own objects, the game itself left as it is.
func (code replacingCode) run(g *Game) any {
	g = g.Clone()
	f := mustReplacingFixture(g)
	came := []any{code.reads(g, f), code.batched(g.Clone(), f), code.asked(g.Clone(), f)}
	for _, m := range code.moves(f) {
		clone := g.Clone()
		p, ok := clone.proposeMove(m)
		if !ok {
			came = append(came, "no move")
			continue
		}
		r := code.replacingMove(clone, m, p.event)
		came = append(came, described(clone, r.Effects), strconv.FormatBool(r.Recollect != nil))
		if r.Recollect != nil {
			came = append(came, recollected(clone, r, p.event, f.bears), recollected(clone, r, p.event, f.servant))
		}
		e := replacement.Replace((*replacementPort)(clone), r)
		came = append(came, describedEvent(e), string(clone.fingerprint(nil)))
	}
	return came
}

// reads returns the effects each object's zone changes have, to each zone and controller, and those a permission gives.
func (code replacingCode) reads(g *Game, f replacingFixture) []string {
	came := []string{described(g, code.permission(g, exilingPermission(g, f.bears, 1, true))), described(g, code.permission(g, exilingPermission(g, f.bears, 1, false)))}
	came = append(came, describedBefore(code.beforeEvent(g)))
	for id := range ObjectID(len(g.objects.byID)) {
		if !g.objects.exists(id) {
			continue
		}
		for _, zone := range []model.Zone{zoneBattlefield, zoneGraveyard, zoneHand, zoneLibrary, zoneExile, zoneStack, zoneCommand} {
			for p := range PlayerID(2) {
				if p > 0 && zone != zoneBattlefield {
					continue
				}
				m := zoneMove{id: id, enters: layers.ObjectState{Zone: zone, Controller: p}}
				came = append(came, fmt.Sprintf("%d to %d under %d: %s", id, zone, p, described(g, code.replacements(g, m))))
			}
		}
	}
	return came
}

// batched returns what reading the battlefield before the event comes to in a batch of events, which keeps the first reading (614.4), and outside one, which keeps none.
func (code replacingCode) batched(g *Game, f replacingFixture) []string {
	outside := code.beforeEvent(g)
	came := []string{fmt.Sprint("kept outside a batch: ", code.beforeEvent(g) == outside)}
	g.batch.begin()
	first := code.beforeEvent(g)
	g.takeOut(f.mowu)
	again := code.beforeEvent(g)
	exiled := layers.ObjectState{Zone: zoneExile}
	came = append(came, fmt.Sprint("kept in a batch: ", again == first), describedBefore(again), described(g, code.replacements(g, zoneMove{id: f.bears, enters: exiled})))
	// A permanent that entered after the battlefield was read has its own effects read as it is.
	late := PutOntoBattlefield(g, 0, "Servant of the Scale")
	came = append(came, described(g, code.replacements(g, zoneMove{id: late, enters: layers.ObjectState{Zone: zoneBattlefield}})))
	g.batch.end((*batchPort)(g))
	return append(came, describedBefore(code.beforeEvent(g)))
}

// asked returns what having a player choose whether an optional effect applies comes to, for one who declines and one who doesn't, with what they are asked.
func (code replacingCode) asked(g *Game, f replacingFixture) []string {
	var came []string
	for _, accepts := range []bool{false, true} {
		g.chooser = &loggingChooser{log: func(line string) { came = append(came, line) }}
		if accepts {
			g.chooser = &acceptingChooser{log: func(line string) { came = append(came, line) }}
		}
		came = append(came, strconv.FormatBool(code.mayApply(g, f.bears, 1, model.ActionReturnToCommandZone)))
	}
	return came
}

// acceptingChooser takes the first option of every choice it may take, and logs what it is asked.
type acceptingChooser struct{ log func(line string) }

func (c *acceptingChooser) Choose(_ *Game, choice Choice) (chosen []int, now bool) {
	c.log(fmt.Sprintf("%+v", choice))
	return []int{0}, true
}

// moves are zone changes that take each way through the start of their replacement.
func (replacingCode) moves(f replacingFixture) []zoneMove {
	to := func(zone model.Zone) layers.ObjectState { return layers.ObjectState{Zone: zone} }
	return []zoneMove{
		{id: f.commander, enters: to(zoneHand)},
		{id: f.commander, enters: to(zoneGraveyard)},
		{id: f.bears, enters: to(zoneGraveyard)},
		{id: f.spell, enters: to(zoneGraveyard)},
		{id: f.chameleon, enters: to(zoneBattlefield)},
		{id: f.inHand, enters: layers.ObjectState{Zone: zoneBattlefield, Controller: 1}},
		{id: f.graveyard, enters: to(zoneBattlefield)},
		{id: f.springs, enters: layers.ObjectState{Zone: zoneBattlefield, Form: model.FormBackFace}},
		{id: f.mowu, enters: to(zoneExile)},
	}
}

// recollected returns the effects the object collects again once it enters as a copy of the other, and those of the same move without one.
func recollected(g *Game, r replacement.Process[model.ProposedMove], e model.ProposedMove, of ObjectID) string {
	none, ok := r.Recollect(e)
	without := fmt.Sprint(len(none), ok)
	e.AsCopy = &model.EntersAsCopy{Of: of}
	own, ok := r.Recollect(e)
	return fmt.Sprint(without, " ", described(g, own), ok)
}

// described returns what tells replacement effects apart, their functions aside, which the two codes write each their own: what they are, whose they are
// and what they make of a move to each zone.
func described[E model.Proposed](g *Game, rs []replacement.Of[E]) string {
	var all []string
	for _, x := range rs {
		s := new(strings.Builder)
		fmt.Fprintf(s, "%s from %d you %d source %d", describedEffect(x.Replacement), x.From, x.You, x.Source)
		if r, ok := any(x.Replacement).(model.Replacement[model.ProposedMove]); ok && !r.This {
			for _, zone := range []model.Zone{zoneHand, zoneLibrary, zoneGraveyard, zoneExile} {
				e := model.ProposedMove{Object: x.Source, From: zoneBattlefield, To: zone}
				if r.Applies(g.view(x.Source, x.You), e) {
					fmt.Fprintf(s, " %d applies", zone)
					if strings.Contains(r.Text, "instead") {
						fmt.Fprintf(s, " to %d", r.Modify(nil, e).To)
					}
				}
			}
		}
		all = append(all, s.String())
	}
	return "[" + strings.Join(all, "; ") + "]"
}

func describedEffect(e any) string {
	v := reflect.ValueOf(e)
	return fmt.Sprintf("%T %q kind %v may %v own %v", e, v.FieldByName("Text"), v.FieldByName("Kind"), v.FieldByName("May"), v.FieldByName("This"))
}

func describedEvent(e model.ProposedMove) string {
	if as := e.AsCopy; as != nil {
		e.AsCopy = nil
		return fmt.Sprintf("%+v copying %d", e, as.Of)
	}
	return fmt.Sprintf("%+v", e)
}

func describedBefore(b *replacement.Before) string {
	group := func(in []replacement.InForce) string {
		var all []string
		for _, x := range in {
			all = append(all, fmt.Sprintf("%s from %d you %d source %d", describedEffect(x.Effect), x.From, x.You, x.Source))
		}
		return "[" + strings.Join(all, "; ") + "]"
	}
	s := new(strings.Builder)
	fmt.Fprint(s, "statics ", group(b.Statics), " own ", group(b.Own), " battlefield ", b.Battlefield, " resolutions")
	for _, x := range b.Resolutions {
		fmt.Fprint(s, " ", group([]replacement.InForce{x.InForce}), " affecting ", x.Affected, x.Players)
	}
	return s.String()
}

// exiledInstead is a replacement effect about the objects and players a resolution names.
func exiledInstead() model.ReplacementEffect {
	return model.Replacement[model.ProposedMove]{
		Text:    "Exile it instead.",
		Applies: func(_ model.View, m model.ProposedMove) bool { return m.To == zoneGraveyard },
		Modify: func(_ model.Replacing, m model.ProposedMove) model.ProposedMove {
			m.To = zoneExile
			return m
		},
	}
}
