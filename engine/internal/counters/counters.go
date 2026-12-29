// Package counters puts counters on objects and players, removes them and has players proliferate (122, 701.34). It keeps nothing: the counters are their object's or their player's.
// It asks the game for each thing that is another's, through the interfaces it declares.
package counters

import (
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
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

// changes is how a change of counters, which the layers read (611.3a, 613.1f, 613.4c), is told to them as it happens.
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

// removing is what removing counters from an object asks.
type removing interface {
	changing
	recording
}

// adding is what putting counters on an object or giving them to a player asks, once nothing is left to replace.
type adding interface {
	changing
	players
	clock
	Record(e model.Event) // in the batch (603.2)
	EnteredThisTurn(id model.ObjectID) bool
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

// enteringReading is what reading a permanent that would enter the battlefield asks.
type enteringReading interface {
	Copiable(id model.ObjectID, form model.Form) *cardtext.Face
	CharacteristicsIn(id model.ObjectID, st layers.ObjectState) layers.Characteristics
	EnteringObject(as *layers.Row) model.Object // as a card sees it
	// EnteringView returns the game as the source sees it for the player, reading the permanent as it would exist.
	EnteringView(source model.ObjectID, you model.PlayerID, as *layers.Row) model.View
}

// entering is what working out the counters a permanent enters with asks (614.1c, 122.6).
type entering interface {
	enteringReading
	ruling
	EnteringReplacements(p model.ProposedCounters, as *layers.Row) []replacement.Of[model.ProposedCounters]
	replacing
	countersChoosing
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

// EnteringWith returns the counters the object, which would enter the battlefield in the state st, enters with (614.1c, 122.6), as they will be put: those the replacement
// effects of its entering gave it, for a planeswalker, as many loyalty counters as its printed loyalty (306.5b), with compleated two fewer for each Phyrexian mana symbol
// of its cost its caster paid life for (702.150a); through the rules in force and the replacement effects that apply to counters put on it, read for the permanent
// as it would exist on the battlefield (614.12). Its controller puts them (122.6a), and orders what replaces them (616.1).
// For a Saga, they include a lore counter (715.3a), unless it has lost all its abilities (613.1f), the one that gives it that counter among them.
// With read ahead, their number is the one its controller chooses (702.155b, 715.3b).
func EnteringWith(g entering, id model.ObjectID, st layers.ObjectState, lifeSymbols int, c model.Counters) model.Counters {
	f, down := st.Facing.DownFace() // one that enters face down is turned before it enters (708.3): the card's text is not its own
	if !down {
		if f = st.CopiedFace; f == nil {
			f = g.Copiable(id, st.Form)
		}
	}
	planeswalker, saga := f.Types.Has(model.CardTypePlaneswalker), f.Subtypes.Has(model.SubtypeSaga)
	if !planeswalker && !saga && c.IsZero() {
		return c
	}
	as := replacement.AsItWouldExist(g, id, st)
	if planeswalker {
		n := f.Loyalty
		if as.Characteristics.Keywords.Has(model.KeywordCompleated) {
			n -= compleatedLoyalty * lifeSymbols
		}
		c = c.With(model.CounterKindLoyalty, c.Of(model.CounterKindLoyalty)+n)
	}
	if saga && !as.Characteristics.LostAll {
		n := 1
		if as.Characteristics.Keywords.Has(model.KeywordReadAhead) {
			n = chosenLore(g, as) // 702.155b
		}
		c = c.With(model.CounterKindLore, c.Of(model.CounterKindLore)+n)
	}
	p := model.ProposedCounters{Putter: st.Controller, Object: id, Counters: c}
	return replaced(enteringRuling{entering: g, as: as}, p, func(p model.ProposedCounters) replacement.Process[model.ProposedCounters] {
		r := replacement.NewProcess(p, g.EnteringReplacements(p, as))
		r.Entering = func(model.ProposedCounters) *layers.Row { return as }
		r.EntersUnder(as.State.Controller)
		return r
	}).Counters
}

// chosenLore returns the number of lore counters the controller of the Saga with read ahead that would enter chooses, between one and its final chapter number,
// before it enters (702.155b, 614.12a).
func chosenLore(g countersChoosing, as *layers.Row) int {
	c := choosing.Choice{
		Player: as.State.Controller, Object: as.ID, Purpose: model.Purpose{Action: model.ActionPutCounters, Counter: model.CounterKindLore},
		Least: 1, Most: 1,
	}
	for n := range cardtext.FinalChapter(as.Characteristics.Abilities) {
		c.Options = append(c.Options, choosing.Option{Kind: choosing.OptionKindNumber, Number: n + 1})
	}
	chosen, _ := choosing.First(g.Choose(c))
	return chosen.Number
}

// enteringRuling is the rules in force as they apply to the permanent that would enter, read as it would exist on the battlefield (614.12, 614.17d):
// those of the permanents there, then its own, which would apply once it is there ("This creature can't have counters put on it").
type enteringRuling struct {
	entering

	as *layers.Row
}

func (g enteringRuling) Object(model.ObjectID) model.Object { return g.EnteringObject(g.as) }

func (g enteringRuling) CantHaveCountersPutRules() []rules.Rule[model.CantHaveCountersPut] {
	// no timestamp: prohibitions apply in any order
	own := rules.AppendEffectsOf(nil, g, g.as.ID, model.ZoneBattlefield, g.as.Characteristics, 0)
	return append(g.entering.CantHaveCountersPutRules(), rules.Of[model.CantHaveCountersPut](g, own)...)
}

// Controller returns the controller the permanent would have, the only one its own rules ask.
func (g enteringRuling) Controller(model.ObjectID) model.PlayerID { return g.as.State.Controller }

// View returns the game as the source sees it for the player, reading the permanent as it would exist.
func (g enteringRuling) View(source model.ObjectID, you model.PlayerID) model.View {
	return g.EnteringView(source, you, g.as)
}

// PutEntering puts on the permanent that entered the counters it enters with, as [EnteringWith] returned them.
func PutEntering(g adding, id model.ObjectID, c model.Counters) {
	addProposed(g, model.ProposedCounters{Object: id, Counters: c})
}

// compleatedLoyalty is the loyalty a Phyrexian mana symbol paid with life takes from what a planeswalker with compleated enters with (702.150a).
const compleatedLoyalty = 2

// PutOn has the putter put the counters on the permanent (122.6), through the replacement effects that apply to it (614.1a).
// It is the path of counters put on a permanent already on the battlefield, one that enters having its own ([EnteringWith]): [Add] is the step both end in.
func PutOn(g putting, putter model.PlayerID, id model.ObjectID, c model.Counters) {
	put(g, model.ProposedCounters{Putter: putter, Object: id, Counters: c})
}

// Give has the putter give the player the counters (122.6), through the replacement effects that apply to it (614.1a).
// It is the one path of counters a player gets: the players' AddCounters is the step it ends in.
func Give(g putting, putter, p model.PlayerID, c model.Counters) {
	put(g, model.ProposedCounters{Putter: putter, Player: p, Counters: c})
}

// put puts the counters that would be put, as the replacement effects that apply to them make them ([replaced]): those in force before the event (614.4, [replacement.For]).
// It is the lone-event form of [PutAll], with its steps: the counters that can be put, replaced, then put; it saves the allocations of a batch of one.
// The counters a permanent enters with are replaced before it enters ([EnteringWith]) and put once it has ([PutEntering]).
func put(g putting, p model.ProposedCounters) {
	addProposed(g, replaced(g, p, func(p model.ProposedCounters) replacement.Process[model.ProposedCounters] {
		return replacement.NewProcess(p, g.Replacements(p))
	}))
}

// replaced returns the counters that would be put as they will be: without those of a kind a rule in force says the player can't get, or the permanent can't have
// put on it (122.1, 122.6), which no replacement effect sees (614.17c), then as the replacement effects of the process make them (614.1a, 616.1).
// The one who orders them is the affected player, or the controller of the affected permanent (616.1). No counter put is no event: nothing is replaced if none is left.
func replaced(g interface {
	ruling
	replacing
}, p model.ProposedCounters, process func(model.ProposedCounters) replacement.Process[model.ProposedCounters],
) model.ProposedCounters {
	if p.Counters = Puttable(g, p); p.Counters.IsZero() {
		return p
	}
	return g.Replace(process(p))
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

// addProposed puts the counters as the replacement effects have modified them (614.6), at once, each kind put on an object an event of its own (603.2).
func addProposed(g adding, p model.ProposedCounters) {
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	for kind, n := range p.Counters.All() {
		if p.Object != 0 {
			had := g.CountersOn(p.Object).Of(kind)
			Add(g, p.Object, kind, n)
			g.Record(model.CountersPut{
				Object: p.Object, Kind: kind, Had: had, Has: had + n,
				EnteredThisTurn: g.EnteredThisTurn(p.Object),
			})
		} else {
			AddToPlayer(g, p.Player, kind, n)
		}
	}
}

// AddToPlayer gives the player n counters of the kind, after the replacement effects (122.6): only [addProposed] and the setup of a test call it.
// A static ability's filter may read their poison counters (model.View.PoisonCounters), so the layers are told, then the batch of the change closes.
func AddToPlayer(g interface {
	players
	changes
}, p model.PlayerID, kind model.CounterKind, n int) {
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	defer g.LayersChanged() // 611.3a: before the batch closes
	g.AddCounters(p, kind, n)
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
// only [addProposed], the building of a game from a start and the setup of a test call it, and what puts counters on a card in exile,
// which no rule or effect about counters put on a permanent is about (122.6): suspend's time counters.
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
// What it removes is recorded, which "when the last counter is removed" triggers on (603.2).
func Remove(g removing, id model.ObjectID, kind model.CounterKind, n int) {
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	had := g.CountersOn(id).Of(kind)
	g.SetCounters(id, kind, had-n)
	has := g.CountersOn(id).Of(kind)
	if has == 0 {
		g.UnstampKeywordCounters(id, kind)
	}
	g.LayersChanged() // 613.4c, 613.1f: before the event is looked at, and the batch closes
	if has < had {
		g.Record(model.CountersRemoved{Object: id, Kind: kind, Had: had, Has: has})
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
func RemoveChosen(g removing, chosen []choosing.Option) {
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
