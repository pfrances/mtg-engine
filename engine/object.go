package engine

import (
	"fmt"
	"slices"

	"mtg-engine/model"
)

// card is a physical card in the game, or a token, which isn't one (111.6), indexed by its ID in [Game.cards].
type card struct {
	entry     *entry
	owner     PlayerID // the player who owns it (108.3)
	commander bool     // it is its owner's commander (903.3)
	// token reports whether it is a token (111.1), which an effect creates ([Game.createToken]) and which ceases to exist anywhere but on the battlefield (704.5d).
	token bool
	// copy reports whether it is a copy of a card (707.12), which an effect creates ([Game.copyCard]) and which ceases to exist in a zone other than the stack and the battlefield (704.5e, 707.10a);
	// as a permanent spell resolves, it becomes a token (608.3f).
	copy bool
	// triggerZones are the zones its triggered abilities function in (113.6), and triggerKinds the kinds of events they can trigger on.
	triggerZones model.ZoneSet
	triggerKinds model.EventKinds
	// commandZoneCasts is the number of times its owner cast it from the command zone this game, for the commander tax (903.8).
	commandZoneCasts int
}

// objectState is what the layers read of an object besides its card (613.1): the zone it is in, the face it has up or the form it was cast in
// (712.6, 601.3e), who controls it, whom its text calls "you" (109.5), and what the way it was cast makes it (601.2a), as bestow does (702.103b).
// Every object has one. The spell a player would cast, or a permanent as it would exist on the battlefield (601.3d-e, 614.12), is a state too,
// which the layers compute the same way ([Game.characteristicsIn]). It is comparable, so that it keys what was computed for it.
type objectState struct {
	zone zone // the zone it is in, or was last in once gone; [zonePhasedOut] for a phased-out permanent (702.26b)
	// form is, for a spell or a permanent, the form it has the characteristics of: the alternative characteristics it was cast with (601.3e),
	// or the face that is up (712.6); [model.FormNormal] for the card's own.
	form model.Form
	// controller is the player who controls it (108.4); for a permanent, the player whose permanent it is (110.2).
	controller PlayerID
	// becomes is what the alternative cost the spell was cast for makes it ([model.AlternativeCost.Becomes]), from the time it is put on the stack,
	// which the permanent it becomes keeps (400.7a), until the effect ends (702.103e-f); nil for none.
	becomes *parts
	// copiedFace is the copiable values the permanent got from the copy effect it entered with (613.2a, 707.5), which are the face it has up as far as its abilities go;
	// nil for a permanent that isn't a copy. The rule that made it is not an effect that is stored: the layers apply it in layer 1 to the characteristics of the object like any other,
	// with the timestamp of the object (613.7d).
	// TODO(707.4): a permanent that becomes a copy of another while it stays on the battlefield, with the copy effects after the first.
	copiedFace *face
}

// castRecord is what was chosen and paid as a spell was cast (601.2b-h), or an ability activated (602.2b) or put on the stack (603.3c-d): its modes, targets
// and X, the alternative cost paid and what was sacrificed or chosen to pay, and the replacement effects of the permission it was cast through. It isn't read
// by the layers, so it is no part of the [objectState]. The permanent a spell becomes keeps only the costs paid (400.7d): its X is 0 (107.3m), and it has
// no modes or targets; a copy of a spell would copy it all (707.10). Its slices are read-only once chosen, so shared by clones.
type castRecord struct {
	// modes are the modes chosen (601.2b, 603.3c), by index and in the order printed (700.2d), and targets the targets chosen for each instance of the word
	// "target" in them (601.2c, 603.3d), in order (115.1).
	modes   []int
	targets [][]Target
	x       int // the value announced for X (107.3a)
	// alternativeCost is the alternative cost paid to cast the spell (118.9a, 601.2b); 0 for none.
	alternativeCost model.AlternativeCostKind
	// paid are the objects sacrificed or chosen as an additional cost (601.2b, 601.2h).
	paid []ObjectID
	// lifeSymbols is the number of Phyrexian mana symbols of its cost its caster paid life for (107.4f), which a permanent with compleated reads (702.150a, 400.7d).
	lifeSymbols int
	// replacements are the replacement effects of the permission the spell was cast through, which apply to it while it is that spell (614.1): Kess's.
	replacements []replacementOf[model.ProposedMove]
}

// object is an object in the game (109.1), indexed by its ID in [Game.objects].
// An object stays in the table once it has ceased to exist, so that what it last was can still be read (last known information, 608.2h).
type object struct {
	objectState
	castRecord

	card CardID // 0, no card, for an ability on the stack (405.1)
	// source is the object an ability on the stack comes from (113.7); 0 for a card.
	source ObjectID
	// ability is what an ability on the stack is (113.1c): an ability of its source, or [noAbility]; nil for a card. It is shared, so read-only.
	ability onStack
	// triggering is the time a triggered ability on the stack triggered (603.2c), with what that determined; nil for anything else, and for an ability the engine itself puts on the stack, such as warp's.
	triggering *model.Triggering
	// warped reports whether the card in exile is a warped card (702.185b).
	warped bool
	// gone reports whether the object has ceased to exist: its card moved to another zone, becoming a new object (400.7), or left the game (800.4a).
	gone   bool
	tapped bool
	// loyaltyActivatedTurn is the turn a loyalty ability of the permanent was last activated (606.3); 0 if none has been.
	loyaltyActivatedTurn int
	damage               int // the damage marked on it (120.3e), until the cleanup step (120.6)
	// deathtouched reports whether a source with deathtouch has dealt it damage since state-based actions were last checked (704.5h).
	deathtouched bool
	counters     model.Counters
	// keywordStamps are the timestamps of its keyword counters (613.7c), a kind each, by increasing kind: only layer 6 reads them (613.1f),
	// as the order of the counters that modify power and toughness changes nothing (613.4c).
	keywordStamps []counterStamp
	// stayedOutOfCommandZone reports whether the owner of this commander chose to leave it in the graveyard or exile it was put into (903.9a).
	stayedOutOfCommandZone bool
	// enteredTurn is the turn it came under its controller's control, which a change of control resets ([Game.noteControlChanges]);
	// 0 for a permanent set up as there since before the game began.
	enteredTurn int
	// timestamp is the object's timestamp: the time it entered its zone (613.7d), or, on the battlefield, last became attached or transformed (613.7e, 613.7g; [Game.restamp]).
	// The effects of its static abilities have it too, or the grant's if that is later (613.7a).
	timestamp timestamp
	// lastKnown is what the object was as it left its zone, its last known information (608.2h, 113.7a); nil for an object that hasn't left it, and for an ability on the stack,
	// which has no characteristics of its own.
	// Nothing changes it once it is taken, so a clone of the game shares it.
	lastKnown *characteristics
	// attachedTo is the object the permanent is attached to (303.4b); 0 for none.
	attachedTo ObjectID
	// turnedOver counts the times the permanent has transformed (701.27g); sourceTurnedOver is, for an ability on the stack, the number its source had when it was put there.
	turnedOver, sourceTurnedOver int
	// phased is how the permanent phased out, while it is phased out ([zonePhasedOut]).
	phased phasedOutStatus
}

// Name returns the name of the object (201.1); an object that has ceased to exist keeps the name it last had.
// It returns "" for an ID no object has had.
func (g *Game) Name(id ObjectID) string {
	if !g.known(id) {
		return ""
	}
	return g.characteristics(id).name
}

// Power returns the object's power (208.1), counters included (122.1a); an object that has ceased to exist keeps the power it last had.
// It returns 0 for an ID no object has had.
func (g *Game) Power(id ObjectID) int {
	if !g.known(id) {
		return 0
	}
	return g.characteristics(id).power
}

// Toughness returns the object's toughness (208.1), counters included (122.1a); an object that has ceased to exist keeps the toughness it last had.
// It returns 0 for an ID no object has had.
func (g *Game) Toughness(id ObjectID) int {
	if !g.known(id) {
		return 0
	}
	return g.characteristics(id).toughness
}

// Controller returns the player who controls the object (108.4); an object that has ceased to exist keeps the controller it last had.
// ok is false for an ID no object has had.
func (g *Game) Controller(id ObjectID) (p PlayerID, ok bool) {
	if !g.known(id) {
		return 0, false
	}
	return g.controller(id), true
}

// characteristics holds what an object is (109.3): the characteristics printed on its card, as modified by what applies to it.
// Its abilities are the slice of the card's [face], which every copy of the card shares: it is read-only, so copy it before modifying it.
// They are every ability it has (113.1a), static ones included: one that removes them all leaves none (613.1f), and the effects of its static abilities exist only while it has them (604.2).
type characteristics struct {
	// values are the copiable values the object starts from: those of the face that is up (613.1, 712.6), then copy effects (613.2a) and the back face of a face-down one (708.2) would replace.
	// The layers don't touch them: what an object lost to layer 6 (613.1f) it still has copiable (707.2).
	values *face
	// mv is how its mana value is calculated (202.3).
	mv         mvRule
	name       string
	cost       ManaCost
	supertypes SupertypeSet
	types      TypeSet
	subtypes   model.List[string]
	// keywords are the keyword abilities it has an instance of (702.1): a bit of the set itself, or one of its abilities ([keywordsOf]).
	keywords     KeywordSet
	restrictions RestrictionSet
	abilities    []held
	power        int
	toughness    int
	// colorIndicator is the colors of its color indicator (204.2).
	colorIndicator model.Colors
	// enchant is its enchant ability (702.5a), which an Aura has; nil for none.
	enchant *ObjectFilter
}

// characteristics returns the object's characteristics, the only way the engine reads them: those printed on its card (109.3),
// modified by the continuous effects applying to it and by its counters, in layers (613.1); see [Game.applyLayers].
// An object that has ceased to exist keeps the ones it last had (608.2h).
//
// A static ability's effect applies to whatever its text indicates at the moment (611.3a), and may read other objects: while a permanent on the battlefield
// has one that applies in a layer to an object in the zone of this one ([summary].layered), the characteristics are computed with those of the whole battlefield, in one table (613.1), which
// [Game.battlefieldLayers] keeps for a permanent. Otherwise every effect that applies to it affects a set of objects locked in as it began (611.2c), and the table holds
// the object alone. BenchmarkCharacteristicsUnderDressDown measures the former.
func (g *Game) characteristics(id ObjectID) characteristics {
	o := &g.objects[id]
	if o.ability != nil {
		// An ability on the stack has no characteristics of its own; it goes by the name of its source, which its rules text refers to (201.5).
		return characteristics{name: g.characteristics(o.source).name}
	}
	if o.lastKnown != nil {
		return *o.lastKnown
	}
	return g.characteristicsIn(id, o.objectState)
}

// characteristicsIn returns the characteristics the object has in the state, in layers: its own, or those it would have in another (613.1):
// as the spell a player would cast, on the stack, in a form, for them (601.3d-e), or as a permanent would exist on the battlefield (614.12).
// The continuous effects that exist apply to it as they would there, and its own as the state generates them: what its cast made it, what it copies
// and its keyword counters ([Game.layeredEffects]), and those of the static abilities it has in that zone ([Game.addStatics]).
func (g *Game) characteristicsIn(id ObjectID, st objectState) characteristics {
	if g.alone(id, st) {
		c := g.printed(id, st.form)
		table := [1]layeredRow{{id: id, st: st, c: &c}}
		g.applyResolutionLayers(table[:])
		if testHookAlone != nil {
			testHookAlone(g, id, st, c)
		}
		return c
	}
	if o := &g.objects[id]; o.zone == zoneBattlefield && !o.gone && st == o.objectState {
		return *rowOf(g.battlefieldLayers(), id).c
	}
	return *rowOf(g.tableIn(id, st), id).c
}

// alone reports whether the object's characteristics in the state are computed alone ([Game.characteristicsIn]): no static ability of a permanent applies in a layer
// in its zone ([summary].layered), nor any of its own there, and it copies nothing, becomes nothing and has no keyword counter, so that only the effects of resolutions apply to it.
func (g *Game) alone(id ObjectID, st objectState) bool {
	return !g.summary().layered.Has(st.zone) && !g.copiable(id, st.form).layeredIn.Has(st.zone) && st.becomes == nil && st.copiedFace == nil && !g.objects[id].hasKeywordCounters()
}

// rowOf returns the object's row of the table, which has one.
func rowOf(table []layeredRow, id ObjectID) layeredRow {
	return table[slices.IndexFunc(table, func(r layeredRow) bool { return r.id == id })]
}

// derived is what the game deduces of what the layers read of it, each part at a generation of the game: a part deduced at another generation is stale.
// It is a value: a clone of the game copies it, and deduces nothing again until something changes. What it points at is never modified once deduced,
// so a clone shares it, and a table computed while another one is read, as a static ability's filter reads an object off the battlefield, leaves that one whole.
// None of it is what the game has come to: the fingerprint leaves it out.
type derived struct {
	// generation counts the changes to what the layers read of the battlefield ([Game.layersChanged]).
	generation int
	// layersAt is the generation plus one at which layers, the table of the battlefield, was computed ([Game.battlefieldLayers]); 0 before the first.
	layersAt int
	layers   []layeredRow
	// summaryAt is the generation plus one at which summary was deduced ([Game.summary]); 0 before the first.
	summaryAt int
	summary   summary
	// checks is the tests' own, which the engine never reads: which reads from the caches above they check ([testHookLayerCache], [testHookSummary]),
	// and which characteristics computed alone ([testHookAlone]) or together ([testHookTogether]).
	// A clone copies it, so that it checks the reads its original would.
	checks cacheChecks
}

// cacheChecks is which reads from a game's caches, and of characteristics computed alone or together, the tests check against what is deduced again: one in every from each,
// the reads of which tables, summaries, alone and together count from the first; each read if every is 0 or 1.
type cacheChecks struct {
	every                              int
	tables, summaries, alone, together int
}

// summary tells, for a generation of the game, which of the layers' and the rules' work can be skipped, as nothing in the game calls for it.
// Each part is deduced from the battlefield and the continuous effects as they are, so that a permanent that enters, leaves or turns its other face up
// is counted as what it is now, and nothing keeps a count by hand.
type summary struct {
	// layered are the zones of the objects that the static abilities that apply in a layer (a [model.Continuous] with Mods) of the permanents on the battlefield may affect,
	// as the faces they have up give them after layer 1 (613.2) ([face].layeredReach), the battlefield whenever there is one; every zone if a resolution's effect grants one (613.1f).
	// An object in another zone whose own effects apply in no layer there has its characteristics computed alone ([Game.characteristicsIn]): only what applies to an object
	// changes its row of the table (613.1), and only the effects of resolutions, fixed as they began (611.2c), may apply to it; [testHookAlone] checks it against the table.
	// Counting zones rather than whether such an ability exists pays for itself, measured with go test ./engine -run '^$' -bench 'BenchmarkActionsMidGame|BenchmarkGame/no_clones'
	// -benchmem -benchtime 8x -cpu 1, per op: BenchmarkActionsMidGame went from 1,693 to 645 allocs, BenchmarkGame/no_clones from 305,290 to 157,762.
	layered model.ZoneSet
	// control reports whether a continuous effect changes the controller of a permanent (613.1b): a resolution's, or a static ability's of a permanent on the battlefield
	// ([face].controls). While none does, every permanent is controlled by the player it entered under, and [Game.controller] reads no layer.
	control bool
	// abilities reports whether a resolution's effect adds or removes abilities (613.1f), or the alternative cost a permanent on the battlefield was cast for does (702.103b):
	// while neither does nor layered has the battlefield, each permanent has the static abilities of the face it has up ([Game.staticsInForce]).
	abilities bool
	// grantedTriggers are the kinds of events the triggered abilities an effect may have granted a permanent can trigger on (613.1f, 113.7):
	// those a resolution's effect grants, or a static ability or the alternative cost a permanent on the battlefield was cast for ([Game.possibleSources]).
	grantedTriggers model.EventKinds
}

// summary returns the summary of the game's generation ([summary]), deduced once for each generation ([Game.layersChanged]).
// What it reads changes only where the table of [Game.battlefieldLayers] does ([Game.layersChanged]); the tests check each summary read from the cache ([testHookSummary]).
func (g *Game) summary() summary {
	d := &g.derived
	if d.summaryAt == d.generation+1 {
		if testHookSummary != nil {
			testHookSummary(g, d.summary)
		}
		return d.summary
	}
	s := g.summarize()
	d.summary, d.summaryAt = s, d.generation+1
	return s
}

// summarize deduces the summary of the game as it is.
func (g *Game) summarize() summary {
	var s summary
	for i := range g.effects {
		p := &g.effects[i].parts
		if p.grantsStatics {
			s.layered = model.EveryZone
		}
		s.control = s.control || p.in(layerControl)
		s.abilities = s.abilities || p.loses || p.grants
		s.grantedTriggers |= p.grantsTriggers
	}
	for _, id := range g.battlefield {
		f := g.faceUp(id)
		s.layered |= f.layeredReach
		s.control = s.control || f.controls
		s.grantedTriggers |= f.grantsTriggers
		if p := g.objects[id].becomes; p != nil {
			s.abilities = s.abilities || p.loses || p.grants
			s.grantedTriggers |= p.grantsTriggers
		}
	}
	return s
}

// testHookSummary, if set, is given each summary [Game.summary] reads from its cache rather than deduce: a test checks it, or one in the game's [cacheChecks], against the summary deduced again,
// so that a change to the game that [Game.layersChanged] isn't told of fails on every path that reads the summary, not only where a cached table is read.
// Set and unset together with testHookLayerCache.
var testHookSummary func(g *Game, s summary) //nolint:gochecknoglobals // a test seam, set only by the tests and the benchmarks

// testHookLayerCache, if set, is given each table [Game.battlefieldLayers] reads from its cache rather than compute: a test checks it, or one in the game's [cacheChecks], against
// the table computed again, so that a change to the game that [Game.layersChanged] isn't told of, which would leave the cache stale, fails.
// The tests set it before any game; UncheckedLayerCache unsets it, and testHookSummary, while a benchmark runs: only benchmarks call it, as it is not safe in parallel tests.
var testHookLayerCache func(g *Game, rows []layeredRow) //nolint:gochecknoglobals // a test seam, set only by the tests and the benchmarks

// testHookAlone, if set, is given the characteristics [Game.characteristicsIn] computed for the object alone, in the state: a test checks them, or one in the game's [cacheChecks],
// against its row of the table computed with the whole battlefield, so that a static ability whose effect reaches a zone the [summary] doesn't count ([face].layeredReach)
// fails, and no new mechanic has to remember to join the conditions of computing alone. Set and unset together with testHookLayerCache.
var testHookAlone func(g *Game, id ObjectID, st objectState, c characteristics) //nolint:gochecknoglobals // a test seam, set only by the tests and the benchmarks

// testHookTogether, if set, is given the characteristics [Game.knowTogether] read for an object off the battlefield from the table it shares with the others leaving:
// a test checks them, or one in the game's [cacheChecks], against its row of the table computed for it alone ([Game.tableIn]), as [Game.takeOut] would read it.
// Set and unset together with testHookLayerCache.
var testHookTogether func(g *Game, id ObjectID, c characteristics) //nolint:gochecknoglobals // a test seam, set only by the tests and the benchmarks

// battlefieldLayers returns the table of the characteristics of the permanents on the battlefield, in the order they entered it, with the layers applied
// (613.1): a static ability's effect applies to what its text indicates at that moment (611.3a), which may be any of them. The table is read-only.
//
// It is computed once for each generation of the game, that is until something the layers read of the battlefield changes ([Game.layersChanged]):
// what it reads of an object off the battlefield, the object itself, isn't kept, as an effect's filter reads the permanents as the layers have made
// them so far (TestRule613_8a_StaticGrantReadsTheEffectsItDependsOn), which a table finished for the battlefield no longer shows.
// The cache pays for itself, measured with go test ./engine -bench UnderDressDown -benchmem -run '^$' -count 3 (go1.27.3, 8 threads), per op:
// BenchmarkCharacteristicsUnderDressDownAfterAChange, whose 120 reads follow a permanent tapped, went from ~745 µs, 1,702,155 B and 610 allocs
// to ~9.6 µs, 14,080 B and 7 allocs, computing one table instead of 120; BenchmarkActionsUnderDressDown, from ~2,110 µs, 4,555,710 B and 3,265 allocs
// to ~331 µs, 626,654 B and 1,373 allocs; BenchmarkCastSpellUnderDressDown, from ~572 µs, 1,197,963 B and 778 allocs to ~66 µs, 145,985 B and 208.
func (g *Game) battlefieldLayers() []layeredRow {
	d := &g.derived
	if d.layersAt == d.generation+1 {
		if testHookLayerCache != nil {
			testHookLayerCache(g, d.layers)
		}
		return d.layers
	}
	rows := g.table(nil, g.ownState)
	d.layers, d.layersAt = rows, d.generation+1
	return rows
}

// layersChanged starts a new generation of the game: something [Game.battlefieldLayers] reads has changed, and its table and its summary must be computed again.
// What the layers read of the battlefield changes only where it is called: a permanent entering or leaving it ([Game.putObject], [Game.takeOut]),
// in its state, tapped or attached ([Game.move]), its counters, tapped or untapped, what it is attached to and what its cast made it ([Game.unattach]),
// a continuous effect created or ended, a player leaving the game,
// whom the views of the others no longer count as an opponent ([Game.leave]), a new turn, whose active player the views list first ([Game.beginTurn]).
// A [model.Continuous] reads nothing else. Control is one of the continuous effects it reads: it changes with them.
// What follows from the change that the rules make at once is applied as the batch closes ([Game.settle]), which [Game.unsettled] says is left to do.
// A mutator that has no event to record calls it through [Game.changingLayers], which brackets the change so that its own batch closes; [Game.putObject], [Game.takeOut] and
// [Game.beginTurn] call it themselves, as they are inside the batch of the event they record, [Game.endAt] brackets itself and may be called anywhere, and [Game.leave] is called as a batch closes.
func (g *Game) layersChanged() {
	g.derived.generation++
	g.unsettled = true
}

// changingLayers opens the bracket of a mutator of what the layers read, and returns the function that closes it: [Game.layersChanged], then [Game.endSimultaneous],
// so that the batch of the change closes, and the game settles ([Game.settle]), once the mutator returns, whether or not it records an event, or an action's bracket around it closes it later.
// A mutator that changes what the layers read defers it as it begins, `defer g.changingLayers()()`, so that none tells the layers without bracketing, or brackets without telling them.
func (g *Game) changingLayers() func() {
	g.beginSimultaneous()
	return func() {
		g.layersChanged()
		g.endSimultaneous()
	}
}

// ownState returns the state the object is in.
func (g *Game) ownState(id ObjectID) objectState { return g.objects[id].objectState }

// tableIn returns the table of the characteristics of the permanents on the battlefield, then of the object id in the state, with the layers applied (613.1),
// computed afresh.
func (g *Game) tableIn(id ObjectID, st objectState) []layeredRow {
	return g.table([]ObjectID{id}, func(o ObjectID) objectState {
		if o == id {
			return st
		}
		return g.objects[o].objectState
	})
}

// table returns the table of the characteristics of the permanents on the battlefield and the other objects, each in the state stateOf gives it,
// with the layers applied (613.1).
func (g *Game) table(others []ObjectID, stateOf func(ObjectID) objectState) []layeredRow {
	ids := slices.Clone(g.battlefield)
	for _, id := range others {
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	table := make([]layeredRow, len(ids))
	cs := make([]characteristics, len(ids))
	for i, id := range ids {
		st := stateOf(id)
		cs[i] = g.printed(id, st.form)
		table[i] = layeredRow{id: id, st: st, c: &cs[i]}
	}
	g.applyLayers(table)
	return table
}

// copiable returns the copiable values the object has (707.2) once layer 1 has applied (613.2c): those of the card, or the form it is, or would be, cast in (601.3e, 709.3b, 716.3b, 719.3b),
// or, for a permanent that is a copy and the form it is, the values of the copy effect (613.2a). A split card is its halves combined everywhere but on the stack (709.4), which its definition is.
// What reads the abilities of an object reads these, which the other layers don't change (613.1f).
func (g *Game) copiable(id ObjectID, form model.Form) *face {
	if o := &g.objects[id]; o.copiedFace != nil && form == o.form {
		return o.copiedFace
	}
	return g.faceOf(g.objects[id].card, form)
}

// faceUp returns the face of the object that is up, as it is, [model.FormNormal] for the front one (712.6e). What reads the abilities of an object,
// on the stack or the battlefield, reads this, not its card's front face.
func (g *Game) faceUp(id ObjectID) *face { return g.copiable(id, g.objects[id].form) }

// faceOf returns the face the card has in the form, [model.FormNormal] for itself: its printed values then (601.3e, 712.6).
func (g *Game) faceOf(card CardID, form model.Form) *face {
	e := g.cards[card].entry
	if f, ok := e.form(form); ok {
		return f.face
	}
	return &e.face
}

// mvRule is how an object's mana value is calculated (202.3).
type mvRule int

const (
	// mvOwn is from its own mana cost (202.3), the usual rule: a modal double-faced card's back face (712.6e), a split half on the stack (202.3d).
	mvOwn mvRule = iota
	// mvFront is from the mana cost of its card's front face: the back face of a nonmodal double-faced permanent or spell (202.3b, 712.6b, 712.6d).
	mvFront
	// mvZero is 0: a copy of the back face of a nonmodal double-faced object (202.3b, 712.6d).
	// A copy has the mana cost of the face it copies, which that back face has none of, so the copy is mvOwn and 0 (707.2); nothing gives mvZero yet.
	mvZero
)

// mvRuleOf returns how the mana value of the card is calculated in the form: its front face is the one a nonmodal double-faced card's back face
// has the mana value of (202.3b).
func (g *Game) mvRuleOf(card CardID, form model.Form) mvRule {
	if form == model.FormBackFace && g.cards[card].entry.layout.BackFaceTransformedOnly() {
		return mvFront // 712.6b, 712.6d
	}
	return mvOwn
}

// printed returns the characteristics printed on the object's card (109.3), or on the form it is cast in: what layer 1 starts from (613.1).
func (g *Game) printed(id ObjectID, form model.Form) characteristics {
	return valuesAs(g.faceOf(g.objects[id].card, form), g.mvRuleOf(g.objects[id].card, form))
}

// valuesAs returns the characteristics that are the copiable values of the face (707.2), with the mana value calculated as mv says.
func valuesAs(def *face, mv mvRule) characteristics {
	c := characteristics{
		values:       def,
		mv:           mv,
		name:         def.Name,
		cost:         def.ManaCost,
		supertypes:   def.Supertypes,
		types:        def.Types,
		subtypes:     def.Subtypes,
		keywords:     def.keywords,
		restrictions: def.Restrictions,
		abilities:    def.abilities,
		power:        def.Power,
		toughness:    def.Toughness,
		enchant:      def.Enchant,
	}
	c.colorIndicator = def.ColorIndicator
	return c
}

// controller returns the player who controls the object (108.4), the only way the engine reads it.
// For a permanent it is the controller layer 2 makes it (613.1b); for an object that has ceased to exist, the one it last had.
func (g *Game) controller(id ObjectID) PlayerID {
	o := &g.objects[id]
	if o.zone != zoneBattlefield || o.gone || !g.summary().control {
		return o.controller // raw on purpose: this is where the raw field is read for everything but a permanent under a control effect
	}
	return rowOf(g.battlefieldLayers(), id).st.controller
}

// owner returns the player who owns the object (108.3).
// An ability on the stack isn't a card, so nobody owns it (108.3): owner returns its controller, the player its rules text calls "you" (109.5).
// Rules that treat an ability differently, such as a player leaving the game (800.4a), check [Game.isAbility] rather than its owner.
func (g *Game) owner(id ObjectID) PlayerID {
	o := &g.objects[id]
	if o.ability != nil {
		return o.controller // raw on purpose: an ability is never on the battlefield, so no layer changes its controller
	}
	return g.cards[o.card].owner
}

// isAbility reports whether the object is an ability on the stack (113.1c) rather than a card.
func (g *Game) isAbility(id ObjectID) bool { return g.objects[id].ability != nil }

// kind returns what the object is (109.1), or last was.
func (g *Game) kind(id ObjectID) model.ObjectKind {
	switch o := &g.objects[id]; {
	case o.ability != nil:
		return model.ObjectKindAbility
	case o.zone == zoneBattlefield:
		return model.ObjectKindPermanent
	case o.zone == zoneStack:
		return model.ObjectKindSpell
	default:
		return model.ObjectKindCard
	}
}

// IsGoaded reports whether the object is goaded (701.15b); false for an ID no object has had.
// The designation of an object that has changed zones is dropped as the batch closes (400.7), so the object itself is asked about.
func (g *Game) IsGoaded(id ObjectID) bool {
	if !g.exists(id) {
		return false
	}
	for _, d := range g.designations {
		if d.kind == designationGoaded && d.holder == id {
			return true
		}
	}
	return false
}

// isCommander reports whether the object is its owner's commander (903.3).
func (g *Game) isCommander(id ObjectID) bool { return g.cards[g.objects[id].card].commander }

// hasKeyword reports whether the object has the keyword ability (702).
func (g *Game) hasKeyword(id ObjectID, k Keyword) bool { return g.characteristics(id).keywords.Has(k) }

// totalToxic returns the total toxic value of an object with the characteristics: the sum of the N of its toxic abilities (702.164b).
func (c *characteristics) totalToxic() int {
	if !c.keywords.Has(KeywordToxic) {
		return 0
	}
	total := 0
	for _, h := range c.abilities {
		if k, ok := h.def.(*parameterizedDef); ok && k.Keyword == KeywordToxic {
			total += k.N
		}
	}
	return total
}

// hexproofFrom reports whether an object with the characteristics has "hexproof from" a color among the colors (702.11d); its instances are redundant (702.11h).
func (c *characteristics) hexproofFrom(colors model.Colors) bool {
	if !c.keywords.Has(KeywordHexproofFrom) {
		return false
	}
	return slices.ContainsFunc(c.abilities, func(h held) bool {
		k, ok := h.def.(*parameterizedDef)
		return ok && k.Keyword == KeywordHexproofFrom && k.From&colors != 0
	})
}

// colorsOf returns the colors of the object (105.2): of a spell, or of the source of an ability.
func (g *Game) colorsOf(id ObjectID) model.Colors {
	return g.objectWith(id, g.characteristics(id)).Colors()
}

// isCreature reports whether the object is a creature (302).
func (g *Game) isCreature(id ObjectID) bool { return g.characteristics(id).types.Has(CardTypeCreature) }

// isSummoningSick reports whether the permanent is a creature its controller hasn't controlled continuously since their most recent turn began,
// so that it can't attack nor pay a {T} cost (302.6), unless it has haste (702.10b).
func (g *Game) isSummoningSick(id ObjectID) bool {
	return g.isCreature(id) && !g.hasKeyword(id, KeywordHaste) && !g.players[g.controller(id)].controlledSinceTurnBegan(&g.objects[id])
}

// canBeDestroyed reports whether destroying the object does something: it is a permanent without indestructible (701.8a, 702.12b).
func (g *Game) canBeDestroyed(id ObjectID) bool {
	return g.permanent(id) != nil && !g.hasKeyword(id, KeywordIndestructible)
}

// hasZeroToughness reports whether the object is a creature with toughness 0 or less (704.5f).
// It is put into its owner's graveyard, not destroyed (701.8b).
func (g *Game) hasZeroToughness(id ObjectID) bool {
	c := g.characteristics(id)
	return c.types.Has(CardTypeCreature) && c.toughness <= 0
}

// hasZeroLoyalty reports whether the object is a planeswalker with loyalty 0 (704.5i): its loyalty is the number of loyalty counters on it (306.5c).
// It is put into its owner's graveyard, not destroyed (701.8b).
func (g *Game) hasZeroLoyalty(id ObjectID) bool {
	return g.characteristics(id).types.Has(CardTypePlaneswalker) && g.objects[id].counters.Of(CounterKindLoyalty) <= 0
}

// isLethallyDamaged reports whether the object is a creature that state-based actions destroy:
// one with toughness greater than 0 and lethal damage marked on it (704.5g) or dealt damage by a source with deathtouch (704.5h), unless it is indestructible (702.12b).
func (g *Game) isLethallyDamaged(id ObjectID) bool {
	c := g.characteristics(id)
	o := &g.objects[id]
	return c.types.Has(CardTypeCreature) && g.canBeDestroyed(id) && (o.damage >= c.toughness || o.deathtouched)
}

// destroy destroys the permanents (701.8a), at once ([Game.moveAll]): each goes to its owner's graveyard (404.2) unless a replacement effect says otherwise.
// It reports where each went.
func (g *Game) destroy(ids ...ObjectID) []model.LeftZone {
	return g.moveAll(g.destroying(nil, ids))
}

// destroying appends to ms the moves that destroy the permanents that can be (701.8a): an indestructible one can't (702.12b).
func (g *Game) destroying(ms []zoneMove, ids []ObjectID) []zoneMove {
	for _, id := range ids {
		if g.exists(id) && g.canBeDestroyed(id) {
			ms = append(ms, zoneMove{id: id, enters: objectState{zone: zoneGraveyard}})
		}
	}
	return ms
}

// label returns the object's name for an error message, or its ID if no object has it.
func (g *Game) label(id ObjectID) string {
	if !g.exists(id) {
		return fmt.Sprintf("object %d", id)
	}
	return g.Name(id)
}

// exists reports whether an object with the ID exists, that is is in a zone.
func (g *Game) exists(id ObjectID) bool { return g.known(id) && !g.objects[id].gone }

// known reports whether an object has had the ID, whether it still exists or has ceased to (608.2h).
func (g *Game) known(id ObjectID) bool { return id > 0 && int(id) < len(g.objects) }

// inZone reports whether the object exists in the zone; for a zone each player has their own of (400.1), in player p's.
func (g *Game) inZone(id ObjectID, z zone, p PlayerID) bool {
	if !g.exists(id) || g.objects[id].zone != z {
		return false
	}
	return z.IsShared() || g.owner(id) == p
}

// newCard adds a card the owner owns to the game and returns its ID; it is in no zone until an object of it is put into one.
func (g *Game) newCard(def *entry, owner PlayerID, commander bool) CardID {
	c := card{entry: def, owner: owner, commander: commander}
	for _, f := range def.faces() { // any face it may have up on the stack or the battlefield (712.6e), or as a form (601.3e), has abilities that may trigger
		g.noteTriggers(&c, f)
	}
	g.cards = append(g.cards, c)
	return CardID(len(g.cards) - 1)
}

// noteTriggers notes where the triggered abilities of the face may trigger, for the card that may have it up, or be a copy of it (707.5).
// Those an effect grants a permanent are counted by the [summary] of each generation instead.
func (g *Game) noteTriggers(c *card, f *face) {
	for _, h := range f.abilities {
		a, ok := h.def.(*triggeredDef)
		if !ok {
			continue
		}
		zones, kinds := a.zones, a.t.Kinds()
		c.triggerZones |= zones
		c.triggerKinds |= kinds
		for z := range model.Zone(len(g.triggerKinds)) {
			if zones.Has(z) {
				g.triggerKinds[z] |= kinds
			}
		}
	}
}

// putCard puts a card that is in no zone yet into the zone, on top of it, as a new object under the controller's control, and returns its ID.
// For a zone each player has their own of, it is the owner's. Once the card is in a zone, it moves only through [Game.move].
func (g *Game) putCard(c CardID, z zone, controller PlayerID) ObjectID {
	return g.putObject(object{zone: z, controller: controller, card: c, enteredTurn: g.turn})
}

// putAbility puts the triggered or activated ability of the source on top of the stack under the controller's control (603.3, 602.2a), as an object without any card (405.1), and returns its ID.
// The source is the object that has the ability, which granted it or not (113.7).
func (g *Game) putAbility(source ObjectID, ability onStack, controller PlayerID) ObjectID {
	return g.putObject(object{zone: zoneStack, controller: controller, source: source, ability: ability, enteredTurn: g.turn, sourceTurnedOver: g.objects[source].turnedOver})
}

// putObject adds the new object to the table and on top of its zone, and returns its ID.
func (g *Game) putObject(o object) ObjectID {
	o.timestamp = g.tick()
	g.objects = append(g.objects, o)
	id := ObjectID(len(g.objects) - 1)
	list := g.zoneList(o.zone, g.owner(id))
	*list = append(*list, id)
	if o.zone == zoneBattlefield {
		g.layersChanged()
	}
	return id
}

// zoneNone is where a token is as it is created (111.1), before it enters the battlefield: no zone, so that it enters through [Game.move] as any object does.
const zoneNone zone = 0

// createToken creates a token of the definition under the controller's control, owned by them (111.2), and returns the permanent it becomes; 0 if it doesn't enter
// (111.5, 614.1). The token enters the battlefield as an object does, through [Game.move], so that the replacement effects that apply to its entering do (614.16)
// and what triggers on it entering sees it so (603.6a). Made between [Game.beginSimultaneous] and [Game.endSimultaneous], several tokens are created at once.
func (g *Game) createToken(def *entry, controller PlayerID) ObjectID {
	c := g.newCard(def, controller, false)
	g.cards[c].token = true
	g.objects = append(g.objects, object{zone: zoneNone, controller: controller, card: c, enteredTurn: g.turn, timestamp: g.tick()})
	return g.move(zoneMove{id: ObjectID(len(g.objects) - 1), enters: objectState{zone: zoneBattlefield, controller: controller}}).Became
}

// zoneMove is a zone change to make (400.7): the object, the zone it is put into, on top, and what it is as it enters there.
// A new object a zone change creates is made as it enters, before the events of the move are recorded, so that what triggers on it entering,
// and looks back at it then, sees it as it is (603.6a, 603.10).
type zoneMove struct {
	id ObjectID
	// enters is the state it enters in (400.7): the zone it is put into and, on the battlefield or the stack, who controls it (108.4, 110.2), the form it has
	// (a prototyped spell becomes a prototyped permanent, 719.3b; a land enters with the face played up, 712.9) and what its cast made it (702.103b), which the
	// permanent a spell becomes keeps (400.7a). In another zone, an object is its owner's and itself (108.4a, 400.3), whatever it says.
	enters objectState
	// cast is the record of the spell's cast it enters with: the spell put on the stack has the choices made casting it (601.2b-h), and the permanent it becomes
	// the costs paid (400.7d). It is dropped in another zone.
	cast     castRecord
	tapped   bool     // it enters the battlefield tapped (110.5b), as the instruction says: "put it onto the battlefield tapped"
	attachTo ObjectID // it enters the battlefield attached to that permanent, as an Aura spell resolving does (303.4b, 608.3c); 0 for an Aura has its player choose (303.4f)
	bottom   bool     // it is put on the bottom of its owner's library rather than on top (401.4)
	// ofPhasedOut reports that a rule that mentions phased-out permanents moves this one (800.4a, 702.26n); [Game.move] moves no other phased-out object (702.26b).
	ofPhasedOut bool
}

// move makes the zone change, as the replacement effects that apply to it make it ([replace]), and returns what really happened (400.7): the object that left,
// the new object it became, the zone it came from, and the zone it actually went to, which a replacement effect may have changed: a card with "If [this] would be put
// into a graveyard from anywhere, exile it instead", or a spell cast through a permission that exiles it instead, as Kess's, goes to its owner's exile (614.1a).
// Every zone change goes through it or [Game.moveAll]; an object that ceases to exist without moving goes through [Game.removeObject].
//
// It records the zone change as two events of one batch, one for the object that left and one for the object it became; several moves made between
// [Game.beginSimultaneous] and [Game.endSimultaneous] are one event (603.10a, 614.12b). A permanent that leaves the battlefield leaves combat (506.4).
//
// An object that doesn't move returns the zero LeftZone: one that has ceased to exist, its card being another object now (400.7),
// a token that has left the battlefield (111.8), a phased-out permanent, which nothing can affect (702.26b), and an Aura that can't enter attached, which stays where it is
// ([Game.attachingAsItEnters]); a move a replacement skips (614.6) will too.
// A token created enters through it as well, from no zone ([Game.createToken], 614.16): it records only the entering.
// It is the lone-move form of [Game.moveAll], with its steps: proposed ([Game.proposeMove]), replaced through the one replacement process ([replace]), then made
// ([Game.performMove]), in one batch as [Game.moveAll] makes them; it saves the allocations of a batch of one.
func (g *Game) move(m zoneMove) model.LeftZone {
	p, ok := g.proposeMove(m)
	if !ok {
		return model.LeftZone{}
	}
	g.beginSimultaneous()
	defer g.endSimultaneous()
	p.event = replace(g, g.replacingMove(m, p.event))
	return g.performMove(p)
}

// moveAll makes the zone changes at once, as one event (608.2f, 603.10a), each as [Game.move] makes it, and returns what really happened, in their order.
// The replacement effects of all of them are applied before any is made, the choices players make for them in APNAP order (616.1, 101.4, [replaceAll]):
// when a spell returns the commanders of several players to their owners' hands, the active player chooses first whether theirs goes to the command zone (903.9b).
// An object given more than once moves once, with one LeftZone: once it has moved it is a new object, and the one given is gone (400.7), as a permanent
// both the legend rule and its toughness of 0 put into the graveyard (704.3).
//
// From the replacement effects read before them (614.4) to their events recorded, one batch (603.10a, 614.12b): the counters a permanent enters with read the replacements
// of the same battlefield as its zone change (614.12). The game settles as the batch closes.
func (g *Game) moveAll(ms []zoneMove) []model.LeftZone {
	if len(ms) == 0 {
		return nil
	}
	given := func(i int) bool {
		return slices.ContainsFunc(ms[:i], func(o zoneMove) bool { return o.id == ms[i].id })
	}
	g.beginSimultaneous()
	defer g.endSimultaneous()
	proposed := make([]proposedMove, len(ms))
	events := make([]replacementProcess[model.ProposedMove], len(ms))
	for i, m := range ms {
		if p, ok := g.proposeMove(m); ok && !given(i) {
			proposed[i], events[i] = p, g.replacingMove(m, p.event)
		}
	}
	replaceAll(g, events)
	together := movingTogether(proposed)
	g.knowTogether(together)
	moved := make([]model.LeftZone, 0, len(ms))
	for i := range proposed {
		switch {
		case proposed[i].m.id != 0:
			proposed[i].event = events[i].e
			moved = append(moved, g.performMove(proposed[i]))
		case !given(i):
			moved = append(moved, model.LeftZone{})
		}
	}
	g.forgetThoseThatStayed(together)
	return moved
}

// movingTogether returns the objects of a batch of zone changes that move, which leave their zones together, so that each is known as it was with all of them still there
// (608.2h, 603.10a).
func movingTogether(proposed []proposedMove) []ObjectID {
	var ids []ObjectID
	for i := range proposed {
		if proposed[i].m.id != 0 {
			ids = append(ids, proposed[i].m.id)
		}
	}
	return ids
}

// proposedMove is a zone change that would happen (614.6): the move to make, the zone its object is in, and the event the replacement effects modify.
type proposedMove struct {
	m     zoneMove
	from  zone
	event model.ProposedMove
}

// proposeMove returns the zone change that would happen for the move, and false for an object that doesn't move: one that has ceased to exist, a phased-out permanent
// a rule that mentions phased-out permanents doesn't move (702.26b), or a token that has left the battlefield (111.8), which stays where it is until it ceases to exist.
func (g *Game) proposeMove(m zoneMove) (proposedMove, bool) {
	id := m.id
	if !g.exists(id) || g.objects[id].zone == zonePhasedOut && !m.ofPhasedOut {
		return proposedMove{}, false
	}
	from := g.objects[id].zone
	if from != zoneNone && from != zoneBattlefield && g.cards[g.objects[id].card].token {
		return proposedMove{}, false
	}
	event := model.ProposedMove{Object: id, From: seenZone(from), To: m.enters.zone, Controller: g.controllerIn(id, m.enters.zone, m.enters.controller), Tapped: m.tapped, Bottom: m.bottom}
	return proposedMove{m: m, from: from, event: event}, true
}

// performMove makes the zone change as the replacement effects have modified it, and returns what really happened ([Game.move]).
// The rules see it come from no zone for a phased-out permanent, so that nothing triggers on it leaving the battlefield (702.26d).
func (g *Game) performMove(pm proposedMove) model.LeftZone {
	m, from, p := pm.m, pm.from, pm.event
	id, seen, to := m.id, seenZone(from), p.To
	m.enters.zone, m.enters.controller = to, p.Controller
	if to != zoneBattlefield && to != zoneStack {
		m.enters, m.cast = objectState{zone: to, controller: g.owner(id)}, castRecord{} // 108.4a, 400.3, 400.7
	}
	if left, enters := g.attachingAsItEnters(&m); !enters {
		return left
	}
	if to == zoneBattlefield && p.AsCopy != nil {
		m.enters.copiedFace = g.copiedFace(p.AsCopy)
	}
	if to == zoneBattlefield && g.cards[g.objects[id].card].copy {
		g.cards[g.objects[id].card].copy, g.cards[g.objects[id].card].token = false, true // 608.3f: a copy of a permanent spell becomes a token as it is put onto the battlefield
	}
	g.takeOut(id)
	if from == zoneNone && to != zoneBattlefield {
		return model.LeftZone{} // 111.5: a token that doesn't enter the battlefield isn't created
	}
	o := object{objectState: m.enters, castRecord: m.cast, card: g.objects[id].card, enteredTurn: g.turn}
	if to == zoneBattlefield {
		o.tapped = p.Tapped
	}
	moved := g.putObject(o)
	if o.copiedFace != nil {
		g.noteTriggers(&g.cards[o.card], o.copiedFace)
	}
	if to == zoneLibrary && p.Bottom {
		library := g.zoneList(zoneLibrary, g.owner(moved))
		copy((*library)[1:], (*library)[:len(*library)-1])
		(*library)[0] = moved // 401.4
	}
	if to == zoneBattlefield {
		g.entersWithCounters(moved, p.Counters)
	}
	if to == zoneBattlefield && m.attachTo != 0 {
		g.attach(moved, m.attachTo) // 303.4b, 701.3a; what can't be attached enters unattached (301.5e, 303.4h). It ticks the clock again (613.7e), harmless: the Aura only receives a later timestamp than it entered with, before anything reads it
	}
	left := model.LeftZone{Object: id, Became: moved, From: seen, To: to}
	if from != zoneNone {
		g.record(left) // a token being created leaves nothing
	}
	g.record(model.EnteredZone{Object: moved, Was: id, From: seen, To: to})
	return left
}

// entersWithCounters has the permanent that entered put on itself the counters it enters with (614.1c, 122.6), at once, through the replacement effects that apply
// to counters put on it (122.6a): its controller puts them. They are those the replacement effects of its entering gave it, and, for a planeswalker, as many loyalty counters
// as its printed loyalty (306.5b); with compleated, two fewer for each Phyrexian mana symbol of its cost its caster paid life for (702.150a).
func (g *Game) entersWithCounters(id ObjectID, c model.Counters) {
	if f := g.faceUp(id); f.Types.Has(CardTypePlaneswalker) {
		n := f.Loyalty
		if g.hasKeyword(id, KeywordCompleated) {
			n -= compleatedLoyalty * g.objects[id].lifeSymbols
		}
		c = c.With(CounterKindLoyalty, c.Of(CounterKindLoyalty)+n)
	}
	if !c.IsZero() {
		g.putCountersOn(g.controller(id), id, c)
	}
}

// compleatedLoyalty is the loyalty a Phyrexian mana symbol paid with life takes from what a planeswalker with compleated enters with (702.150a).
const compleatedLoyalty = 2

// controllerIn returns who controls the object put into the zone: the player given on the battlefield or the stack (108.4, 110.2), its owner elsewhere (108.4a, 400.3).
func (g *Game) controllerIn(id ObjectID, z zone, controller PlayerID) PlayerID {
	if z != zoneBattlefield && z != zoneStack {
		return g.owner(id)
	}
	return controller
}

// removeObject has the object cease to exist without moving to another zone: it leaves the game (800.4a), or it is an ability that leaves the stack (608.2n).
// It records the change as an event, whose new object and destination are 0, and whose origin is 0 for a phased-out permanent, so that nothing triggers on it (702.26k).
// A permanent leaves combat too (506.4).
func (g *Game) removeObject(id ObjectID) {
	from := g.objects[id].zone
	g.beginSimultaneous() // it leaves and the event is recorded as one
	defer g.endSimultaneous()
	g.takeOut(id)
	g.record(model.LeftZone{Object: id, From: seenZone(from)})
}

// takeOut takes the object out of its zone, so that it ceases to exist (400.7). What it was as it left, from whatever zone, is kept as its last known information (608.2h),
// so that the effects that applied to it no longer change it once they end, and those that begin later never do. A permanent leaves combat too (506.4),
// and what is attached to it becomes unattached as the event ends ([Game.unattachFromLeft], 701.3d).
func (g *Game) takeOut(id ObjectID) {
	if g.objects[id].zone == zoneNone {
		g.objects[id].gone = true
		return
	}
	if o := &g.objects[id]; o.ability == nil && o.lastKnown == nil { // one that leaves with others is known already ([Game.knowTogether])
		g.know(id)
	}
	o := &g.objects[id]
	list := g.zoneList(o.zone, g.owner(id))
	*list = slices.DeleteFunc(*list, func(b ObjectID) bool { return b == id })
	o.gone = true
	if o.zone == zoneBattlefield {
		g.combat.removeFromCombat(id)
		g.leftHosts = append(g.leftHosts, id)
		g.layersChanged()
	}
}

// know keeps what the object is now as its last known information (608.2h), as it is about to leave its zone: its characteristics ([Game.knowAs]).
func (g *Game) know(id ObjectID) { g.knowAs(id, g.characteristics(id)) }

// knowAs keeps the characteristics as the object's last known information (608.2h), with, for a permanent, the controller the layers give it now (613.1b),
// or, phased out, the one it would phase in under (702.26d), written to the raw field, which is what a gone object's controller reads.
func (g *Game) knowAs(id ObjectID, c characteristics) {
	if z := g.objects[id].zone; z == zoneBattlefield {
		g.objects[id].controller = g.controller(id)
	} else if z == zonePhasedOut {
		g.objects[id].controller = g.phasedOutController(id)
	}
	g.objects[id].lastKnown = g.keepLastKnown(c)
}

// knowTogether keeps the last known information of objects that leave together, as each was with all of them still there (608.2h, 603.10a): before the first leaves,
// as [Game.takeOut] would one by one. The permanents read the table of the battlefield, which stays as it is until the first leaves; the objects of other zones
// whose characteristics read it share one table, computed once rather than as each leaves, which [testHookTogether] checks against the table of each.
// A single object is known here too, before what happens between this and its leaving, as the end of the effects that leave the game with its owner (800.4a).
func (g *Game) knowTogether(ids []ObjectID) {
	var eachRoom, tabledRoom [4]ObjectID // most batches are a few objects: no allocation for them
	each, tabled := eachRoom[:0], tabledRoom[:0]
	for _, id := range ids {
		if o := &g.objects[id]; o.ability == nil && o.zone != zoneNone && o.lastKnown == nil {
			if o.zone == zoneBattlefield || g.alone(id, o.objectState) {
				each = append(each, id)
			} else {
				tabled = append(tabled, id)
			}
		}
	}
	var table []layeredRow
	if len(tabled) > 0 {
		table = g.table(tabled, g.ownState) // before a permanent's controller is written down
	}
	for _, id := range each {
		g.know(id)
	}
	for _, id := range tabled {
		c := *rowOf(table, id).c
		if testHookTogether != nil {
			testHookTogether(g, id, c)
		}
		g.knowAs(id, c)
	}
}

// forgetThoseThatStayed drops the last known information [Game.knowTogether] kept of those of the objects that didn't leave their zones after all: an Aura put onto
// the battlefield with nothing it can enchant stays where it is (303.4g), the object it was, which the effects that apply to it go on changing.
// It holds for objects outside the battlefield, the only ones that can stay today: of a permanent, [Game.knowAs] has also written the controller the layers gave it
// to the raw field, which this doesn't put back, so that a permanent whose zone change a replacement skips (614.6) would keep it once the effect that gave it ends.
func (g *Game) forgetThoseThatStayed(ids []ObjectID) {
	for _, id := range ids {
		if o := &g.objects[id]; !o.gone {
			o.lastKnown = nil
		}
	}
}

// lastKnownBlock is how many objects' last known information a game allocates room for at once: objects cease to exist at every zone change.
const lastKnownBlock = 64

// keepLastKnown returns where the characteristics are kept as the last known information of an object that ceases to exist, which nothing changes afterwards.
func (g *Game) keepLastKnown(c characteristics) *characteristics {
	if len(g.lastKnownFree) == 0 {
		g.lastKnownFree = make([]characteristics, lastKnownBlock)
	}
	kept := &g.lastKnownFree[0]
	*kept = c
	g.lastKnownFree = g.lastKnownFree[1:]
	return kept
}

// listedByOwner reports whether the game keeps a list of the zone for each player, of the objects they own, which [Game.zoneList] returns:
// the zones each player has their own of (400.1), and the command zone, which all players share but which the game keeps by owner.
// The phased-out permanents are one list for all players ([zonePhasedOut]).
func listedByOwner(z zone) bool { return z != zonePhasedOut && (!z.IsShared() || z == zoneCommand) }

// zoneList returns the list of the objects in the zone, the top one last; for a zone the game keeps by owner (see [listedByOwner]), the owner's.
func (g *Game) zoneList(z zone, owner PlayerID) *[]ObjectID {
	pl := &g.players[owner]
	switch z {
	case zoneLibrary:
		return &pl.library
	case zoneHand:
		return &pl.hand
	case zoneGraveyard:
		return &pl.graveyard
	case zoneCommand:
		return &pl.commandZone
	case zoneBattlefield:
		return &g.battlefield
	case zoneStack:
		return &g.stack
	case zoneExile:
		return &g.exile
	case zonePhasedOut:
		return &g.phasedOut
	default:
		return nil
	}
}

// setTapped taps or untaps the permanent (701.26a); every change to whether a permanent is tapped goes through it.
func (g *Game) setTapped(id ObjectID, tapped bool) {
	defer g.changingLayers()() // an effect's filter may read it
	g.objects[id].tapped = tapped
}

// permanent returns the permanent with the ID, or nil if no object with that ID is on the battlefield.
func (g *Game) permanent(id ObjectID) *object {
	if !g.exists(id) || g.objects[id].zone != zoneBattlefield {
		return nil
	}
	return &g.objects[id]
}

// permanentControlledBy returns the permanent with the ID if player p controls it, or nil.
func (g *Game) permanentControlledBy(p PlayerID, id ObjectID) *object {
	if perm := g.permanent(id); perm != nil && g.controller(id) == p {
		return perm
	}
	return nil
}

// permanentsControlledBy returns the permanents player p controls, in the order they entered the battlefield.
func (g *Game) permanentsControlledBy(p PlayerID) []ObjectID {
	var ids []ObjectID
	for _, id := range g.battlefield {
		if g.controller(id) == p {
			ids = append(ids, id)
		}
	}
	return ids
}
