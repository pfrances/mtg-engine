// Package layers computes the characteristics and controller of the objects of a game in layers (613), and keeps the order of timestamps they apply in (613.7)
// and what it deduced of the game, and counts the changes to what it reads. It asks the game for what it reads of it through the interfaces it declares.
package layers

import (
	"slices"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Layers is the layers of a game (613): what they keep of it, which is the clock of the timestamp order (613.7), the count of its changes, the facts its effects have
// read and what was deduced of the game for a generation of it, and the algorithm that computes characteristics. What they read of the game, they ask it through a [game]; the writer of anything
// a card's view may read tells them ([Layers.Changed]).
type Layers struct {
	// clock is the last timestamp given ([Layers.Tick]).
	clock cardtext.Timestamp
	// changes counts the changes to what the layers read for the battlefield ([Layers.Changed]): between two changes, the game is at one generation, which the count names.
	changes int
	// read are the facts the effects have read since the last change, a change of which starts a new generation too ([Layers.ChangedIfRead]).
	read Fact
	// derived is what the layers deduce of what they read, for the generation it was deduced at.
	derived derived
	// underWay is what the computations of tables under way share, none between two acts.
	underWay underWay
}

// reads counts, from the game's start, the reads of each cache and fast path of the layers the game's checks sample (engine's Checks.RecomputeEvery): the table of the battlefield and the summary
// read from their caches ([Layers.BattlefieldLayers], [Layers.Summary]), the characteristics computed alone ([Layers.CharacteristicsIn]), a permanent's
// controller read without the layers ([Layers.Controller]), and a card found to have nothing to activate without its characteristics ([Layers.MayHaveActivation]).
type reads struct {
	tables, summaries, alone, controllers, activations int
}

// derived is what the layers deduce of what they read of the game, each part at a generation of it: a part deduced at another generation is stale.
// It is a value: a clone of the game copies it, and deduces nothing again until something changes. What it points at is never modified once deduced,
// so a clone shares it, and a table computed while another one is read, as a static ability's filter reads an object off the battlefield, leaves that one whole.
// None of it is what the game has come to: the fingerprint leaves it out.
type derived struct {
	// layersAt is the generation plus one at which layers, the table of the battlefield, was computed ([Layers.BattlefieldLayers]); 0 before the first.
	layersAt int
	layers   []Row
	// summaryAt is the generation plus one at which summary was deduced ([Layers.Summary]); 0 before the first.
	summaryAt int
	summary   Summary
	// reads counts the reads from the caches above, and of the fast paths, that the game's checks sample.
	// A clone copies it, so that it checks the reads its original would.
	reads reads
}

// Summary tells, for a generation, which of the layers' and the triggers' work can be skipped, as nothing in the game calls for it.
// Each part is deduced from the battlefield, the emblems and the continuous effects as they are, so that a permanent that enters, leaves or turns its other face up
// is counted as what it is now, and nothing keeps a count by hand. The graveyard cards that affect other objects from there ([graveyardSources]) count as the emblems do.
type Summary struct {
	// Layered are the zones of the objects that the static abilities that apply in a layer (a [model.Continuous] with Mods) of the permanents on the battlefield and of the emblems may affect,
	// and of the graveyard cards that affect other objects from there ([graveyardSources]), as the faces they have up give them after layer 1 (613.2) ([cardtext.Face].LayeredReach), the battlefield whenever there is one; and, for each static ability a resolution's effect grants, the battlefield and the zones it may affect (613.1f, [cardtext.Parts].GrantsStatics).
	// An object in another zone whose own effects apply in no layer there has its characteristics computed alone ([Layers.CharacteristicsIn]): only what applies to an object
	// changes its row of the table (613.1), and only the effects of resolutions, fixed as they began (611.2c), may apply to it; the game's checks compare it with the table.
	// Counting zones rather than whether such an ability exists pays for itself, measured with go test ./engine (in ./sim since #248) -run '^$' -bench 'BenchmarkActionsMidGame|BenchmarkGame/no_clones'
	// -benchmem -benchtime 8x -cpu 1, per op: BenchmarkActionsMidGame went from 1,693 to 645 allocs, BenchmarkGame/no_clones from 305,290 to 157,762.
	Layered model.ZoneSet
	// Control reports whether a continuous effect changes the controller of a permanent (613.1b): a resolution's, or a static ability's of a permanent on the battlefield or of an emblem
	// ([cardtext.Face].Controls). While none does, every permanent is controlled by the player it entered under, and [Layers.Controller] reads no layer.
	Control bool
	// GrantedTriggers are the kinds of events the triggered abilities an effect may have granted a permanent or a spell can trigger on (613.1f, 113.7):
	// those a resolution's effect grants, a static ability of a permanent on the battlefield or of an emblem, or the alternative cost such a permanent was cast for (triggering's possibleSources).
	GrantedTriggers model.EventKinds
	// Activations are the zones in which an activated ability an effect may grant functions (613.1f, 113.6): a resolution's effect, or a static ability of an emblem or of a permanent
	// on the battlefield ([cardtext.Face].GrantsActivations). [Layers.MayHaveActivation] reads it.
	Activations model.ZoneSet
}

// Tick returns a new timestamp, later than every one given before: the one clock of the game. An object receives one as it enters a zone (613.7d)
// and a new one as it becomes attached (613.7e), transforms (613.7g) or is turned face up (613.7f);
// a counter as it is put on an object (613.7c); a continuous effect as a resolution creates it (613.7b).
func (l *Layers) Tick() cardtext.Timestamp {
	l.clock++
	return l.clock
}

// Latest returns the last timestamp given, which every one given from now on is later than.
func (l *Layers) Latest() cardtext.Timestamp { return l.clock }

// Fingerprint writes what the layers keep of the game that the fingerprint tells: the clock. What they deduced is no part of what the game has come to,
// nor is how many changes it took.
func (l *Layers) Fingerprint(w fingerprintWriter) { w.Num(int(l.clock)) }

// Changed tells the layers that something they read for the battlefield has changed, which starts a new generation: its table and its summary must be computed again,
// and the game settles what the rules make of the change at once (engine's event batch), as the count differs from the one it last settled at ([Layers.Changes]).
// What the layers read for the battlefield changes only where this is called: an emblem put into the command zone, a permanent entering it, in its state, tapped or attached, leaving it, phasing in or out,
// another face of it turned up, its counters, tapped or untapped, what it is attached to and what its cast made it, a continuous effect created or ended,
// a player getting poison counters, a player leaving the game, whom the views of the others no longer count as an opponent, a new turn, whose active player the views list first, a new monarch,
// a card entering or leaving a graveyard. What a [model.Continuous] may read besides changes often, and is told only once it was read: a [Fact] ([Layers.ChangedIfRead]).
// Control is one of the continuous effects it reads: it changes with them.
//
// The game settles as a batch of events closes, so one must close after each call: whoever makes the change brackets it and calls this before the bracket ends,
// or records an event after it, as a turn beginning does with its first step. An act that ends with a change not settled is told to the game's checks (engine's Checks.Report).
func (l *Layers) Changed() {
	l.changes++
	l.read = 0 // nothing is computed of the new generation
}

// Suppose has read see the game as it sets it for the while: read may change what the layers read, as tapping permanents does, and must put it back before it returns,
// with nothing else changed, no event recorded and nothing settled. The layers compute what it reads afresh, then are as they were, but for the reads they counted.
func (l *Layers) Suppose(read func()) {
	before := *l
	l.changes++
	read()
	before.derived.reads = l.derived.reads
	*l = before
}

// Changes returns how many changes the layers were told of ([Layers.Changed]), by which the game tells whether one happened since it last settled.
func (l *Layers) Changes() int { return l.changes }

// Characteristics returns the object's characteristics, the only way the engine reads them: those printed on its card (109.3),
// modified by the continuous effects applying to it and by its counters, in layers (613.1); see [Layers.applyLayers].
// An object that has ceased to exist keeps the ones it last had (608.2h).
//
// A static ability's effect applies to whatever its text indicates at the moment (611.3a), and may read other objects: while a permanent on the battlefield, or an emblem,
// or a graveyard card ([graveyardSources]),
// has one that applies in a layer to an object in the zone of this one ([Summary].Layered), the characteristics are computed with those of the whole battlefield, in one table (613.1), which
// [Layers.BattlefieldLayers] keeps for a permanent. Otherwise every effect that applies to it affects a set of objects locked in as it began (611.2c), and the table holds
// the object alone. BenchmarkCharacteristicsUnderDressDown measures the former.
func (l *Layers) Characteristics(g game, id model.ObjectID) (c Characteristics) {
	o := g.Layered(id)
	if o.IsAbility {
		// An ability on the stack has no characteristics of its own; it goes by the name of its source, which its rules text refers to (201.5).
		return Characteristics{Name: l.Characteristics(g, o.Source).Name}
	}
	if o.LastKnown != nil {
		return *o.LastKnown
	}
	l.compute(g, id, o, o.ObjectState, &c)
	return c
}

// CharacteristicsIn returns the characteristics the object has in the state, in layers: its own, or those it would have in another (613.1):
// as the spell a player would cast, on the stack, in a form, for them (601.3d-e), or as a permanent would exist on the battlefield (614.12).
// The continuous effects that exist apply to it as they would there, and its own as the state generates them: what its cast made it, what it copies
// and its keyword counters ([Layers.layeredEffects]), and those of the static abilities it has in that zone ([Layers.addStatics]).
func (l *Layers) CharacteristicsIn(g game, id model.ObjectID, st ObjectState) (c Characteristics) {
	l.compute(g, id, g.Layered(id), st, &c)
	return c
}

// compute is [Layers.CharacteristicsIn] of the object o, which has the ID, written into c. The struct is large: returned through one more frame than the reads of
// the game passed it through, it was copied once more at each read, and BenchmarkCharacteristics took 19% longer than before the layers were a type, against 6% as it is
// (the least of 40 runs of go test ./engine -run '^$' -bench '^BenchmarkCharacteristics$' -cpu 1 -benchtime 20ms each, interleaved).
func (l *Layers) compute(g game, id model.ObjectID, o *Object, st ObjectState, c *Characteristics) {
	if l.underWay.depth > 0 { // asked first, as most reads are made outside a computation and the call copies the state: it took BenchmarkCharacteristics 9% longer
		if soFar := l.underWay.read(id, st); soFar != nil {
			*c = *soFar
			return
		}
	}
	if l.computedAlone(g, id, o, st) {
		*c = o.printed(st.Form)
		table := [1]Row{{ID: id, State: st, Characteristics: c}}
		l.applyResolutionLayers(g, table[:])
		if l.sampled(g, &l.derived.reads.alone) {
			l.recomputeAlone(g, id, st, *c)
		}
		return
	}
	if o.Zone == model.ZoneBattlefield && !o.CeasedToExist && st == o.ObjectState {
		*c = *RowOf(l.BattlefieldLayers(g), id).Characteristics
		return
	}
	*c = *RowOf(l.TableIn(g, id, st), id).Characteristics
}

// Alone reports whether the object's characteristics in the state are computed alone ([Layers.CharacteristicsIn]): no static ability of a permanent, an emblem or a graveyard card applies in a layer
// in its zone ([Summary].Layered), nor any of its own there, and it copies nothing, becomes nothing and has no keyword counter, so that only the effects of resolutions apply to it.
func (l *Layers) Alone(g summaryGame, id model.ObjectID, st ObjectState) bool {
	return l.computedAlone(g, id, g.Layered(id), st)
}

// computedAlone is [Layers.Alone] of the object o, which has the ID.
func (l *Layers) computedAlone(g summaryGame, id model.ObjectID, o *Object, st ObjectState) bool {
	return !l.Summary(g).Layered.Has(st.Zone) && !l.Copiable(g, id, st.Form).LayeredIn.Has(st.Zone) && st.Becomes == nil && st.CopiedFace == nil && len(l.keywordStamps(o, st)) == 0
}

// MayHaveActivation reports whether the object may have an activated ability that functions in the zone it is in (113.6). It is false only for a card outside the battlefield
// whose face has none there and grants none, while no effect grants one that functions there ([Summary].Activations): a player's cards can then be asked what
// they can activate without computing the characteristics of most of them, and the game's checks compare the answer with those characteristics.
// It pays for itself: scripts/bench.sh, on the games the skip leaves as they were, went from 154,461 to 146,402 allocs per BenchmarkGame/no_clones and from 208,372
// to 197,358 per BenchmarkGame/clones, since the layers compute nothing for
// the cards in hand it skips.
func (l *Layers) MayHaveActivation(g game, id model.ObjectID) bool {
	o := g.Layered(id)
	if o.Zone == model.ZoneBattlefield {
		return true // a permanent's abilities are those the layers give it, whose table is kept ([Layers.BattlefieldLayers])
	}
	f := l.FaceUp(g, id)
	if (f.ActivatedIn | f.GrantsActivations | l.Summary(g).Activations).Has(o.Zone) {
		return true
	}
	if l.sampled(g, &l.derived.reads.activations) {
		l.recomputeActivations(g, id, o.Zone)
	}
	return false
}

// HasKeyword reports whether the object has the keyword ability (702).
func (l *Layers) HasKeyword(g game, id model.ObjectID, k model.Keyword) bool {
	return l.Characteristics(g, id).Keywords.Has(k)
}

// Controller returns the player who controls the object (108.4), the only way the engine reads it.
// For a permanent it is the controller layer 2 makes it (613.1b); for an object that has ceased to exist, or is about to and is known already ([Object.LastKnown]),
// the one it last had (608.2h).
func (l *Layers) Controller(g game, id model.ObjectID) model.PlayerID {
	o := g.Layered(id)
	if o.LastKnown != nil {
		return o.LastKnownController
	}
	if o.Zone != model.ZoneBattlefield || o.CeasedToExist {
		return o.Controller // raw on purpose: this is where the raw controller is read for everything but an object already known or a permanent under a control effect
	}
	if !l.Summary(g).Control {
		if l.sampled(g, &l.derived.reads.controllers) {
			l.RecomputeControl(g, "the controller read without the layers")
		}
		return o.Controller // raw on purpose, as above
	}
	return RowOf(l.BattlefieldLayers(g), id).State.Controller
}

// ControllerIn returns who controls the object put into the zone: the player given on the battlefield or the stack (108.4, 110.2), its owner elsewhere (108.4a, 400.3).
func (l *Layers) ControllerIn(g board, id model.ObjectID, z model.Zone, controller model.PlayerID) model.PlayerID {
	if z != model.ZoneBattlefield && z != model.ZoneStack {
		return g.Owner(id)
	}
	return controller
}

// GivenWhilePhasedOut returns the player the control effects still in force give the phased-out permanent to, as layer 2 would once it phases in (613.1b, 613.7),
// that of the latest of a resolution's that hasn't ended, which may end while the permanent is phased out (702.26f) and gives nothing to a player
// who has left the game (800.4b), and the static ability of what phased out with it
// attached to it (702.26g), as Control Magic's, which gives it to the controller of the Aura. It reports false if none is in force. The permanent keeps its entry
// in the permanents' controlledByEffects, under that player, so that phasing in under them is no change of control (702.26d); once none is, it phases in under the player
// it entered the battlefield under, which it has been controlled by, as far as its history goes, since the effect ended.
// A phased-out Aura's control effect has the stamp of its printed static ability, or of the one a copy effect gives it (613.7a): no catalog card grants an Aura one.
func (l *Layers) GivenWhilePhasedOut(g interface {
	board
	resolutions
	seats
}, id model.ObjectID) (by model.PlayerID, ok bool) {
	var latest Stamp
	give := func(s Stamp, p model.PlayerID) {
		if !ok || s.Compare(latest) > 0 {
			latest, by, ok = s, p, true
		}
	}
	for i := range g.EffectCount() {
		e := g.Effect(i)
		if to, gives := e.Parts.Gainer(e.You); gives && g.InGame(to) && slices.Contains(e.Objects, id) { // 800.4b
			give(EffectStamp(e.Timestamp), to)
		}
	}
	for _, a := range g.PhasedOut() {
		if o := g.Layered(a); o.AttachedTo == id && l.FaceUp(g, a).Controls {
			_, copied := becomeCopy(g, a)
			give(StaticStamp(o.Timestamp, copied, false), l.PhasedOutController(g, a))
		}
	}
	return by, ok
}

// PhasedOutController returns the player the phased-out permanent phases in under, who controls it, as phasing changes no control (702.26d): the one the control effects
// in force now give it to ([Layers.GivenWhilePhasedOut]), or else the player it entered the battlefield under. It reads the effects as they are, not as the game last settled:
// an effect may end in the batch that reads it, as a player leaves (800.4a), and the controller of a phased-out Aura that gives it is read the same way.
func (l *Layers) PhasedOutController(g interface {
	board
	resolutions
	seats
}, id model.ObjectID) model.PlayerID {
	if by, ok := l.GivenWhilePhasedOut(g, id); ok {
		return by
	}
	return g.Layered(id).Controller
}

// Summary returns the summary of the generation ([Summary]), deduced once for each generation ([Layers.Changed]).
// What it reads changes only where the table of [Layers.BattlefieldLayers] does; the game's checks compare each summary read from the cache with the one deduced again.
func (l *Layers) Summary(g summaryGame) Summary {
	d := &l.derived
	if d.summaryAt == l.changes+1 {
		if l.sampled(g, &d.reads.summaries) {
			l.recomputeSummary(g, d.summary)
		}
		return d.summary
	}
	s := l.summarize(g)
	d.summary, d.summaryAt = s, l.changes+1
	return s
}

// summarize deduces the summary of the game as it is.
func (l *Layers) summarize(g interface {
	board
	resolutions
}) Summary {
	var s Summary
	for i := range g.EffectCount() {
		p := &g.Effect(i).Parts
		if p.GrantsStatics != 0 {
			s.Layered |= model.NewZoneSet(model.ZoneBattlefield) | p.GrantsStatics
		}
		s.Control = s.Control || p.In(cardtext.LayerControl)
		s.GrantedTriggers |= p.GrantsTriggers
		s.Activations |= p.GrantsActivations
	}
	for _, ids := range [...][]model.ObjectID{g.Battlefield(), g.Emblems(), graveyardSources(g)} {
		for _, id := range ids {
			o := g.Layered(id)
			f := l.FaceUp(g, id)
			s.Layered |= f.LayeredReach
			s.Control = s.Control || f.Controls
			s.GrantedTriggers |= f.GrantsTriggers
			s.Activations |= f.GrantsActivations
			if p := o.Becomes; p != nil {
				s.GrantedTriggers |= p.GrantsTriggers
			}
		}
	}
	return s
}

// BattlefieldLayers returns the table of the characteristics of the permanents on the battlefield, in the order they entered it, then of the emblems,
// whose static abilities apply from the command zone (114.4), then of the graveyard cards that affect other objects from there ([graveyardSources]), with the layers applied (613.1): a static ability's effect applies to what its text indicates at that moment (611.3a), which may be any of them. The table is read-only.
//
// It is computed once for each generation, that is until something the layers read for the battlefield changes ([Layers.Changed]):
// what it reads of an object off the battlefield, the object itself, isn't kept, as an effect's filter reads the permanents as the layers have made
// them so far (TestRule613_8a_StaticGrantReadsTheEffectsItDependsOn), which a table finished for the battlefield no longer shows.
// The cache pays for itself, measured with go test ./engine -bench UnderDressDown -benchmem -run '^$' -count 3 (go1.27.3, 8 threads), per op:
// BenchmarkCharacteristicsUnderDressDownAfterAChange, whose 120 reads follow a permanent tapped, went from ~745 µs, 1,702,155 B and 610 allocs
// to ~9.6 µs, 14,080 B and 7 allocs, computing one table instead of 120; BenchmarkActionsUnderDressDown, from ~2,110 µs, 4,555,710 B and 3,265 allocs
// to ~331 µs, 626,654 B and 1,373 allocs; BenchmarkCastSpellUnderDressDown, from ~572 µs, 1,197,963 B and 778 allocs to ~66 µs, 145,985 B and 208.
func (l *Layers) BattlefieldLayers(g game) []Row {
	d := &l.derived
	if d.layersAt == l.changes+1 {
		if l.sampled(g, &d.reads.tables) {
			l.recomputeTable(g, d.layers)
		}
		return d.layers
	}
	rows := l.Table(g, nil)
	d.layers, d.layersAt = rows, l.changes+1
	return rows
}

// OwnState returns the state the object is in.
func (l *Layers) OwnState(g board, id model.ObjectID) ObjectState { return g.Layered(id).ObjectState }

// TableIn returns the table of the characteristics of the permanents on the battlefield, the emblems and the graveyard cards that affect other objects, then of the object id in the state, with the layers applied (613.1),
// computed afresh.
func (l *Layers) TableIn(g tableGame, id model.ObjectID, st ObjectState) []Row {
	return l.tableWith(g, []model.ObjectID{id}, func(o model.ObjectID) ObjectState {
		if o == id {
			return st
		}
		return l.OwnState(g, o)
	})
}

// Table returns the table of the characteristics of the permanents on the battlefield, the emblems, the graveyard cards that affect other objects and the others, each in the state it is in, with the layers applied (613.1),
// computed afresh.
func (l *Layers) Table(g tableGame, others []model.ObjectID) []Row {
	return l.tableWith(g, others, func(id model.ObjectID) ObjectState { return l.OwnState(g, id) })
}

// tableWith is [Layers.Table] with each object in the state stateOf gives it. The graveyard cards that affect other objects ([graveyardSources]) are in every table,
// among the objects off the battlefield, so that a value that reads one of them reads it as the layers have made it so far ([underWay]).
func (l *Layers) tableWith(g tableGame, others []model.ObjectID, stateOf func(model.ObjectID) ObjectState) []Row {
	ids := slices.Concat(g.Battlefield(), g.Emblems())
	listed := len(ids)
	for _, off := range [...][]model.ObjectID{graveyardSources(g), others} {
		for _, id := range off {
			if !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}
	table := make([]Row, len(ids))
	cs := make([]Characteristics, len(ids))
	for i, id := range ids {
		st := stateOf(id)
		cs[i] = g.Layered(id).printed(st.Form)
		table[i] = Row{ID: id, State: st, Characteristics: &cs[i]}
	}
	defer l.underWay.begin(table[listed:])()
	l.applyLayers(g, table)
	return table
}

// Copiable returns the copiable values the object has (707.2) once layer 1 has applied (613.2c): those of the card, or the form it is, or would be, cast in (601.3e, 709.3b, 716.3b, 719.3b),
// or, for a permanent that is a copy and the form it is, the values of the copy effect (613.2a): the latest stored one, a resolution's or that of one entering as a copy for a duration (707.4, 613.7b),
// or else the one it entered with for as long as it is that permanent (707.5). A face-down object in the form it is has the values of its face-down status instead, whatever it copies (708.2, 708.10). A split card is its halves combined everywhere but on the stack (709.4), which its definition is.
// What reads the abilities of an object reads these, which the other layers don't change (613.1f).
func (l *Layers) Copiable(g copiedGame, id model.ObjectID, form model.Form) *cardtext.Face {
	o := g.Layered(id)
	if face, down := o.Facing.DownFace(); down && form == o.Form {
		return face // 708.2, 708.10
	}
	if form == o.Form {
		if f, _ := becomeCopy(g, id); f != nil {
			return f
		}
		if o.CopiedFace != nil {
			return o.CopiedFace
		}
	}
	return FaceIn(o.Entry, form)
}

// FaceUp returns the face of the object that is up, as it is, [model.FormNormal] for the front one (712.6e). What reads the abilities of an object,
// on the stack or the battlefield, reads this, not its card's front face. For a face-down object it is that of its face-down status, no face of its card (708.2).
func (l *Layers) FaceUp(g copiedGame, id model.ObjectID) *cardtext.Face {
	return l.Copiable(g, id, g.Layered(id).Form)
}

// printed returns the characteristics printed on the object's card (109.3), or on the form it is cast in: what layer 1 starts from (613.1).
func (o *Object) printed(form model.Form) Characteristics {
	return ValuesAs(FaceIn(o.Entry, form), mvRuleIn(o.Entry, form))
}

// FaceIn returns the face the card of the entry has in the form, [model.FormNormal] for itself: its printed values then (601.3e, 712.6).
func FaceIn(e *cardtext.Entry, form model.Form) *cardtext.Face {
	if f, ok := e.Form(form); ok {
		return f.Face
	}
	return &e.Face
}

// mvRuleIn returns how the mana value of the card of the entry is calculated in the form: its front face is the one a nonmodal double-faced card's back face
// has the mana value of (202.3b).
func mvRuleIn(e *cardtext.Entry, form model.Form) MVRule {
	if form == model.FormBackFace && e.Layout.BackFaceTransformedOnly() {
		return MVFront // 712.6b, 712.6d
	}
	return MVOwn
}
