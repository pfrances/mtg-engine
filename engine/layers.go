package engine

import (
	"fmt"
	"slices"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// layerState is the layers of a game (613): what they keep of it, which is the clock of the timestamp order (613.7) and what was deduced of the game for a
// generation of it, and the algorithm that computes characteristics. What they read of the game, they ask it through a [layerGame]; the writer of anything
// a card's view may read tells them ([layerState.Changed]).
type layerState struct {
	// clock is the last timestamp given ([layerState.Tick]).
	clock cardtext.Timestamp
	// derived is what the layers deduce of what they read, for the generation it was deduced at.
	derived derived
}

// reads counts, from the game's start, the reads of each cache and fast path of the layers [Checks.RecomputeEvery] samples: the table of the battlefield and the summary
// read from their caches ([layerState.BattlefieldLayers], [layerState.Summary]), the characteristics computed alone ([layerState.CharacteristicsIn]), and a permanent's
// controller read without the layers ([layerState.Controller]).
type reads struct {
	tables, summaries, alone, controllers int
}

// derived is what the layers deduce of what they read of the game, each part at a generation of it: a part deduced at another generation is stale.
// It is a value: a clone of the game copies it, and deduces nothing again until something changes. What it points at is never modified once deduced,
// so a clone shares it, and a table computed while another one is read, as a static ability's filter reads an object off the battlefield, leaves that one whole.
// None of it is what the game has come to: the fingerprint leaves it out.
type derived struct {
	// generation counts the changes to what the layers read of the battlefield ([layerState.Changed]).
	generation int
	// layersAt is the generation plus one at which layers, the table of the battlefield, was computed ([layerState.BattlefieldLayers]); 0 before the first.
	layersAt int
	layers   []layeredRow
	// summaryAt is the generation plus one at which summary was deduced ([layerState.Summary]); 0 before the first.
	summaryAt int
	summary   summary
	// reads counts the reads from the caches above, and of the fast paths, that [Checks.RecomputeEvery] samples.
	// A clone copies it, so that it checks the reads its original would.
	reads reads
}

// summary tells, for a generation, which of the layers' and the rules' work can be skipped, as nothing in the game calls for it.
// Each part is deduced from the battlefield and the continuous effects as they are, so that a permanent that enters, leaves or turns its other face up
// is counted as what it is now, and nothing keeps a count by hand.
type summary struct {
	// layered are the zones of the objects that the static abilities that apply in a layer (a [model.Continuous] with Mods) of the permanents on the battlefield may affect,
	// as the faces they have up give them after layer 1 (613.2) ([cardtext.Face].LayeredReach), the battlefield whenever there is one; every zone if a resolution's effect grants one (613.1f).
	// An object in another zone whose own effects apply in no layer there has its characteristics computed alone ([layerState.CharacteristicsIn]): only what applies to an object
	// changes its row of the table (613.1), and only the effects of resolutions, fixed as they began (611.2c), may apply to it; [Checks.RecomputeEvery] compares it with the table.
	// Counting zones rather than whether such an ability exists pays for itself, measured with go test ./engine (in ./sim since #248) -run '^$' -bench 'BenchmarkActionsMidGame|BenchmarkGame/no_clones'
	// -benchmem -benchtime 8x -cpu 1, per op: BenchmarkActionsMidGame went from 1,693 to 645 allocs, BenchmarkGame/no_clones from 305,290 to 157,762.
	layered model.ZoneSet
	// control reports whether a continuous effect changes the controller of a permanent (613.1b): a resolution's, or a static ability's of a permanent on the battlefield
	// ([cardtext.Face].Controls). While none does, every permanent is controlled by the player it entered under, and [layerState.Controller] reads no layer.
	control bool
	// abilities reports whether a resolution's effect adds or removes abilities (613.1f), or the alternative cost a permanent on the battlefield was cast for does (702.103b):
	// while neither does nor layered has the battlefield, each permanent has the static abilities of the face it has up ([Game.staticsInForce]).
	abilities bool
	// grantedTriggers are the kinds of events the triggered abilities an effect may have granted a permanent can trigger on (613.1f, 113.7):
	// those a resolution's effect grants, or a static ability or the alternative cost a permanent on the battlefield was cast for ([Game.possibleSources]).
	grantedTriggers model.EventKinds
}

// layeredPart is the part of a resolution's continuous effect that the layers read (613.1).
type layeredPart struct {
	id        cardtext.EffectID
	timestamp cardtext.Timestamp // its timestamp (613.7b)
	source    ObjectID
	// you is the player its text calls "you" (109.5): the controller of what created it.
	you PlayerID
	// objects is its scope: the objects whose characteristics or control it modifies, determined as it began (611.2c): an object that enters the battlefield later isn't one,
	// and an object that leaves becomes a new object (400.7), which isn't one either.
	objects []ObjectID
	// parts are its modifications of the characteristics and control of those objects, with a part in each layer some are in (613.6): the one effect, with one timestamp.
	parts cardtext.Parts
}

// layerBoard is what the layers ask of the objects of the game.
type layerBoard interface {
	// Battlefield lists the permanents in the order they entered the battlefield, and PhasedOut the phased-out ones (702.26b).
	Battlefield() []ObjectID
	PhasedOut() []ObjectID
	Object(id ObjectID) *layerObject // read only
	Owner(id ObjectID) PlayerID
	// ObjectIn returns the object as a card sees it, with the characteristics, in the state.
	ObjectIn(id ObjectID, c *characteristics, st objectState) model.Object
	// Indicates reports whether the filter, which reads the game as v sees it, matches that object. It pays for itself: a card's object is large, and handed back
	// by ObjectIn and then to the filter it is copied once more, which made whole games 4 to 7% slower than before the layers were a type (BenchmarkGame).
	Indicates(filter func(v model.View, o model.Object) bool, v model.View, id ObjectID, c *characteristics, st objectState) bool
}

// layerEffects is what the layers ask of the continuous effects the resolutions of the game created, which are in the order they were created,
// their timestamp order (613.7b).
type layerEffects interface {
	EffectCount() int
	Effect(i int) *layeredPart // read only
}

// layerSeats is what the layers ask of the players.
type layerSeats interface {
	InGame(p PlayerID) bool
}

// layerViews is what the layers ask of the game as a card's text sees it.
type layerViews interface {
	// View returns the game as the source sees it for the player while the layers apply to the table: its objects are as the layers have made them so far,
	// read in place (613.8a). It fills again the view it returned before, if it is given one, rather than make another.
	View(v model.View, source ObjectID, you PlayerID, table []layeredRow) model.View
}

// layerChecks is what the layers ask of the game's checks.
type layerChecks interface {
	// Checks returns [Checks.RecomputeEvery] and [Checks.Report].
	Checks() (every int, report func(err error))
}

// layerSummary is what deducing and keeping the summary of a game asks.
type layerSummary interface {
	layerBoard
	layerEffects
	layerChecks
}

// layerTable is what computing a table asks.
type layerTable interface {
	layerBoard
	layerEffects
	layerSeats
	layerViews
}

// layerWriter is what the layers write their state in for the game's fingerprint.
type layerWriter interface {
	Num(n int)
}

// layerGame is what the layers read of a game (613.1).
type layerGame interface {
	layerBoard
	layerEffects
	layerSeats
	layerViews
	layerChecks
}

// Tick returns a new timestamp, later than every one given before: the one clock of the game. An object receives one as it enters a zone (613.7d)
// and a new one as it becomes attached (613.7e) or transforms (613.7g), and will as it turns face up or face down (613.7f) once face-down exists (#125);
// a counter as it is put on an object (613.7c); a continuous effect as a resolution creates it (613.7b).
func (l *layerState) Tick() cardtext.Timestamp {
	l.clock++
	return l.clock
}

// Fingerprint writes what the layers keep of the game that the fingerprint tells: the clock. What they deduced is no part of what the game has come to.
func (l *layerState) Fingerprint(w layerWriter) { w.Num(int(l.clock)) }

// Changed starts a new generation: something the layers read of the battlefield has changed, so its table and its summary must be computed again.
func (l *layerState) Changed() { l.derived.generation++ }

// Characteristics returns the object's characteristics, the only way the engine reads them: those printed on its card (109.3),
// modified by the continuous effects applying to it and by its counters, in layers (613.1); see [layerState.applyLayers].
// An object that has ceased to exist keeps the ones it last had (608.2h).
//
// A static ability's effect applies to whatever its text indicates at the moment (611.3a), and may read other objects: while a permanent on the battlefield
// has one that applies in a layer to an object in the zone of this one ([summary].layered), the characteristics are computed with those of the whole battlefield, in one table (613.1), which
// [layerState.BattlefieldLayers] keeps for a permanent. Otherwise every effect that applies to it affects a set of objects locked in as it began (611.2c), and the table holds
// the object alone. BenchmarkCharacteristicsUnderDressDown measures the former.
func (l *layerState) Characteristics(g layerGame, id ObjectID) (c characteristics) {
	o := g.Object(id)
	if o.isAbility {
		// An ability on the stack has no characteristics of its own; it goes by the name of its source, which its rules text refers to (201.5).
		return characteristics{name: l.Characteristics(g, o.source).name}
	}
	if o.lastKnown != nil {
		return *o.lastKnown
	}
	l.compute(g, id, o, o.objectState, &c)
	return c
}

// CharacteristicsIn returns the characteristics the object has in the state, in layers: its own, or those it would have in another (613.1):
// as the spell a player would cast, on the stack, in a form, for them (601.3d-e), or as a permanent would exist on the battlefield (614.12).
// The continuous effects that exist apply to it as they would there, and its own as the state generates them: what its cast made it, what it copies
// and its keyword counters ([layerState.layeredEffects]), and those of the static abilities it has in that zone ([layerState.addStatics]).
func (l *layerState) CharacteristicsIn(g layerGame, id ObjectID, st objectState) (c characteristics) {
	l.compute(g, id, g.Object(id), st, &c)
	return c
}

// compute is [layerState.CharacteristicsIn] of the object o, which has the ID, written into c. The struct is large: returned through one more frame than the reads of
// the game passed it through, it was copied once more at each read, and BenchmarkCharacteristics took 19% longer than before the layers were a type, against 3% as it is
// (the least of 40 runs of go test ./engine -run '^$' -bench '^BenchmarkCharacteristics$' -cpu 1 -benchtime 20ms each, interleaved).
func (l *layerState) compute(g layerGame, id ObjectID, o *layerObject, st objectState, c *characteristics) {
	if l.computedAlone(g, o, st) {
		*c = o.printed(st.form)
		table := [1]layeredRow{{id: id, st: st, c: c}}
		l.applyResolutionLayers(g, table[:])
		if l.sampled(g, &l.derived.reads.alone) {
			l.recomputeAlone(g, id, st, *c)
		}
		return
	}
	if o.zone == zoneBattlefield && !o.gone && st == o.objectState {
		*c = *rowOf(l.BattlefieldLayers(g), id).c
		return
	}
	*c = *rowOf(l.TableIn(g, id, st), id).c
}

// Alone reports whether the object's characteristics in the state are computed alone ([layerState.CharacteristicsIn]): no static ability of a permanent applies in a layer
// in its zone ([summary].layered), nor any of its own there, and it copies nothing, becomes nothing and has no keyword counter, so that only the effects of resolutions apply to it.
func (l *layerState) Alone(g layerSummary, id ObjectID, st objectState) bool {
	return l.computedAlone(g, g.Object(id), st)
}

// computedAlone is [layerState.Alone] of the object o.
func (l *layerState) computedAlone(g layerSummary, o *layerObject, st objectState) bool {
	return !l.Summary(g).layered.Has(st.zone) && !o.copiable(st.form).LayeredIn.Has(st.zone) && st.becomes == nil && st.copiedFace == nil && len(o.keywordStamps) == 0
}

// HasKeyword reports whether the object has the keyword ability (702).
func (l *layerState) HasKeyword(g layerGame, id ObjectID, k Keyword) bool {
	return l.Characteristics(g, id).keywords.Has(k)
}

// Controller returns the player who controls the object (108.4), the only way the engine reads it.
// For a permanent it is the controller layer 2 makes it (613.1b); for an object that has ceased to exist, the one it last had.
func (l *layerState) Controller(g layerGame, id ObjectID) PlayerID {
	o := g.Object(id)
	if o.zone != zoneBattlefield || o.gone {
		return o.controller // raw on purpose: this is where the raw controller is read for everything but a permanent under a control effect
	}
	if !l.Summary(g).control {
		if l.sampled(g, &l.derived.reads.controllers) {
			l.RecomputeControl(g, "the controller read without the layers")
		}
		return o.controller // raw on purpose, as above
	}
	return rowOf(l.BattlefieldLayers(g), id).st.controller
}

// ControllerIn returns who controls the object put into the zone: the player given on the battlefield or the stack (108.4, 110.2), its owner elsewhere (108.4a, 400.3).
func (l *layerState) ControllerIn(g layerBoard, id ObjectID, z zone, controller PlayerID) PlayerID {
	if z != zoneBattlefield && z != zoneStack {
		return g.Owner(id)
	}
	return controller
}

// GivenWhilePhasedOut returns the player the control effects still in force give the phased-out permanent to, as layer 2 would once it phases in (613.1b, 613.7):
// that of the latest of a resolution's that hasn't ended, which may end while the permanent is phased out (702.26f), and the static ability of what phased out with it
// attached to it (702.26g), as Control Magic's, which gives it to the controller of the Aura. It reports false if none is in force. The permanent keeps its entry
// in [Game.controlledByEffects], under that player, so that phasing in under them is no change of control (702.26d); once none is, it phases in under the player
// it entered the battlefield under, which it has been controlled by, as far as its history goes, since the effect ended.
// A phased-out Aura's control effect has its printed static ability's stamp: no catalog card grants an Aura one.
func (l *layerState) GivenWhilePhasedOut(g interface {
	layerBoard
	layerEffects
}, id ObjectID) (by PlayerID, ok bool) {
	var latest stamp
	give := func(s stamp, p PlayerID) {
		if !ok || s.compare(latest) > 0 {
			latest, by, ok = s, p, true
		}
	}
	for i := range g.EffectCount() {
		if e := g.Effect(i); e.parts.In(cardtext.LayerControl) && slices.Contains(e.objects, id) {
			give(effectStamp(e.timestamp), e.you)
		}
	}
	for _, a := range g.PhasedOut() {
		if o := g.Object(a); o.attachedTo == id && o.faceUp().Controls {
			give(staticStamp(o.timestamp, 0, false), l.PhasedOutController(g, a))
		}
	}
	return by, ok
}

// PhasedOutController returns the player the phased-out permanent phases in under, who controls it, as phasing changes no control (702.26d): the one the control effects
// in force now give it to ([layerState.GivenWhilePhasedOut]), or else the player it entered the battlefield under. It reads the effects as they are, not as the game last settled:
// an effect may end in the batch that reads it, as a player leaves (800.4a), and the controller of a phased-out Aura that gives it is read the same way.
func (l *layerState) PhasedOutController(g interface {
	layerBoard
	layerEffects
}, id ObjectID) PlayerID {
	if by, ok := l.GivenWhilePhasedOut(g, id); ok {
		return by
	}
	return g.Object(id).controller
}

// Summary returns the summary of the generation ([summary]), deduced once for each generation ([layerState.Changed]).
// What it reads changes only where the table of [layerState.BattlefieldLayers] does; [Checks.RecomputeEvery] compares each summary read from the cache with the one deduced again.
func (l *layerState) Summary(g layerSummary) summary {
	d := &l.derived
	if d.summaryAt == d.generation+1 {
		if l.sampled(g, &d.reads.summaries) {
			l.recomputeSummary(g, d.summary)
		}
		return d.summary
	}
	s := l.summarize(g)
	d.summary, d.summaryAt = s, d.generation+1
	return s
}

// summarize deduces the summary of the game as it is.
func (l *layerState) summarize(g interface {
	layerBoard
	layerEffects
}) summary {
	var s summary
	for i := range g.EffectCount() {
		p := &g.Effect(i).parts
		if p.GrantsStatics {
			s.layered = model.EveryZone
		}
		s.control = s.control || p.In(cardtext.LayerControl)
		s.abilities = s.abilities || p.Loses || p.Grants
		s.grantedTriggers |= p.GrantsTriggers
	}
	for _, id := range g.Battlefield() {
		o := g.Object(id)
		f := o.faceUp()
		s.layered |= f.LayeredReach
		s.control = s.control || f.Controls
		s.grantedTriggers |= f.GrantsTriggers
		if p := o.becomes; p != nil {
			s.abilities = s.abilities || p.Loses || p.Grants
			s.grantedTriggers |= p.GrantsTriggers
		}
	}
	return s
}

// BattlefieldLayers returns the table of the characteristics of the permanents on the battlefield, in the order they entered it, with the layers applied
// (613.1): a static ability's effect applies to what its text indicates at that moment (611.3a), which may be any of them. The table is read-only.
//
// It is computed once for each generation, that is until something the layers read of the battlefield changes ([layerState.Changed]):
// what it reads of an object off the battlefield, the object itself, isn't kept, as an effect's filter reads the permanents as the layers have made
// them so far (TestRule613_8a_StaticGrantReadsTheEffectsItDependsOn), which a table finished for the battlefield no longer shows.
// The cache pays for itself, measured with go test ./engine -bench UnderDressDown -benchmem -run '^$' -count 3 (go1.27.3, 8 threads), per op:
// BenchmarkCharacteristicsUnderDressDownAfterAChange, whose 120 reads follow a permanent tapped, went from ~745 µs, 1,702,155 B and 610 allocs
// to ~9.6 µs, 14,080 B and 7 allocs, computing one table instead of 120; BenchmarkActionsUnderDressDown, from ~2,110 µs, 4,555,710 B and 3,265 allocs
// to ~331 µs, 626,654 B and 1,373 allocs; BenchmarkCastSpellUnderDressDown, from ~572 µs, 1,197,963 B and 778 allocs to ~66 µs, 145,985 B and 208.
func (l *layerState) BattlefieldLayers(g layerGame) []layeredRow {
	d := &l.derived
	if d.layersAt == d.generation+1 {
		if l.sampled(g, &d.reads.tables) {
			l.recomputeTable(g, d.layers)
		}
		return d.layers
	}
	rows := l.Table(g, nil)
	d.layers, d.layersAt = rows, d.generation+1
	return rows
}

// OwnState returns the state the object is in.
func (l *layerState) OwnState(g layerBoard, id ObjectID) objectState { return g.Object(id).objectState }

// TableIn returns the table of the characteristics of the permanents on the battlefield, then of the object id in the state, with the layers applied (613.1),
// computed afresh.
func (l *layerState) TableIn(g layerTable, id ObjectID, st objectState) []layeredRow {
	return l.tableWith(g, []ObjectID{id}, func(o ObjectID) objectState {
		if o == id {
			return st
		}
		return l.OwnState(g, o)
	})
}

// Table returns the table of the characteristics of the permanents on the battlefield and the other objects, each in the state it is in, with the layers applied (613.1),
// computed afresh.
func (l *layerState) Table(g layerTable, others []ObjectID) []layeredRow {
	return l.tableWith(g, others, func(id ObjectID) objectState { return l.OwnState(g, id) })
}

// tableWith is [layerState.Table] with each object in the state stateOf gives it.
func (l *layerState) tableWith(g layerTable, others []ObjectID, stateOf func(ObjectID) objectState) []layeredRow {
	ids := slices.Clone(g.Battlefield())
	for _, id := range others {
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	table := make([]layeredRow, len(ids))
	cs := make([]characteristics, len(ids))
	for i, id := range ids {
		st := stateOf(id)
		cs[i] = g.Object(id).printed(st.form)
		table[i] = layeredRow{id: id, st: st, c: &cs[i]}
	}
	l.applyLayers(g, table)
	return table
}

// Copiable returns the copiable values the object has (707.2) once layer 1 has applied (613.2c): those of the card, or the form it is, or would be, cast in (601.3e, 709.3b, 716.3b, 719.3b),
// or, for a permanent that is a copy and the form it is, the values of the copy effect (613.2a). A split card is its halves combined everywhere but on the stack (709.4), which its definition is.
// What reads the abilities of an object reads these, which the other layers don't change (613.1f).
func (l *layerState) Copiable(g layerBoard, id ObjectID, form model.Form) *cardtext.Face {
	return g.Object(id).copiable(form)
}

// copiable is [layerState.Copiable] of the object.
func (o *layerObject) copiable(form model.Form) *cardtext.Face {
	if o.copiedFace != nil && form == o.form {
		return o.copiedFace
	}
	return faceIn(o.entry, form)
}

// FaceUp returns the face of the object that is up, as it is, [model.FormNormal] for the front one (712.6e). What reads the abilities of an object,
// on the stack or the battlefield, reads this, not its card's front face.
func (l *layerState) FaceUp(g layerBoard, id ObjectID) *cardtext.Face {
	return g.Object(id).faceUp()
}

// faceUp is [layerState.FaceUp] of the object.
func (o *layerObject) faceUp() *cardtext.Face { return o.copiable(o.form) }

// printed returns the characteristics printed on the object's card (109.3), or on the form it is cast in: what layer 1 starts from (613.1).
func (o *layerObject) printed(form model.Form) characteristics {
	return valuesAs(faceIn(o.entry, form), mvRuleIn(o.entry, form))
}

// faceIn returns the face the card of the entry has in the form, [model.FormNormal] for itself: its printed values then (601.3e, 712.6).
func faceIn(e *cardtext.Entry, form model.Form) *cardtext.Face {
	if f, ok := e.Form(form); ok {
		return f.Face
	}
	return &e.Face
}

// mvRuleIn returns how the mana value of the card of the entry is calculated in the form: its front face is the one a nonmodal double-faced card's back face
// has the mana value of (202.3b).
func mvRuleIn(e *cardtext.Entry, form model.Form) mvRule {
	if form == model.FormBackFace && e.Layout.BackFaceTransformedOnly() {
		return mvFront // 712.6b, 712.6d
	}
	return mvOwn
}

// applyLayers modifies the characteristics of the objects, each row of the table one object's, from those printed on their cards (613.1):
// it applies every layer in order, each to the whole table before the next one does, and in layer 7c, counters (613.4c).
// The effects of a layer are those of resolutions, and those of the static abilities each object of the table has in its zone (604.2, 113.6), which are generated
// once layer 1 has given it the abilities it copies (613.2); see [layerState.applyLayer].
func (l *layerState) applyLayers(g layerTable, table []layeredRow) {
	effects := l.layeredEffects(g, table)
	// The game as a card sees it, made by the first static ability read and filled again for each one after: each reads it and keeps nothing of it.
	var view model.View
	l.applyLayer(g, cardtext.LayerCopy, table, &effects, &view)
	effects = l.addStatics(g, table, effects, nil)
	slices.SortStableFunc(effects, byStamp)
	for layer := cardtext.LayerControl; layer <= cardtext.LayerPTSwitch; layer++ {
		// The effects of the static abilities granted in layer 6 stay where it appended them: their parts in layer 7c add up in any order,
		// and [model.OracleCard.Check] rejects a granted static ability with a part in layer 7a, 7b or 7d.
		// TODO(#186): sort the effects again by timestamp once layer 6 has applied (613.7a), when that rejection is lifted.
		l.applyLayer(g, layer, table, &effects, &view)
		if layer == cardtext.LayerPTModify {
			l.applyCounters(g, table)
		}
	}
}

// applyResolutionLayers is [layerState.applyLayers] while no permanent on the battlefield has a static ability that applies in a layer: only the effects of resolutions apply,
// in the order they were created, which is their timestamp order (613.7b), and none depends on another: each affects the objects it was created for (611.2c).
// Nothing it calls keeps the table, which may then be on the caller's stack. It pays for itself: through applyLayers, whose layers store the table in a view
// on the heap, escape analysis moved the table to the heap, and BenchmarkCharacteristics went from 0 B/op to 24,960 B/op and 240 allocs/op, about 7× slower.
func (l *layerState) applyResolutionLayers(g interface {
	layerBoard
	layerEffects
}, table []layeredRow) {
	// Those that affect an object of the table, asked for once rather than in each layer.
	var room [8]*layeredPart
	effects := room[:0]
	for i := range g.EffectCount() {
		if e := g.Effect(i); slices.ContainsFunc(table, func(r layeredRow) bool { return slices.Contains(e.objects, r.id) }) {
			effects = append(effects, e)
		}
	}
	for layer := cardtext.LayerCopy; layer <= cardtext.LayerPTSwitch; layer++ {
		for _, e := range effects {
			if e.parts.In(layer) {
				applyEffect(e, layer, table)
			}
		}
		if layer == cardtext.LayerPTModify {
			l.applyCounters(g, table)
		}
	}
}

// applyCounters applies the counters that modify power and toughness (613.4c).
func (l *layerState) applyCounters(g layerBoard, table []layeredRow) {
	for i := range table {
		c := g.Object(table[i].id).counters
		n := c.Of(CounterKindPlusOnePlusOne) - c.Of(CounterKindMinusOneMinusOne)
		table[i].c.power += n
		table[i].c.toughness += n
	}
}

// layeredEffects returns the effects that apply to the table that come from no ability, in timestamp order (613.7): those of resolutions, and each row's own that its state
// generates, what its cast made it (702.103b), what it copies (707.5), and its keyword counters (613.1f). Those of static abilities are added once layer 1 has applied ([layerState.addStatics]).
func (l *layerState) layeredEffects(g interface {
	layerBoard
	layerEffects
}, table []layeredRow) []layeredEffect {
	var effects []layeredEffect
	for i := range g.EffectCount() {
		e := g.Effect(i)
		// What a resolution's effect affects is fixed as it began (611.2c), so it has started.
		affected := make([]bool, len(table))
		for j, r := range table {
			affected[j] = slices.Contains(e.objects, r.id)
		}
		effects = append(effects, layeredEffect{stamp: effectStamp(e.timestamp), parts: &e.parts, source: -1, you: e.you, effect: e.id, started: true, exists: true, affected: affected})
	}
	for i, r := range table {
		o := g.Object(r.id)
		if o.gone || o.isAbility {
			continue
		}
		if r.st.becomes != nil {
			effects = append(effects, becoming(r.st.becomes, o.timestamp, i, len(table)))
		}
		if r.st.copiedFace != nil {
			p := cardtext.NewParts(cardtext.CopyOf{Values: r.st.copiedFace}) // 613.2a, 707.5
			effects = append(effects, becoming(&p, o.timestamp, i, len(table)))
		}
		effects = append(effects, keywordCounterEffects(o.keywordStamps, i, len(table))...)
	}
	slices.SortStableFunc(effects, byStamp)
	return effects
}

// addStatics returns the effects with those the static abilities generate that each object of the table has, as the layers have made it so far, in the zone it is in
// (604.2, 113.6): the abilities of the face it has up (712.6e), or the face a spell is cast as (712.8c), or those it copies (613.2), on the battlefield, and its grants to itself
// on the stack, where the spell a player would cast is (113.6e, 601.3d); and those granted to it in layer 6 as they are (613.1f), each stamped with its grant (613.7a).
// It reads the rows for which rows is true, every row if it is nil, and adds no effect that is already there; it leaves the order of the effects to its caller.
func (l *layerState) addStatics(g layerBoard, table []layeredRow, effects []layeredEffect, rows []bool) []layeredEffect {
	for i, r := range table {
		if rows != nil && !rows[i] {
			continue
		}
		o := g.Object(r.id)
		if o.gone || o.isAbility {
			continue
		}
		for h, s := range staticsIn(r.c, r.st.zone) {
			if len(s.Effect.Parts.Mods) == 0 || slices.ContainsFunc(effects, func(e layeredEffect) bool { return e.source == i && e.key == h.Key }) {
				continue
			}
			at := staticStamp(o.timestamp, h.GrantedAt, s.CharacteristicDefining)
			effects = append(effects, layeredEffect{stamp: at, source: i, key: h.Key, parts: &s.Effect.Parts, objects: s.Effect.Objects})
		}
	}
	return effects
}

// applyLayer applies the layer to the table: the part each effect has in it, in timestamp order (613.7), except that an effect waits for those it
// depends on (613.8): see [layerState.nextToApply]. In layer 6, the effects of the static abilities a part grants are generated as it applies (613.1f, 613.7a):
// those of them with a part in layer 6 apply there too, in their place in timestamp order.
// The effects are in timestamp order as it begins, but for those of the static abilities layer 6 granted, which it appends and which come after in layer 7c (see [layerState.applyLayers]).
func (l *layerState) applyLayer(g interface {
	layerBoard
	layerSeats
	layerViews
}, layer cardtext.Layer, table []layeredRow, effects *[]layeredEffect, view *model.View) {
	var small [8]int
	pending := small[:0]
	for i := range *effects {
		(*effects)[i].looked = false // the previous layer changed the table
		if (*effects)[i].parts.In(layer) {
			pending = append(pending, i)
		}
	}
	for len(pending) > 0 {
		k := 0
		if len(pending) > 1 {
			k = l.nextToApply(g, layer, *effects, pending, table, view)
		}
		e := pending[k]
		pending = slices.Delete(pending, k, k+1)
		l.applyPart(g, &(*effects)[e], layer, table, view)
		if layer == cardtext.LayerAbility && (*effects)[e].parts.GrantsStatics && (*effects)[e].exists {
			n := len(*effects)
			*effects = l.addStatics(g, table, *effects, (*effects)[e].affected)
			for added := n; added < len(*effects); added++ {
				if (*effects)[added].parts.In(layer) {
					pending = insertByStamp(*effects, pending, added)
				}
			}
		}
		for _, p := range pending {
			(*effects)[p].looked = false // the table changed
		}
	}
}

// reachOn is [layerState.reach] for the table as it is, which it keeps until a part applies to it.
func (l *layerState) reachOn(g interface {
	layerBoard
	layerViews
}, e *layeredEffect, table []layeredRow, view *model.View) reach {
	if !e.looked {
		e.seen, e.looked = l.reach(g, e, table, view), true
	}
	return e.seen
}

// nextToApply returns the index of the effect to apply of the pending ones, which are in timestamp order: the first that depends on none of the others,
// which is evaluated again after each one applies (613.8b-c). It looks only as far as it must: an effect that can't depend on any is taken at once, and
// the table with another's part applied is made once, and only if that part affects a row. When each depends on another, there is a dependency loop; the first of those in a loop
// is the one that applies then, so that they apply in timestamp order (613.8b), the effects that depend on them waiting.
func (l *layerState) nextToApply(g interface {
	layerBoard
	layerSeats
	layerViews
}, layer cardtext.Layer, effects []layeredEffect, pending []int, table []layeredRow, view *model.View) int {
	n := len(pending)
	type applied struct {
		done  bool
		table []layeredRow // nil if the part changes nothing
	}
	hypotheticals := make([]applied, n)
	depends := func(i, j int) bool {
		if !hypotheticals[j].done {
			hypotheticals[j] = applied{done: true, table: l.applied(g, &effects[pending[j]], layer, table, view)}
		}
		return hypotheticals[j].table != nil && l.dependsOn(g, &effects[pending[i]], &effects[pending[j]], layer, table, hypotheticals[j].table, view)
	}
	for i, k := range pending {
		if !effects[k].canDepend(layer) {
			return i
		}
		waits := false
		for j := 0; j < n && !waits; j++ {
			waits = j != i && depends(i, j)
		}
		if !waits {
			return i
		}
	}
	// reaches[i*n+j]: pending[i] depends on pending[j], through others perhaps.
	reaches := make([]bool, n*n)
	for i := range n {
		for j := range n {
			reaches[i*n+j] = i != j && depends(i, j)
		}
	}
	for k := range n {
		for i := range n {
			for j := range n {
				reaches[i*n+j] = reaches[i*n+j] || reaches[i*n+k] && reaches[k*n+j]
			}
		}
	}
	for i := range pending {
		if reaches[i*n+i] {
			return i
		}
	}
	return 0
}

// applied returns the table with the effect's part in the layer applied, to see what that changes (613.8a): the effect itself and the table stay as they are.
// Only the rows the effect applies to are copied. It returns nil if there is none.
func (l *layerState) applied(g interface {
	layerBoard
	layerSeats
	layerViews
}, e *layeredEffect, layer cardtext.Layer, table []layeredRow, view *model.View) []layeredRow {
	r := l.reachOn(g, e, table, view)
	if !r.exists || !slices.Contains(r.affected, true) {
		return nil
	}
	copied := slices.Clone(table)
	rows := make([]characteristics, 0, countTrue(r.affected)) // one allocation, which no row of copied outgrows
	for i := range copied {
		if r.affected[i] {
			rows = append(rows, *table[i].c)
			copied[i].c = &rows[len(rows)-1]
		}
	}
	l.modify(g, e, layer, table, copied, r.affected, view)
	return copied
}

// dependsOn reports whether the effect a depends on the effect b, both having a part in the layer (613.8a): applying b, which gives the hypothetical table,
// would change the existence of a, what it applies to, or what it does to the things it applies to: for a static ability that gives control, who "you" is, its permanent's controller. An effect that has started applies to the same
// objects and exists as it did (613.6): only what a [model.Dynamic] value returns may change then. An effect of a characteristic-defining ability depends
// only on another such one, and another effect not on one (613.8a(c)).
func (l *layerState) dependsOn(g interface {
	layerBoard
	layerViews
}, a, b *layeredEffect, layer cardtext.Layer, table, hypothetical []layeredRow, view *model.View) bool {
	if !a.canDepend(layer) || a.stamp.cda != b.stamp.cda {
		return false
	}
	before := l.reachOn(g, a, table, view)
	existed, affected := before.exists, before.affected
	after := l.reach(g, a, hypothetical, view)
	exists, affectedAfter := after.exists, after.affected
	if existed != exists {
		return true
	}
	if !exists {
		return false
	}
	if !slices.Equal(affected, affectedAfter) {
		return true
	}
	if layer == cardtext.LayerControl && a.source >= 0 && a.parts.In(cardtext.LayerControl) && table[a.source].st.controller != hypothetical[a.source].st.controller {
		return true // what it does: it gives control to its permanent's controller, "you" (613.8a(b), 109.5)
	}
	for _, m := range a.parts.Mods {
		s, ok := m.(cardtext.SetPT)
		if !ok || !s.Reads || m.Layer() != layer {
			continue
		}
		before, after := l.readValues(g, a, s, table, affected, view), l.readValues(g, a, s, hypothetical, affected, view)
		for i := range affected {
			if affected[i] && before[i] != after[i] {
				return true
			}
		}
	}
	return false
}

// reach returns whether the effect exists and the objects it applies to, as the table is: those it started with once it has (613.6),
// otherwise those its text indicates (611.3a), which a static ability's does while its permanent has the ability (604.2). It changes nothing.
func (l *layerState) reach(g interface {
	layerBoard
	layerViews
}, e *layeredEffect, table []layeredRow, view *model.View) reach {
	if e.started {
		return reach{e.exists, e.affected}
	}
	if !slices.ContainsFunc(table[e.source].c.abilities, func(h cardtext.Held) bool { return h.Key == e.key }) {
		return reach{}
	}
	// "you" is the controller of the effect's object as the layers have made it so far (613.1b, 613.8a(b), 109.5): the controller of a permanent or a spell,
	// the would-be caster of a spell being cast (601.3e), the owner of a card elsewhere (108.4a).
	*view = g.View(*view, table[e.source].id, table[e.source].st.controller, table)
	affected := make([]bool, len(table))
	for i, r := range table {
		affected[i] = g.Indicates(e.objects, *view, r.id, r.c, r.st)
	}
	return reach{true, affected}
}

// readValues returns by row of the table what the part reads for each object it applies to, the rows affected, as the table is: the power and toughness a [model.Dynamic] value gives.
// The other rows are left zero, as nothing reads them, and a value may cost much to read: Harmonious Grovestrider's counts the lands on the battlefield each time.
func (l *layerState) readValues(g interface {
	layerBoard
	layerViews
}, e *layeredEffect, s cardtext.SetPT, table []layeredRow, affected []bool, view *model.View) []model.PT {
	*view = g.View(*view, table[e.source].id, table[e.source].st.controller, table)
	values := make([]model.PT, len(table))
	for i, r := range table {
		if affected[i] {
			values[i] = s.PT.At(*view, g.ObjectIn(r.id, r.c, r.st))
		}
	}
	return values
}

// applyPart applies the effect's part in the layer to the table, starting the effect if it hasn't (613.6).
func (l *layerState) applyPart(g interface {
	layerBoard
	layerSeats
	layerViews
}, e *layeredEffect, layer cardtext.Layer, table []layeredRow, view *model.View) {
	if !e.started {
		r := l.reachOn(g, e, table, view)
		e.exists, e.affected, e.started = r.exists, r.affected, true
	}
	if e.exists {
		l.modify(g, e, layer, table, table, e.affected, view)
	}
}

// modify applies the effect's parts in the layer to the rows of the target table that it applies to, as the rows of the table are (611.3a), one part after another
// in the order given (613.6): a part reads the whole table before it modifies any row, so that what it does to a row changes none of the rows it affects.
func (l *layerState) modify(g interface {
	layerBoard
	layerSeats
	layerViews
}, e *layeredEffect, layer cardtext.Layer, table, target []layeredRow, affected []bool, view *model.View) {
	by := e.appliedBy(table)
	for _, m := range e.parts.Mods {
		if m.Layer() != layer {
			continue
		}
		if _, gives := m.(cardtext.Control); gives && !g.InGame(by.you) {
			continue // a control effect of a player who has left the game gives nothing (800.4a, 800.4b)
		}
		var read []model.PT
		if s, ok := m.(cardtext.SetPT); ok && s.Reads {
			read = l.readValues(g, e, s, table, affected, view)
		}
		for i := range target {
			if !affected[i] {
				continue
			}
			if read != nil {
				applyMod(cardtext.Bound(m, read[i]), &target[i].st, target[i].c, by)
			} else {
				applyMod(m, &target[i].st, target[i].c, by)
			}
		}
	}
}

// sampled counts a read in n, one of the counts of [reads], and reports whether [Checks.RecomputeEvery] samples it.
func (l *layerState) sampled(g layerChecks, n *int) bool {
	every, _ := g.Checks()
	if every < 1 {
		return false
	}
	*n++
	return *n%every == 0
}

// recomputeTable compares the table of the battlefield read from the cache with the table computed again: a change to the game that the cache
// isn't told of ([layerState.Changed]), or a static ability's filter that reads what the cache doesn't follow, leaves them different.
func (l *layerState) recomputeTable(g layerGame, cached []layeredRow) {
	_, report := g.Checks()
	fresh := l.Table(g, nil)
	if len(fresh) != len(cached) {
		report(fmt.Errorf("%w: the cached battlefield has %d rows, want %d", errRecomputed, len(cached), len(fresh)))
		return
	}
	listed := listedKeywords()
	for i, r := range fresh {
		if c := cached[i]; c.id != r.id || c.st.controller != r.st.controller || !sameCharacteristics(*c.c, *r.c) {
			report(fmt.Errorf("%w: the cached characteristics of object %d (%s) are %+v, want %+v", errRecomputed, r.id, r.c.name, *c.c, *r.c))
			return
		}
		if listed, want := r.c.keywords&listed, abilitiesKeywords(r.c); listed != want {
			report(fmt.Errorf("%w: the keywords of object %d (%s) index %b of its abilities' keywords, want %b", errRecomputed, r.id, r.c.name, listed, want))
			return
		}
	}
}

// recomputeSummary compares the summary of the generation, read from its cache, with the summary deduced again: the same changes that would leave the table stale leave it stale too.
func (l *layerState) recomputeSummary(g layerSummary, cached summary) {
	if fresh := l.summarize(g); cached != fresh {
		_, report := g.Checks()
		report(fmt.Errorf("%w: the summary is %+v, want %+v", errRecomputed, cached, fresh))
	}
}

// recomputeAlone compares the characteristics of the object computed alone in the state with its row of the table computed with the whole battlefield (613.1):
// a static ability of a permanent that reaches the object's zone, which the summary doesn't count ([cardtext.Face].LayeredReach), leaves them different.
func (l *layerState) recomputeAlone(g layerGame, id ObjectID, st objectState, alone characteristics) {
	if r := rowOf(l.TableIn(g, id, st), id); !sameCharacteristics(alone, *r.c) {
		_, report := g.Checks()
		report(fmt.Errorf("%w: the characteristics of object %d (%s) computed alone in zone %v are %+v, want %+v", errRecomputed, id, r.c.name, st.zone, alone, *r.c))
	}
}

// RecomputeControl compares the controller of each permanent, while the summary says no continuous effect changes one ([summary].control), with the controller layer 2
// makes it (613.1b): a static ability that gives control the catalog doesn't count ([cardtext.Face].Controls) leaves them different. [layerState.Controller] reads the former,
// and [Game.noteControlChanges] doesn't look for what came under another's control (302.6, 506.4); what is said names which of the two is told.
func (l *layerState) RecomputeControl(g layerGame, what string) {
	for _, r := range l.Table(g, nil) {
		if raw := g.Object(r.id).controller; r.st.controller != raw {
			_, report := g.Checks()
			report(fmt.Errorf("%w: %s: object %d (%s) is controlled by player %d with no control effect counted, want player %d", errRecomputed, what, r.id, r.c.name, raw, r.st.controller))
			return
		}
	}
}
