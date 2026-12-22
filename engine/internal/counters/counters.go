// Package counters puts counters on objects and players, removes them and has players proliferate (122, 701.34). It keeps nothing: the counters are their object's or their player's.
// It asks the game for each thing that is another's, through the interfaces it declares.
package counters

import (
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// objects is what counters ask of the objects, which keep the counters on them (122.1).
type objects interface {
	CountersOn(id model.ObjectID) model.Counters
	SetCounters(id model.ObjectID, kind model.CounterKind, n int)                          // none of the kind for n at 0 or less
	StampKeywordCounters(id model.ObjectID, kind model.CounterKind, at cardtext.Timestamp) // the timestamp of the kind's counters (613.7c)
	UnstampKeywordCounters(id model.ObjectID, kind model.CounterKind)
}

// reading is what reading the counters on objects asks (122.1).
type reading interface {
	CountersOn(id model.ObjectID) model.Counters
}

// known is what reading the counters on an ID, which may be no object's, asks (122.1).
type known interface {
	Known(id model.ObjectID) bool
	CountersOn(id model.ObjectID) model.Counters
}

// held is what reading the counters of an ID, which may be no player's, asks (122.1).
type held interface {
	IsPlayer(p model.PlayerID) bool
	Counters(p model.PlayerID) model.Counters
}

// battlefield is where the permanents a player may proliferate are (701.34a).
type battlefield interface {
	Battlefield() []model.ObjectID // in the order they entered it
}

// players is how a player gets the counters they keep (122.1).
type players interface {
	AddCounters(p model.PlayerID, kind model.CounterKind, n int)
}

// seats is what tells the players who may be proliferated, and their counters (701.34a).
type seats interface {
	Count() model.PlayerID
	InGame(p model.PlayerID) bool
	Counters(p model.PlayerID) model.Counters
}

// clock is what counters ask for a timestamp (613.7).
type clock interface {
	Tick() cardtext.Timestamp
}

// batch is how what happens at once is bracketed (603.2).
type batch interface {
	BeginSimultaneous()
	EndSimultaneous()
}

// changes is how a change of counters, which the layers read (613.1f, 613.4c), is told to them as it happens.
type changes interface {
	batch
	LayersChanged()
}

// recording is how counters record what happens (603.2).
type recording interface {
	Record(e model.Event)
}

// replacements is what may replace the counters that would be put (614.1a).
type replacements interface {
	Replacements(p model.ProposedCounters) []replacement.Of[model.ProposedCounters]
}

// replacing is how the counters that would be put on one permanent or player are replaced (616.1).
type replacing interface {
	Replace(r replacement.Process[model.ProposedCounters]) model.ProposedCounters
}

// replacingAll is how the counters that would be put on several at once are replaced, the choices for all of them in APNAP order (616.1, 101.4).
type replacingAll interface {
	ReplaceAll(rs []replacement.Process[model.ProposedCounters])
}

// proliferateReplacing is how a proliferating that would happen is replaced (614.1a).
type proliferateReplacing interface {
	ProliferateReplacements(p model.ProposedProliferate) []replacement.Of[model.ProposedProliferate]
	ReplaceProliferate(r replacement.Process[model.ProposedProliferate]) model.ProposedProliferate
}

// ruling is what counters ask of the rules in force (613.11).
type ruling interface {
	CantGetCountersRules() []rules.Rule[model.CantGetCounters]
	CantHaveCountersPutRules() []rules.Rule[model.CantHaveCountersPut]
	// Object returns the object as a card sees it, which the rules in force match.
	Object(id model.ObjectID) model.Object
}

// countersChoosing is how a player chooses what to proliferate (701.34a).
type countersChoosing interface {
	Choose(c choosing.Choice) []choosing.Option
}

// changing is what changing the counters on an object asks.
type changing interface {
	objects
	changes
}

// adding is what putting counters on an object or giving them to a player asks, once nothing is left to replace.
type adding interface {
	changing
	players
	clock
}

// filtering is what finding what of the counters can be put, and what may replace them, asks before they are put.
type filtering interface {
	adding
	ruling
	replacements
}

// putting is what putting counters on one permanent or player asks, from what would be put.
type putting interface {
	filtering
	replacing
}

// puttingAtOnce is what putting counters on several objects and players at once asks.
type puttingAtOnce interface {
	filtering
	replacingAll
}

// entering is what putting on a permanent the counters it enters with asks (614.1c, 122.6).
type entering interface {
	putting
	FaceUp(id model.ObjectID) *cardtext.Face
	HasKeyword(id model.ObjectID, k model.Keyword) bool
	LifeSymbols(id model.ObjectID) int // the Phyrexian mana symbols of its cost paid with life (107.4f)
	Controller(id model.ObjectID) model.PlayerID
}

// proliferating is what a proliferating asks.
type proliferating interface {
	puttingAtOnce
	battlefield
	seats
	recording
	countersChoosing
}

// On returns the number of counters of the kind on the object, as it last had them if it has ceased to exist; 0 for an ID no object has had.
func On(g known, id model.ObjectID, kind model.CounterKind) int {
	if !g.Known(id) {
		return 0
	}
	return g.CountersOn(id).Of(kind)
}

// Poison returns the number of poison counters the player has (122.1f), whether or not they have left the game; 0 for an ID no player has.
func Poison(g held, p model.PlayerID) int {
	if !g.IsPlayer(p) {
		return 0
	}
	return g.Counters(p).Of(model.CounterKindPoison)
}

// EnterWith has the permanent that entered put on itself the counters it enters with (614.1c, 122.6), at once, through the replacement effects that apply
// to counters put on it (122.6a): its controller puts them. They are those the replacement effects of its entering gave it, and, for a planeswalker, as many loyalty counters
// as its printed loyalty (306.5b); with compleated, two fewer for each Phyrexian mana symbol of its cost its caster paid life for (702.150a).
func EnterWith(g entering, id model.ObjectID, c model.Counters) {
	if f := g.FaceUp(id); f.Types.Has(model.CardTypePlaneswalker) {
		n := f.Loyalty
		if g.HasKeyword(id, model.KeywordCompleated) {
			n -= compleatedLoyalty * g.LifeSymbols(id)
		}
		c = c.With(model.CounterKindLoyalty, c.Of(model.CounterKindLoyalty)+n)
	}
	if !c.IsZero() {
		PutOn(g, g.Controller(id), id, c)
	}
}

// compleatedLoyalty is the loyalty a Phyrexian mana symbol paid with life takes from what a planeswalker with compleated enters with (702.150a).
const compleatedLoyalty = 2

// PutOn has the putter put the counters on the permanent (122.6), through the replacement effects that apply to it (614.1a).
// It is the one path of counters put on a permanent: [Add] is the step it ends in.
func PutOn(g putting, putter model.PlayerID, id model.ObjectID, c model.Counters) {
	put(g, model.ProposedCounters{Putter: putter, Object: id, Counters: c})
}

// Give has the putter give the player the counters (122.6), through the replacement effects that apply to it (614.1a).
// It is the one path of counters a player gets: the players' AddCounters is the step it ends in.
func Give(g putting, putter, p model.PlayerID, c model.Counters) {
	put(g, model.ProposedCounters{Putter: putter, Player: p, Counters: c})
}

// put puts the counters that would be put, as the replacement effects that apply to them make them (614.1a, 616.1): those in force before the event (614.4, [replacement.For]).
// The one who orders them is the affected player, or the controller of the affected permanent (616.1). No counter put is no event: nothing happens if none is left.
// The counters of a kind a rule in force says the player can't get, or the permanent can't have put on it, aren't put (122.1, 122.6): no replacement effect sees them (614.17c).
// It is the lone-event form of [PutAll], with its steps: the counters that can be put, replaced, then put; it saves the allocations of a batch of one.
func put(g putting, p model.ProposedCounters) {
	if p.Counters = Puttable(g, p); !p.Counters.IsZero() {
		addProposed(g, g.Replace(replacement.NewProcess(p, g.Replacements(p))))
	}
}

// PutAll puts the counters on each permanent or player at once, as [put] puts them on one: the replacement effects of all of them are applied
// before any is put, the choices players make for them in APNAP order (616.1, 101.4), as a proliferating puts counters on permanents of several players.
func PutAll(g puttingAtOnce, ps []model.ProposedCounters) {
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	events := make([]replacement.Process[model.ProposedCounters], 0, len(ps))
	for _, p := range ps {
		if p.Counters = Puttable(g, p); !p.Counters.IsZero() {
			events = append(events, replacement.NewProcess(p, g.Replacements(p)))
		}
	}
	g.ReplaceAll(events)
	for i := range events {
		addProposed(g, events[i].Event)
	}
}

// addProposed puts the counters as the replacement effects have modified them (614.6).
func addProposed(g adding, p model.ProposedCounters) {
	for kind, n := range p.Counters.All() {
		if p.Object != 0 {
			Add(g, p.Object, kind, n)
		} else {
			g.AddCounters(p.Player, kind, n)
		}
	}
}

// Puttable returns the counters that would be put but those of the kinds a rule in force keeps from being put: [model.CantGetCounters] about the player who would get them,
// or [model.CantHaveCountersPut] whose scope covers the permanent they would be put on (Melira, Sylvok Outcast). It reads the rules in force only for counters to put.
func Puttable(g ruling, p model.ProposedCounters) model.Counters {
	c := p.Counters
	if c.IsZero() {
		return c
	}
	if p.Object != 0 {
		cant := g.CantHaveCountersPutRules()
		if len(cant) == 0 {
			return c
		}
		obj := g.Object(p.Object)
		for i := range cant {
			if r := &cant[i]; r.Covers(obj) {
				c = c.With(r.Mod.Kind, 0)
			}
		}
		return c
	}
	cant := g.CantGetCountersRules()
	for i := range cant {
		if r := &cant[i]; r.Mod.About(r.View, p.Player) {
			c = c.With(r.Mod.Kind, 0)
		}
	}
	return c
}

// Add puts n counters of the kind on the object, the last step of putting them (122.6), after the replacement effects:
// only [addProposed], the building of a game from a start and the setup of a test call it.
// It puts none for n at 0 or less (107.1b), which gives no counter a timestamp.
func Add(g interface {
	changing
	clock
}, id model.ObjectID, kind model.CounterKind, n int) {
	if n <= 0 {
		return
	}
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	defer g.LayersChanged() // 613.4c, 613.1f: before the batch closes
	g.SetCounters(id, kind, g.CountersOn(id).Of(kind)+n)
	at := g.Tick()
	if _, ok := kind.Keyword(); ok {
		g.StampKeywordCounters(id, kind, at) // 613.7c: every counter of the kind has the timestamp of the new one
	}
}

// Remove removes n counters of the kind from the object (122.1, 704.5q); every removal goes through it.
// A kind of keyword counter none is left of takes its timestamp with it, and its keyword (122.1b).
func Remove(g changing, id model.ObjectID, kind model.CounterKind, n int) {
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	defer g.LayersChanged() // 613.4c, 613.1f: before the batch closes
	g.SetCounters(id, kind, g.CountersOn(id).Of(kind)-n)
	if g.CountersOn(id).Of(kind) == 0 {
		g.UnstampKeywordCounters(id, kind)
	}
}

// Options returns one option of [choosing.OptionKindCounter] for each counter on the objects, for a player to choose those to remove, as a cost (118.3) or as a spell or ability resolves.
func Options(g reading, ids ...model.ObjectID) []choosing.Option {
	var options []choosing.Option
	for _, id := range ids {
		for kind, n := range g.CountersOn(id).All() {
			for range n {
				options = append(options, choosing.Option{Kind: choosing.OptionKindCounter, Object: id, Counter: kind})
			}
		}
	}
	return options
}

// RemoveChosen removes the counters of the options ([Options]), one each, all at once (122.1, 603.10a).
func RemoveChosen(g changing, chosen []choosing.Option) {
	g.BeginSimultaneous()
	for _, o := range chosen {
		Remove(g, o.Object, o.Counter, 1)
	}
	g.EndSimultaneous()
}

// Proliferate has player p proliferate (701.34), as the spell or ability resolving directs, as many times as the replacement effects that apply to it make it: once, or twice with Tekuthal (614.1a).
// Each time is a proliferating of its own, with its own choices (701.34a), which "whenever you proliferate" triggers on.
func Proliferate(g interface {
	proliferating
	proliferateReplacing
}, p model.PlayerID, resolving model.ObjectID) {
	would := model.ProposedProliferate{Player: p, Times: 1}
	e := g.ReplaceProliferate(replacement.NewProcess(would, g.ProliferateReplacements(would)))
	for range e.Times {
		proliferateOnce(g, p, resolving)
	}
}

// proliferateOnce has player p choose any number of permanents and players that have a counter, then gives each one more counter of each kind it has (701.34a),
// which the player puts (122.6a): through the replacement effects of counters put on each.
func proliferateOnce(g proliferating, p model.PlayerID, resolving model.ObjectID) {
	c := choosing.Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: model.ActionProliferate}}
	for _, id := range g.Battlefield() {
		if !g.CountersOn(id).IsZero() {
			c.Options = append(c.Options, choosing.Option{Kind: choosing.OptionKindObject, Object: id})
		}
	}
	for q := range g.Count() {
		if g.InGame(q) && !g.Counters(q).IsZero() {
			c.Options = append(c.Options, choosing.Option{Kind: choosing.OptionKindPlayer, Player: q})
		}
	}
	c.Most = len(c.Options)
	chosen := g.Choose(c)
	proposed := make([]model.ProposedCounters, len(chosen))
	for i, o := range chosen {
		if o.Kind == choosing.OptionKindPlayer {
			proposed[i] = model.ProposedCounters{Putter: p, Player: o.Player, Counters: g.Counters(o.Player).OneOfEach()}
		} else {
			proposed[i] = model.ProposedCounters{Putter: p, Object: o.Object, Counters: g.CountersOn(o.Object).OneOfEach()}
		}
	}
	g.BeginSimultaneous()
	PutAll(g, proposed)
	g.Record(model.Proliferated{Player: p})
	g.EndSimultaneous()
}

// IsKind reports whether the value is a kind of counter, one that can be put.
func IsKind(kind model.CounterKind) bool { return kind > 0 && kind <= model.CounterKindSlime }
