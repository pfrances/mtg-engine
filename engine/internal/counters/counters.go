// Package counters puts counters on objects and players, removes them and has players proliferate (122, 701.34). It keeps nothing: the counters are their object's or their player's.
// It reads and writes the state the mechanics share ([world.State]), and asks for what is another's through [Asks]: a function that takes none asks no other mechanic to act,
// and one that takes an [eventbatch.Closing] only records what it does.
package counters

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Asks is what counters ask of the others: the batch their changes close, what replacing what would be put asks, and a player's choice.
type Asks interface {
	eventbatch.Closing
	replacement.Asks
	Choose(c choices.Choice) []choices.Option
}

// Poison returns the number of poison counters the player has (122.1f), whether or not they have left the game; 0 for an ID no player has.
func Poison(w *world.State, p model.PlayerID) int {
	if !w.Players.IsPlayer(p) {
		return 0
	}
	return w.Players.Counters(p).Of(model.CounterKindPoison)
}

// EnteringWith returns the counters the object, which would enter the battlefield in the state st, enters with (614.1c, 122.6), as they will be put: those the replacement
// effects of its entering gave it, for a planeswalker, as many loyalty counters as its printed loyalty (306.5b), with compleated two fewer for each Phyrexian mana symbol
// of its cost its caster paid life for (702.150a); through the rules in force and the replacement effects that apply to counters put on it, read for the permanent
// as it would exist on the battlefield (614.12). Its controller puts them (122.6a), and orders what replaces them (616.1).
// For a Saga, they include a lore counter (715.3a), unless it has lost all its abilities (613.1f), the one that gives it that counter among them.
// With read ahead, their number is the one its controller chooses (702.155b, 715.3b).
func EnteringWith(w *world.State, g Asks, id model.ObjectID, st layers.ObjectState, lifeSymbols int, c model.Counters) model.Counters {
	f, down := st.Facing.DownFace() // one that enters face down is turned before it enters (708.3): the card's text is not its own
	if !down {
		if f = st.CopiedFace; f == nil {
			f = w.Layers.Copiable(w, id, st.Form)
		}
	}
	planeswalker, saga := f.Types.Has(model.CardTypePlaneswalker), f.Subtypes.Has(model.SubtypeSaga)
	if !planeswalker && !saga && c.IsZero() {
		return c
	}
	as := replacement.AsItWouldExist(w, g, id, st, c)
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
	return replaced(w, g, p, asEntering{g: g, as: as}, func(p model.ProposedCounters) replacement.Process[model.ProposedCounters] {
		r := replacement.NewProcess(p, replacement.ForEntering(w, p, as))
		r.Entering = func(model.ProposedCounters) *layers.Row { return as }
		r.EntersUnder(as.State.Controller)
		return r
	}).Counters
}

// chosenLore returns the number of lore counters the controller of the Saga with read ahead that would enter chooses, between one and its final chapter number,
// before it enters (702.155b, 614.12a).
func chosenLore(g Asks, as *layers.Row) int {
	c := choices.Choice{
		Player: as.State.Controller, Object: as.ID, Purpose: model.Purpose{Action: model.ActionPutCounters, Counter: model.CounterKindLore},
		Least: 1, Most: 1,
	}
	for n := range cardtext.FinalChapter(as.Characteristics.Abilities) {
		c.Options = append(c.Options, choices.Option{Kind: choices.OptionKindNumber, Number: n + 1})
	}
	chosen, _ := choosing.First(g.Choose(c))
	return chosen.Number
}

// asEntering is the game as the rules of the permanent that would enter see it (614.12): it has the controller it would have, and reads it as it would exist.
// The zero value stands for no permanent that would enter.
type asEntering struct {
	g  Asks
	as *layers.Row
}

// Controller returns the controller the permanent would have, the only one its own rules ask.
func (e asEntering) Controller(model.ObjectID) model.PlayerID { return e.as.State.Controller }

// View returns the game as the source sees it for the player, reading the permanent as it would exist.
func (e asEntering) View(source model.ObjectID, you model.PlayerID) model.View {
	return e.g.ViewEntering(source, you, e.as)
}

// PutEntering puts on the permanent that entered the counters it enters with, as [EnteringWith] returned them: the putter, its controller as it entered,
// puts them, no effect naming another player (122.6a).
func PutEntering(w *world.State, g eventbatch.Closing, putter model.PlayerID, id model.ObjectID, c model.Counters) {
	addProposed(w, g, model.ProposedCounters{Putter: putter, Object: id, Counters: c})
}

// compleatedLoyalty is the loyalty a Phyrexian mana symbol paid with life takes from what a planeswalker with compleated enters with (702.150a).
const compleatedLoyalty = 2

// PutOn has the putter put the counters on the permanent (122.6), through the replacement effects that apply to it (614.1a).
// It is the path of counters put on a permanent already on the battlefield, one that enters having its own ([EnteringWith]): [Add] is the step both end in.
func PutOn(w *world.State, g Asks, putter model.PlayerID, id model.ObjectID, c model.Counters) {
	put(w, g, model.ProposedCounters{Putter: putter, Object: id, Counters: c})
}

// Give has the putter give the player the counters (122.6), through the replacement effects that apply to it (614.1a).
// It is the one path of counters a player gets: [AddToPlayer] is the step it ends in.
func Give(w *world.State, g Asks, putter, p model.PlayerID, c model.Counters) {
	put(w, g, model.ProposedCounters{Putter: putter, Player: p, Counters: c})
}

// put puts the counters that would be put, as the replacement effects that apply to them make them ([replaced]): those in force before the event (614.4, [replacement.For]).
// It is the lone-event form of [PutAll], with its steps: the counters that can be put, replaced, then put; it saves the allocations of a batch of one.
// The counters a permanent enters with are replaced before it enters ([EnteringWith]) and put once it has ([PutEntering]).
func put(w *world.State, g Asks, p model.ProposedCounters) {
	addProposed(w, g, replaced(w, g, p, asEntering{}, func(p model.ProposedCounters) replacement.Process[model.ProposedCounters] {
		return replacement.NewProcess(p, replacement.For(w, p))
	}))
}

// replaced returns the counters that would be put as they will be: without those of a kind a rule in force says the player can't get, or the permanent can't have
// put on it (122.1, 122.6), which no replacement effect sees (614.17c), then as the replacement effects of the process make them (614.1a, 616.1).
// The one who orders them is the affected player, or the controller of the affected permanent (616.1). No counter put is no event: nothing is replaced if none is left.
func replaced(w *world.State, g Asks, p model.ProposedCounters, entering asEntering, process func(model.ProposedCounters) replacement.Process[model.ProposedCounters],
) model.ProposedCounters {
	if p.Counters = puttable(w, p, entering); p.Counters.IsZero() {
		return p
	}
	return replacement.Replace(w, g, process(p))
}

// OnPermanents returns n counters of the kind to be put on each of the objects that is a permanent, by the player putter returns for it (122.6, 122.6a);
// none if the value is no kind of counter ([IsKind]).
func OnPermanents(w *world.State, putter func(model.ObjectID) model.PlayerID, kind model.CounterKind, n int, ids []model.ObjectID) []model.ProposedCounters {
	if !IsKind(kind) {
		return nil
	}
	var proposed []model.ProposedCounters
	for _, id := range ids {
		if w.Objects.Permanent(id) != nil {
			proposed = append(proposed, model.ProposedCounters{Putter: putter(id), Object: id, Counters: model.CountersOf(kind, n)})
		}
	}
	return proposed
}

// PutAll puts the counters on each permanent or player at once, as [put] puts them on one: the replacement effects of all of them are applied
// before any is put, the choices players make for them in APNAP order (616.1, 101.4), as a proliferating puts counters on permanents of several players.
func PutAll(w *world.State, g Asks, ps []model.ProposedCounters) {
	w.Batch.Begin()
	defer w.End(g)
	events := make([]replacement.Process[model.ProposedCounters], 0, len(ps))
	for _, p := range ps {
		if p.Counters = Puttable(w, p); !p.Counters.IsZero() {
			events = append(events, replacement.NewProcess(p, replacement.For(w, p)))
		}
	}
	replacement.ReplaceAll(w, g, events)
	for i := range events {
		addProposed(w, g, events[i].Event)
	}
}

// addProposed puts the counters as the replacement effects have modified them (614.6), at once, each kind put on an object an event of its own (603.2).
func addProposed(w *world.State, g eventbatch.Closing, p model.ProposedCounters) {
	w.Batch.Begin()
	defer w.End(g)
	for kind, n := range p.Counters.All() {
		if p.Object != 0 {
			had := w.Objects.Object(p.Object).Counters.Of(kind)
			Add(w, g, p.Object, kind, n)
			w.Record(model.CountersPut{
				Object: p.Object, Putter: p.Putter, Kind: kind, Had: had, Has: had + n,
				EnteredThisTurn: w.Objects.EnteredIn(p.Object, w.Turn.Number()),
			}, g)
		} else {
			AddToPlayer(w, g, p.Player, kind, n)
		}
	}
}

// AddToPlayer gives the player n counters of the kind, after the replacement effects (122.6): only [addProposed] and the setup of a test call it.
// A static ability's filter may read their poison counters (model.View.PoisonCounters), so the layers are told, then the batch of the change closes.
func AddToPlayer(w *world.State, g eventbatch.Closing, p model.PlayerID, kind model.CounterKind, n int) {
	w.Batch.Begin()
	defer w.End(g)
	defer w.Layers.Changed() // 611.3a: before the batch closes
	w.Players.AddCounters(p, kind, n)
}

// Puttable returns the counters that would be put but those of the kinds a rule in force keeps from being put: [model.CantGetCounters] about the player who would get them,
// or [model.CantHaveCountersPut] whose scope covers the permanent they would be put on (Melira, Sylvok Outcast). It reads the rules in force only for counters to put.
func Puttable(w *world.State, p model.ProposedCounters) model.Counters {
	return puttable(w, p, asEntering{})
}

// PuttableEntering is [Puttable] for the permanent that would enter, read as it would exist (614.17d): [replacement.AsItWouldExist] reads it without the others.
func PuttableEntering(w *world.State, g Asks, as *layers.Row, c model.Counters) model.Counters {
	return puttable(w, model.ProposedCounters{Object: as.ID, Counters: c}, asEntering{g: g, as: as})
}

// puttable is [Puttable] also for a permanent that would enter, as being as it would exist, read with the rules in force as it would (614.12, 614.17d): those of the permanents
// there, then its own, which would apply once it is there ("This creature can't have counters put on it"). entering is the zero value for what is there already.
func puttable(w *world.State, p model.ProposedCounters, entering asEntering) model.Counters {
	c := p.Counters
	if c.IsZero() {
		return c
	}
	if p.Object != 0 {
		return puttableOnObject(w, p.Object, c, entering)
	}
	cant := rules.InForce[model.CantGetCounters](w)
	for i := range cant {
		if r := &cant[i]; r.Mod.About(r.View, p.Player) {
			c = c.With(r.Mod.Kind, 0)
		}
	}
	return c
}

// puttableOnObject is [puttable] for the counters c that would be put on the object.
func puttableOnObject(w *world.State, id model.ObjectID, c model.Counters, entering asEntering) model.Counters {
	cant := rules.InForce[model.CantHaveCountersPut](w)
	as := entering.as
	if as != nil {
		// no timestamp: prohibitions apply in any order
		own := rules.AppendEffectsOf(nil, entering, as.ID, model.ZoneBattlefield, as.Characteristics, 0)
		cant = append(cant, rules.Of[model.CantHaveCountersPut](entering, own)...)
	}
	if len(cant) == 0 {
		return c
	}
	var obj model.Object
	if as != nil {
		obj = w.Objects.ObjectIn(as.ID, as.Characteristics, as.State)
	} else {
		obj = w.Object(id)
	}
	for i := range cant {
		if r := &cant[i]; r.Covers(obj) {
			c = c.With(r.Mod.Kind, 0)
		}
	}
	return c
}

// Add puts n counters of the kind on the object, the last step of putting them (122.6), after the replacement effects:
// only [addProposed], the building of a game from a start and the setup of a test call it, and what puts counters on a card in exile,
// which no rule or effect about counters put on a permanent is about (122.6): suspend's time counters.
// It puts none for n at 0 or less (107.1b), which gives no counter a timestamp.
func Add(w *world.State, g eventbatch.Closing, id model.ObjectID, kind model.CounterKind, n int) {
	if n <= 0 {
		return
	}
	w.Batch.Begin()
	defer w.End(g)
	defer w.Layers.Changed() // 613.4c, 613.1f: before the batch closes
	w.Objects.SetCounters(id, kind, w.Objects.Object(id).Counters.Of(kind)+n)
	at := w.Layers.Tick()
	if _, ok := kind.Keyword(); ok {
		w.Objects.StampCounters(id, kind, at) // 613.7c: every counter of the kind has the timestamp of the new one
	}
}

// Remove removes n counters of the kind from the object (122.1, 704.5q); every removal goes through it.
// A kind of keyword counter none is left of takes its timestamp with it, and its keyword (122.1b).
// What it removes is recorded, which "when the last counter is removed" triggers on (603.2).
func Remove(w *world.State, g eventbatch.Closing, id model.ObjectID, kind model.CounterKind, n int) {
	w.Batch.Begin()
	defer w.End(g)
	had := w.Objects.Object(id).Counters.Of(kind)
	w.Objects.SetCounters(id, kind, had-n)
	has := w.Objects.Object(id).Counters.Of(kind)
	if has == 0 {
		w.Objects.UnstampCounters(id, kind)
	}
	w.Layers.Changed() // 613.4c, 613.1f: before the event is looked at, and the batch closes
	if has < had {
		w.Record(model.CountersRemoved{Object: id, Kind: kind, Had: had, Has: has}, g)
	}
}

// Options returns one option of [choices.OptionKindCounter] for each counter on the objects, for a player to choose those to remove, as a cost (118.3) or as a spell or ability resolves.
func Options(w *world.State, ids ...model.ObjectID) []choices.Option {
	var options []choices.Option
	for _, id := range ids {
		for kind, n := range w.Objects.Object(id).Counters.All() {
			for range n {
				options = append(options, choices.Option{Kind: choices.OptionKindCounter, Object: id, Counter: kind})
			}
		}
	}
	return options
}

// RemoveChosen removes the counters of the options ([Options]), one each, all at once (122.1, 603.10a).
func RemoveChosen(w *world.State, g eventbatch.Closing, chosen []choices.Option) {
	w.Batch.Begin()
	for _, o := range chosen {
		Remove(w, g, o.Object, o.Counter, 1)
	}
	w.End(g)
}

// Proliferate has player p proliferate (701.34), as the spell or ability resolving directs, as many times as the replacement effects that apply to it make it: once, or twice with Tekuthal (614.1a).
// Each time is a proliferating of its own, with its own choices (701.34a), which "whenever you proliferate" triggers on.
func Proliferate(w *world.State, g Asks, p model.PlayerID, resolving model.ObjectID) {
	would := model.ProposedProliferate{Player: p, Times: 1}
	e := replacement.Replace(w, g, replacement.NewProcess(would, replacement.For(w, would)))
	for range e.Times {
		proliferateOnce(w, g, p, resolving)
	}
}

// proliferateOnce has player p choose any number of permanents and players that have a counter, then gives each one more counter of each kind it has (701.34a),
// which the player puts (122.6a): through the replacement effects of counters put on each.
func proliferateOnce(w *world.State, g Asks, p model.PlayerID, resolving model.ObjectID) {
	c := choices.Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: model.ActionProliferate}}
	for _, id := range w.Battlefield() {
		if !w.Objects.Object(id).Counters.IsZero() {
			c.Options = append(c.Options, choices.Option{Kind: choices.OptionKindObject, Object: id})
		}
	}
	for q := range w.Count() {
		if w.InGame(q) && !w.Players.Counters(q).IsZero() {
			c.Options = append(c.Options, choices.Option{Kind: choices.OptionKindPlayer, Player: q})
		}
	}
	c.Most = len(c.Options)
	chosen := g.Choose(c)
	proposed := make([]model.ProposedCounters, len(chosen))
	for i, o := range chosen {
		if o.Kind == choices.OptionKindPlayer {
			proposed[i] = model.ProposedCounters{Putter: p, Player: o.Player, Counters: w.Players.Counters(o.Player).OneOfEach()}
		} else {
			proposed[i] = model.ProposedCounters{Putter: p, Object: o.Object, Counters: w.Objects.Object(o.Object).Counters.OneOfEach()}
		}
	}
	w.Batch.Begin()
	PutAll(w, g, proposed)
	w.Record(model.Proliferated{Player: p}, g)
	w.End(g)
}

// IsKind reports whether the value is a kind of counter, one that can be put.
func IsKind(kind model.CounterKind) bool { return kind > 0 && kind <= model.CounterKindFinality }
