package engine

import (
	"fmt"
	"slices"
	"testing"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// layerCalls are the layers' methods of one of the two codes compared.
type layerCalls struct {
	characteristics     func(ObjectID) characteristics
	characteristicsIn   func(ObjectID, objectState) characteristics
	alone               func(ObjectID, objectState) bool
	hasKeyword          func(ObjectID, Keyword) bool
	controller          func(ObjectID) PlayerID
	controllerIn        func(ObjectID, zone, PlayerID) PlayerID
	givenWhilePhasedOut func(ObjectID) (PlayerID, bool)
	phasedOutController func(ObjectID) PlayerID
	ownState            func(ObjectID) objectState
	copiable            func(ObjectID, model.Form) *cardtext.Face
	faceUp              func(ObjectID) *cardtext.Face
	printed             func(ObjectID, model.Form) characteristics
	summary, summarize  func() summary
	battlefieldLayers   func() []layeredRow
	table               func() []layeredRow
	tableIn             func(ObjectID, objectState) []layeredRow
	changed             func()
	tick                func() cardtext.Timestamp
	recomputeTable      func([]layeredRow)
	recomputeSummary    func(summary)
	recomputeAlone      func(ObjectID, objectState, characteristics)
	recomputeControl    func(string)
}

func oldLayerCalls(g *Game) layerCalls {
	return layerCalls{
		characteristics: g.characteristics, characteristicsIn: g.characteristicsIn, alone: g.alone, hasKeyword: g.hasKeyword,
		controller: g.controller, controllerIn: g.controllerIn, givenWhilePhasedOut: g.givenWhilePhasedOut, phasedOutController: g.phasedOutController,
		ownState: g.ownState, copiable: g.copiable, faceUp: g.faceUp, printed: g.printed,
		summary: g.summary, summarize: g.summarize, battlefieldLayers: g.battlefieldLayers,
		table: func() []layeredRow { return g.table(nil, g.ownState) }, tableIn: g.tableIn,
		// layersChanged also leaves the game to settle, which is no part of the layers.
		changed: func() { g.derived.generation++ }, tick: g.tick,
		recomputeTable: g.recomputeTable, recomputeSummary: g.recomputeSummary, recomputeAlone: g.recomputeAlone, recomputeControl: g.recomputeControl,
	}
}

func newLayerCalls(g *Game) layerCalls {
	l, in := &g.layerState, (*layerInput)(g)
	ownState := func(id ObjectID) objectState { return l.ownState(in, id) }
	return layerCalls{
		characteristics:     func(id ObjectID) characteristics { return l.characteristics(in, id) },
		characteristicsIn:   func(id ObjectID, st objectState) characteristics { return l.characteristicsIn(in, id, st) },
		alone:               func(id ObjectID, st objectState) bool { return l.alone(in, id, st) },
		hasKeyword:          func(id ObjectID, k Keyword) bool { return l.hasKeyword(in, id, k) },
		controller:          func(id ObjectID) PlayerID { return l.controller(in, id) },
		controllerIn:        func(id ObjectID, z zone, p PlayerID) PlayerID { return l.controllerIn(in, id, z, p) },
		givenWhilePhasedOut: func(id ObjectID) (PlayerID, bool) { return l.givenWhilePhasedOut(in, id) },
		phasedOutController: func(id ObjectID) PlayerID { return l.phasedOutController(in, id) },
		ownState:            ownState,
		copiable:            func(id ObjectID, f model.Form) *cardtext.Face { return l.copiable(in, id, f) },
		faceUp:              func(id ObjectID) *cardtext.Face { return l.faceUp(in, id) },
		printed:             func(id ObjectID, f model.Form) characteristics { return in.Object(id).printed(f) },
		summary:             func() summary { return l.summary(in) },
		summarize:           func() summary { return l.summarize(in) },
		battlefieldLayers:   func() []layeredRow { return l.battlefieldLayers(in) },
		table:               func() []layeredRow { return l.table(in, nil, ownState) },
		tableIn:             func(id ObjectID, st objectState) []layeredRow { return l.tableIn(in, id, st) },
		changed:             l.changed,
		tick:                l.tick,
		recomputeTable:      func(cached []layeredRow) { l.recomputeTable(in, cached) },
		recomputeSummary:    func(cached summary) { l.recomputeSummary(in, cached) },
		recomputeAlone:      func(id ObjectID, st objectState, c characteristics) { l.recomputeAlone(in, id, st, c) },
		recomputeControl:    func(what string) { l.recomputeControl(in, what) },
	}
}

// TestLayersDoAsTheGameDid checks #277: on each state of the corpus, the layers read every object as the methods of the game do, in its own state and in those it would have,
// keep and count their reads alike, and their checks tell the same differences.
func TestLayersDoAsTheGameDid(t *testing.T) {
	t.Parallel()

	for _, s := range mustCorpus(t) {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			for _, c := range []struct {
				name string
				call func(g *Game, l layerCalls) []string
			}{
				{"reads", readThroughLayers},
				{"reads from the caches", readFromCaches},
				{"checks", checkLayers},
			} {
				diff := mustCompare(t, s,
					func(g *Game) any { return c.call(g, oldLayerCalls(g)) },
					func(g *Game) any { return c.call(g, newLayerCalls(g)) })
				if diff != "" {
					t.Errorf("%s: %s differ (-old +new):\n%s", s.name, c.name, diff)
				}
			}
		})
	}
}

// rowsText writes each row of the table with its characteristics.
func rowsText(table []layeredRow) []string {
	var rows []string
	for _, r := range table {
		rows = append(rows, fmt.Sprintf("row %d %+v %+v", r.id, r.st, *r.c))
	}
	return rows
}

// readThroughLayers reads every object the game has had, in its own state and in those it would have on the battlefield and on the stack in each of its forms.
func readThroughLayers(g *Game, l layerCalls) []string {
	read := []string{fmt.Sprintf("summary %+v", l.summarize())}
	line := func(format string, args ...any) { read = append(read, fmt.Sprintf(format, args...)) }
	read = append(read, rowsText(l.table())...)
	for id := ObjectID(1); int(id) < len(g.objects.byID); id++ {
		o := g.objects.byID[id]
		given, ok := l.givenWhilePhasedOut(id)
		line("%d: %+v, controller %d, flying %t, given %d %t, phasing in under %d", id, l.characteristics(id), l.controller(id), l.hasKeyword(id, KeywordFlying), given, ok, l.phasedOutController(id))
		for _, z := range []zone{zoneBattlefield, zoneStack, zoneGraveyard} {
			line("%d: controller %d in %v", id, l.controllerIn(id, z, 1), z)
		}
		if o.ability != nil {
			continue
		}
		own := l.ownState(id)
		line("%d: state %+v, face up %p", id, own, l.faceUp(id))
		states := []objectState{own}
		for _, f := range []model.Form{model.FormNormal, model.FormBackFace, own.form} {
			line("%d: form %v copiable %p printed %+v", id, f, l.copiable(id, f), l.printed(id, f))
			for _, z := range []zone{zoneBattlefield, zoneStack, zoneHand} {
				states = append(states, objectState{zone: z, form: f, controller: g.objects.owner(id), becomes: own.becomes, copiedFace: own.copiedFace})
			}
		}
		for i, st := range states {
			line("%d in state %d: alone %t, %+v", id, i, l.alone(id, st), l.characteristicsIn(id, st))
			if i < 2 {
				read = append(read, rowsText(l.tableIn(id, st))...)
			}
		}
	}
	return append(read, fmt.Sprintf("ticks %d %d", l.tick(), l.tick()))
}

// readFromCaches reads the table and the summary of a new generation twice, and every permanent, and tells what was counted.
func readFromCaches(g *Game, l layerCalls) []string {
	l.changed()
	table, sum := l.battlefieldLayers(), l.summary()
	again := l.battlefieldLayers()
	read := append(rowsText(table), fmt.Sprintf("summary %+v, then %+v, the table kept %t", sum, l.summary(), len(table) == 0 || &table[0] == &again[0]))
	for _, id := range g.objects.battlefield {
		read = append(read, fmt.Sprintf("%d: %+v controlled by %d", id, l.characteristics(id), l.controller(id)))
	}
	return append(read, fmt.Sprintf("generation %d, reads %+v", g.derived.generation, g.derived.reads))
}

// checkLayers has each comparison with the full computation see a cache that differs from it, and reads through stale caches, one read in three sampled.
func checkLayers(g *Game, l layerCalls) []string {
	var told []string
	was := g.checks
	defer func() { g.checks = was }()
	g.checks = Checks{RecomputeEvery: 3, Report: func(err error) { told = append(told, err.Error()) }}

	l.changed()
	table, sum := slices.Clone(l.battlefieldLayers()), l.summary()
	l.recomputeTable(table)
	l.recomputeSummary(sum)
	l.recomputeControl("the controller read") // tells something only where an effect changes a controller
	l.recomputeTable(append(table, layeredRow{c: &characteristics{}}))
	stale := sum
	stale.control = !stale.control
	l.recomputeSummary(stale)
	for i, r := range table {
		for _, doctor := range []func(row *layeredRow, c *characteristics){
			func(row *layeredRow, _ *characteristics) { row.id++ },
			func(row *layeredRow, _ *characteristics) { row.st.controller++ },
			func(_ *layeredRow, c *characteristics) { c.power++ },
		} {
			doctored := slices.Clone(table)
			c := *r.c
			doctored[i].c = &c
			doctor(&doctored[i], &c)
			l.recomputeTable(doctored)
		}
		c := *r.c
		c.power++
		l.recomputeAlone(r.id, r.st, c)
		l.recomputeAlone(r.id, r.st, *r.c)
	}
	// Caches that are wrong, read again and again: only the reads sampled tell so.
	if len(table) > 0 {
		g.derived.layers[0].c.power++ // the table of this clone's own generation
		g.derived.summary.control = true
		for range 7 {
			told = append(told, fmt.Sprintf("read %+v controlled by %d, %d rows", l.summary(), l.controller(table[0].id), len(l.battlefieldLayers())))
			l.characteristics(table[0].id)
		}
		g.derived.summary.control = false
		for range 7 {
			l.controller(table[0].id)
		}
		for _, id := range g.Hand(0) {
			for range 3 {
				l.characteristics(id)
			}
		}
	}
	g.checks.RecomputeEvery = 0 // no read counted
	l.changed()
	l.battlefieldLayers()
	l.battlefieldLayers()
	return append(told, fmt.Sprintf("reads %+v", g.derived.reads))
}
