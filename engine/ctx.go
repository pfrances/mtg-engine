package engine

import (
	"slices"

	"mtg-engine/engine/internal/attaching"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/doublefaced"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/libraries"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// view is the game as an ability of the source sees it, for its controller.
type view struct {
	g      *Game
	source ObjectID
	you    PlayerID
	x      int // the value of X (107.3)
	paid   []ObjectID
	// table is, while the layers apply, the objects as they have made them so far, which the view reads rather than compute them again.
	table []layers.Row
}

var _ model.View = (*view)(nil)

func (g *Game) view(source ObjectID, you PlayerID) *view {
	v := g.viewValue(source, you)
	return &v
}

// viewValue is [Game.view] as a value, for what holds the view within itself or in a local, so that it needn't go to the heap.
func (g *Game) viewValue(source ObjectID, you PlayerID) view {
	return view{g: g, source: source, you: you}
}

// viewOfTable returns the game as the source sees it for the player while the layers apply to the table ([view.table]), in the view given, one this returned before,
// or in a new one for nil.
func (g *Game) viewOfTable(into model.View, source ObjectID, you PlayerID, table []layers.Row) model.View {
	v, ok := into.(*view)
	if !ok {
		v = &view{}
	}
	*v = g.viewValue(source, you)
	v.table = table
	return v
}

// viewOf returns the game as the spell or ability on the stack sees it.
func (g *Game) viewOf(id ObjectID) *view {
	cast := g.objects.Object(id).Cast()
	return &view{g: g, source: g.Source(id), you: g.controller(id), x: cast.X, paid: cast.Paid}
}

func (v *view) You() PlayerID    { return v.you }
func (v *view) Source() ObjectID { return v.source }
func (v *view) X() int           { return v.x }
func (v *view) SpellsCast(p PlayerID) int {
	if !v.g.players.IsPlayer(p) {
		return 0
	}
	return v.g.spellCasting.spellsCast(p)
}

func (v *view) Paid() []ObjectID              { return slices.Clone(v.paid) }
func (v *view) Life(p PlayerID) int           { return v.g.Life(p) }
func (v *view) PoisonCounters(p PlayerID) int { return v.g.PoisonCounters(p) }

func (v *view) Permanents(f ObjectFilter) []ObjectID {
	return v.matching(v.g.objects.Battlefield(), &f)
}

// CanBeAttached reads the table while the layers apply (see [view.table]): the attachment and the permanent as the layers have made them so far, "you" in the enchant ability being
// the controller the table gives the attachment, or its owner's state if it is no permanent. What isn't a row of the table isn't on the battlefield, and can't be enchanted.
func (v *view) CanBeAttached(attachment, to ObjectID) bool {
	if !v.g.objects.Known(attachment) {
		return false
	}
	if v.table == nil {
		return attaching.CanBeAttached((*attachingPort)(v.g), attachment, to)
	}
	rows := func(id ObjectID) *layers.Row {
		if i := slices.IndexFunc(v.table, func(r layers.Row) bool { return r.ID == id }); i >= 0 {
			return &v.table[i]
		}
		return nil
	}
	a, on := rows(attachment), rows(to)
	if on == nil || attachment == to {
		return false
	}
	if a == nil {
		c := v.g.characteristicsIn(attachment, v.g.layers.OwnState((*layersPort)(v.g), attachment))
		a = &layers.Row{ID: attachment, State: v.g.layers.OwnState((*layersPort)(v.g), attachment), Characteristics: &c}
	}
	as := &view{g: v.g, source: attachment, you: a.State.Controller, table: v.table}
	return attaching.CanBeAttachedAs((*attachingView)(as), a.Characteristics, on.Characteristics.Types, to)
}

func (v *view) Graveyard(p PlayerID, f ObjectFilter) []ObjectID {
	if !v.g.players.IsPlayer(p) {
		return nil
	}
	return v.matching(v.g.Graveyard(p), &f)
}

func (v *view) Hand(p PlayerID, f ObjectFilter) []ObjectID { return v.matching(v.g.Hand(p), &f) }

// matching returns the objects that match the filter, in a slice of its own.
func (v *view) matching(ids []ObjectID, f *ObjectFilter) []ObjectID {
	var matching []ObjectID
	for _, id := range ids {
		if v.matches(f, id) {
			matching = append(matching, id)
		}
	}
	return matching
}

func (v *view) Object(id ObjectID) model.Object {
	if !v.g.objects.Known(id) {
		return model.Object{}
	}
	if i := slices.IndexFunc(v.table, func(r layers.Row) bool { return r.ID == id }); i >= 0 {
		return v.g.objects.ObjectIn(id, v.table[i].Characteristics, v.table[i].State) // the row in the state it is computed in
	}
	return v.g.objectOf(id)
}

// objectOf returns the object as a card sees it, with the characteristics it has.
func (g *Game) objectOf(id ObjectID) model.Object { return g.objectWith(id, g.characteristics(id)) }

// objectWith returns the object as a card sees it, with those characteristics: its own, or those the layers have made so far (613.1).
func (g *Game) objectWith(id ObjectID, c layers.Characteristics) model.Object {
	st := g.objects.Object(id).ObjectState
	st.Controller = g.controller(id) // layer 2 may have changed the controller (613.1b)
	return g.objects.ObjectIn(id, &c, st)
}

func (v *view) Opponents() []PlayerID {
	return slices.DeleteFunc(v.Players(), func(p PlayerID) bool { return p == v.you })
}

func (v *view) Players() []PlayerID { return v.g.players.InAPNAPOrder(v.g.turn.Active()) }

func (v *view) InGame(p PlayerID) bool { return v.g.players.InGame(p) }

// resolution is a spell or ability of a card of a [Catalog] resolving: every action goes through the engine's own path for it.
type resolution struct {
	view

	object ObjectID // the spell or ability resolving
}

var _ model.Ctx = (*resolution)(nil)

// end ends the resolution: a card that kept it acts on nothing and sees nothing from then on, a game without players or objects.
func (r *resolution) end() {
	r.g = &Game{objects: objects.NewTable(0), chooser: DefaultChooser{}}
}

func (r *resolution) Choose(p PlayerID, purpose model.Purpose, among []ObjectID) (chosen ObjectID, ok bool) {
	return choosing.First(r.ChooseSome(p, purpose, 1, 1, among))
}

func (r *resolution) MayChoose(p PlayerID, purpose model.Purpose, among []ObjectID) (chosen ObjectID, ok bool) {
	return choosing.First(r.ChooseSome(p, purpose, 0, 1, among))
}

func (r *resolution) ChooseSome(p PlayerID, purpose model.Purpose, least, most int, among []ObjectID) []ObjectID {
	var objects []ObjectID
	for _, o := range r.choose(p, Choice{Purpose: purpose, Options: choosing.ObjectOptions(among), Least: least, Most: most}) {
		objects = append(objects, o.Object)
	}
	return objects
}

func (r *resolution) ChoosePlayer(p PlayerID, purpose model.Purpose, among []PlayerID) (chosen PlayerID, ok bool) {
	var options []Option
	for _, q := range among {
		options = append(options, Option{Kind: OptionKindPlayer, Player: q})
	}
	o, ok := choosing.First(r.choose(p, Choice{Purpose: purpose, Options: options, Least: 1, Most: 1}))
	return o.Player, ok
}

func (r *resolution) ChooseNumber(p PlayerID, purpose model.Purpose, least, most int) int {
	var options []Option
	for n := least; n <= most; n++ {
		options = append(options, Option{Kind: OptionKindNumber, Number: n})
	}
	o, ok := choosing.First(r.choose(p, Choice{Purpose: purpose, Options: options, Least: 1, Most: 1}))
	if !ok {
		return least
	}
	return o.Number
}

func (r *resolution) ChooseColor(p PlayerID, purpose model.Purpose) Color {
	var options []Option
	for _, c := range [...]Color{ColorWhite, ColorBlue, ColorBlack, ColorRed, ColorGreen} {
		options = append(options, Option{Kind: OptionKindColor, Color: c})
	}
	o, _ := choosing.First(r.choose(p, Choice{Purpose: purpose, Options: options, Least: 1, Most: 1}))
	return o.Color
}

func (r *resolution) ChooseOption(p PlayerID, purpose model.Purpose, options ...string) int {
	o, _ := choosing.First(r.choose(p, Choice{Purpose: purpose, Options: choosing.TextOptions(options), Least: 1, Most: 1}))
	return o.Number
}

func (r *resolution) Order(p PlayerID, purpose model.Purpose, ids []ObjectID) []ObjectID {
	var objects []ObjectID
	for _, o := range r.choose(p, Choice{Purpose: purpose, Options: choosing.ObjectOptions(ids), Least: len(ids), Most: len(ids), Ordered: true}) {
		objects = append(objects, o.Object)
	}
	return objects
}

func (r *resolution) May(p PlayerID, purpose model.Purpose) bool {
	return len(r.choose(p, Choice{Purpose: purpose, Options: []Option{{Kind: OptionKindDo}}, Most: 1})) > 0
}

func (r *resolution) MayPay(p PlayerID, purpose model.Purpose) bool {
	return r.g.players.InGame(p) && r.May(p, purpose)
}

// choose returns the options the player, or the one who chooses for them, chooses; none if nobody can.
func (r *resolution) choose(p PlayerID, c Choice) []Option {
	p, ok := r.whoChooses(p)
	if !ok {
		return nil
	}
	c.Player, c.Object = p, r.object
	c.Most = min(c.Most, len(c.Options))
	c.Least = max(min(c.Least, c.Most), 0)
	return r.g.choose(c)
}

// whoChooses returns the player who makes a choice required of the player: for one who has left the game, the next opponent of the controller in turn order,
// or else the controller (800.4g); ok is false if there is none.
// TODO(#169): let the controller choose which player does.
func (r *resolution) whoChooses(p PlayerID) (chooser PlayerID, ok bool) {
	switch {
	case r.g.players.InGame(p):
		return p, true
	case !r.g.players.IsPlayer(p):
		return 0, false
	}
	for range r.g.players.Count() {
		p = r.g.players.NextInGame(p)
		if p != r.you {
			return p, true
		}
	}
	return r.you, r.g.players.InGame(r.you)
}

func (r *resolution) Counter(ids ...ObjectID) []model.LeftZone {
	return r.move(ids, zoneGraveyard, func(id ObjectID) bool { return r.g.stackResolving.canBeCountered((*stackResolvingPort)(r.g), id) })
}

func (r *resolution) CreateTokens(token *model.OracleCard, n int) []ObjectID {
	if token.Check() != nil {
		return nil
	}
	def := cardtext.Compile(token)
	var created []ObjectID
	r.g.batch.begin()
	for range max(n, 0) {
		if id := r.g.zoneChanges.createToken((*zoneChangesPort)(r.g), def, r.you); id != 0 {
			created = append(created, id)
		}
	}
	r.g.batch.end((*batchPort)(r.g))
	return created
}

func (r *resolution) Damage(source ObjectID, n int, to ...model.Recipient) {
	var dealt []model.ProposedDamage
	for _, t := range to {
		p, toPlayer := t.Player()
		id, toPermanent := t.Object()
		if toPlayer && r.g.players.InGame(p) || toPermanent && r.g.objects.Permanent(id) != nil {
			dealt = append(dealt, model.ProposedDamage{Source: source, Amount: n, To: t})
		}
	}
	r.g.damage.dealDamage((*damagePort)(r.g), dealt)
}

func (r *resolution) Tap(ids ...ObjectID) { r.tapOrUntap(ids, true) } // 701.26a

func (r *resolution) Untap(ids ...ObjectID) { r.tapOrUntap(ids, false) } // 701.26b

// tapOrUntap taps or untaps the permanents among the objects, all at once (608.2f): only an untapped permanent can be tapped, and only a tapped one untapped (701.26a-b),
// so one that is already as wanted is left as it is, with no change to start a generation.
func (r *resolution) tapOrUntap(ids []ObjectID, tapped bool) {
	r.g.batch.begin()
	defer r.g.batch.end((*batchPort)(r.g))
	for _, id := range ids {
		if p := r.g.objects.Permanent(id); p != nil && p.Tapped() != tapped {
			r.g.zoneChanges.setTapped((*zoneChangesPort)(r.g), id, tapped)
		}
	}
}

func (r *resolution) Create(until model.Duration, c model.Continuous) {
	r.g.effects.create((*effectsPort)(r.g), r.source, r.you, until, c)
}

func (r *resolution) Destroy(ids ...ObjectID) []model.LeftZone {
	return r.g.permanents.destroy((*permanentsPort)(r.g), ids...)
}

func (r *resolution) Draw(n int, players ...PlayerID) []model.LeftZone {
	var drawn []model.LeftZone
	for _, p := range r.g.players.APNAP(r.g.turn.Active(), players) {
		for _, q := range players {
			if q != p {
				continue
			}
			for range n {
				if left, ok := libraries.Draw((*librariesPort)(r.g), p); ok && left.To == zoneHand {
					drawn = append(drawn, left) // a draw replaced, as by 903.9b, isn't one (121.6c)
				}
			}
		}
	}
	return drawn
}

func (r *resolution) Exile(ids ...ObjectID) []model.LeftZone {
	return r.move(ids, zoneExile, r.isNotAbility)
}

func (r *resolution) ExileTop(n int, players ...PlayerID) []model.LeftZone {
	ids := r.topCards(n, players)
	return r.Exile(ids...)
}

// topCards returns the top n cards of each player's library, the topmost first (the library is stored bottom first).
func (r *resolution) topCards(n int, players []PlayerID) []ObjectID {
	var ids []ObjectID
	r.each(players, func(p PlayerID) {
		ids = append(ids, r.g.objects.TopOf(p, n)...)
	})
	return ids
}

func (r *resolution) Mill(n int, players ...PlayerID) []model.LeftZone {
	ids := r.topCards(n, players)
	return r.move(ids, zoneGraveyard, r.isNotAbility)
}

func (r *resolution) GainLife(n int, players ...PlayerID) int {
	gained := 0
	r.each(players, func(p PlayerID) { gained += r.g.players.GainLife((*playersPort)(r.g), p, n) })
	return gained
}

func (r *resolution) GetCounters(kind CounterKind, n int, players ...PlayerID) {
	if !isCounterKind(kind) {
		return
	}
	var proposed []model.ProposedCounters
	for _, p := range players {
		if r.g.players.InGame(p) {
			proposed = append(proposed, model.ProposedCounters{Putter: r.you, Player: p, Counters: model.CountersOf(kind, n)})
		}
	}
	r.g.counters.putCountersAll((*countersPort)(r.g), proposed)
}

func (r *resolution) Goad(ids ...ObjectID) {
	r.together(ids, func(id ObjectID) {
		if r.g.objects.Permanent(id) != nil && r.g.isCreature(id) {
			r.g.effects.designate(designation{kind: designationGoaded, holder: id, by: r.you, until: durationOf(r.you, r.g.turn.Number(), model.UntilYourNextTurn)})
		}
	})
}

func (r *resolution) Attach(attachment, to ObjectID) bool {
	moved := false
	r.together([]ObjectID{attachment}, func(id ObjectID) { moved = attaching.Attach((*attachingPort)(r.g), id, to) })
	return moved
}

// Transform has the permanents that transform at once receive their new timestamps in APNAP order of their controllers, each controller's in the order they choose (613.7m, 613.7g).
func (r *resolution) Transform(ids ...ObjectID) []ObjectID {
	cannot := func(id ObjectID) bool {
		if r.g.objects.Permanent(id) == nil {
			return true
		}
		_, ok := doublefaced.OtherFace((*doubleFacedPort)(r.g), id)
		return !ok
	}
	if slices.ContainsFunc(ids, cannot) {
		ids = slices.DeleteFunc(slices.Clone(ids), cannot) // the caller's slice is left as it is
	}
	var done []ObjectID
	r.together(r.inPlayersOrder(ids, r.g.controller, model.ActionOrderTimestamps), func(id ObjectID) {
		if o := r.g.objects.Object(r.object); o.Ability() != nil && o.Source == id && o.SourceTurnedOver() != r.g.objects.Object(id).TurnedOver() {
			return // 701.27g: it has transformed since the ability was put on the stack
		}
		if doublefaced.Transform((*doubleFacedPort)(r.g), id) {
			done = append(done, id)
		}
	})
	return done
}

func (r *resolution) LoseLife(n int, players ...PlayerID) int {
	lost := 0
	r.each(players, func(p PlayerID) { lost += r.g.players.LoseLife((*playersPort)(r.g), p, n) })
	return lost
}

func (r *resolution) MayPayLife(p PlayerID, n int) bool {
	return r.g.costs.mayPayLife((*costsPort)(r.g), p, n, r.object)
}

func (r *resolution) MayPayMana(p PlayerID, cost ManaCost) bool {
	c := paying(Cost{Mana: cost}, r.g.effects.spendingNow((*effectsPort)(r.g), p)) // 609.4b
	if !r.g.players.InGame(p) || r.g.costs.checkCost((*costsPort)(r.g), p, r.object, c, 0, r.g.mana.manaSources((*costsPort)(r.g), p, true)) != nil || !r.MayPay(p, model.Purpose{Action: model.ActionPayMana}) {
		return false // 608.2d: a player can't choose to pay what they can't
	}
	return r.g.mana.payDuringResolution((*costsPort)(r.g), p, r.object, c)
}

func (r *resolution) Proliferate() { r.g.counters.proliferate((*countersPort)(r.g), r.you, r.object) }

func (r *resolution) PutCounters(kind CounterKind, n int, ids ...ObjectID) {
	if !isCounterKind(kind) {
		return
	}
	var proposed []model.ProposedCounters
	for _, id := range ids {
		if r.g.objects.Permanent(id) != nil {
			proposed = append(proposed, model.ProposedCounters{Putter: r.you, Object: id, Counters: model.CountersOf(kind, n)})
		}
	}
	r.g.counters.putCountersAll((*countersPort)(r.g), proposed)
}

func (r *resolution) PutOntoBattlefield(ids ...ObjectID) []model.LeftZone {
	return r.putOntoBattlefield(ids, false)
}

func (r *resolution) PutOntoBattlefieldTapped(ids ...ObjectID) []model.LeftZone {
	return r.putOntoBattlefield(ids, true)
}

func (r *resolution) PutOntoBattlefieldUnder(p PlayerID, tapped bool, ids ...ObjectID) []model.LeftZone {
	if !r.g.players.InGame(p) {
		return nil
	}
	return r.putOntoBattlefieldUnder(p, ids, tapped)
}

func (r *resolution) PutOntoBattlefieldUnderOwners(ids ...ObjectID) []model.LeftZone {
	return r.putOntoBattlefieldUnderEach(ids, r.g.objects.Owner, false)
}

// PutOntoBattlefieldThatIs creates the effect in the batch of the permanents entering, once they have, before it closes: what triggers on their entering is looked for as it closes
// ([eventBatch.close]), and sees them with it (611.3c), and the effect is stamped after them (613.7n).
// The replacement effects that modify how they enter are applied before the effect exists, where 614.12 has them see it (see #216 in [replacement.ForMove]):
// the engine reads a permanent as it would exist for its own replacement effects alone, which an effect of a type, Liliana, Death's Majesty's, neither adds nor removes.
func (r *resolution) PutOntoBattlefieldThatIs(mods []model.Mod, ids ...ObjectID) []model.LeftZone {
	r.g.batch.begin()
	defer r.g.batch.end((*batchPort)(r.g))
	put := r.putOntoBattlefield(ids, false)
	r.g.effects.create((*effectsPort)(r.g), r.source, r.you, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects(model.Became(put)), Mods: mods}) // 611.2e: those that went elsewhere aren't permanents, which create leaves out
	return put
}

func (r *resolution) putOntoBattlefield(ids []ObjectID, tapped bool) []model.LeftZone {
	return r.putOntoBattlefieldUnder(r.you, ids, tapped)
}

func (r *resolution) putOntoBattlefieldUnder(p PlayerID, ids []ObjectID, tapped bool) []model.LeftZone {
	return r.putOntoBattlefieldUnderEach(ids, func(ObjectID) PlayerID { return p }, tapped)
}

// putOntoBattlefieldUnderEach puts the cards that can be onto the battlefield at once (608.2f), each under the control of the player under gives for it, tapped if asked.
// They receive their timestamps as they enter in APNAP order of their controllers, each controller's in the order they choose (613.7m).
// They enter one after another in that order, in one batch: so each controller makes all the choices of how theirs enter, the counters they enter with included
// (614.1c, 122.6, 616.2), before the next controller makes any (101.4), where [zoneChanges.moveAll] would ask the counters' choices only once every move has been replaced.
func (r *resolution) putOntoBattlefieldUnderEach(ids []ObjectID, under func(ObjectID) PlayerID, tapped bool) []model.LeftZone {
	cannot := func(id ObjectID) bool {
		return !r.g.objects.Exists(id) || r.g.objects.Object(id).Zone == zoneBattlefield || !r.g.characteristics(id).Types.IsPermanent()
	}
	if slices.ContainsFunc(ids, cannot) {
		ids = slices.DeleteFunc(slices.Clone(ids), cannot) // the caller's slice is left as it is
	}
	ordered := r.inPlayersOrder(ids, under, model.ActionOrderTimestamps)
	r.g.batch.begin()
	defer r.g.batch.end((*batchPort)(r.g))
	r.g.zoneChanges.knowTogether((*zoneChangesPort)(r.g), ordered) // they leave their zones together (608.2h, 603.10a)
	moved := make([]model.LeftZone, len(ordered))
	for i, id := range ordered {
		moved[i] = r.g.zoneChanges.move((*zoneChangesPort)(r.g), objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneBattlefield, Controller: under(id)}, Tapped: tapped})
	}
	r.g.objects.ForgetThoseThatStayed(ordered)
	return moved
}

func (r *resolution) Search(p PlayerID, f ObjectFilter) (found ObjectID, ok bool) {
	p, ok = r.whoChooses(p)
	if !ok {
		return 0, false
	}
	found = libraries.Search((*librariesPort)(r.g), p, f, r.object)
	return found, found != 0
}

func (r *resolution) Shuffle(players ...PlayerID) {
	r.each(players, func(p PlayerID) { libraries.Shuffle((*librariesPort)(r.g), p) })
}

func (r *resolution) RemoveUpTo(n int, id ObjectID) int {
	if r.g.objects.Permanent(id) == nil {
		return 0
	}
	c := Choice{Purpose: model.Purpose{Action: model.ActionRemoveCounters}, Most: max(n, 0)}
	c.Options = r.g.costs.counterOptions((*costsPort)(r.g), id)
	removed := r.choose(r.you, c)
	r.g.costs.removeChosenCounters((*costsPort)(r.g), removed)
	return len(removed)
}

func (r *resolution) ReturnToHand(ids ...ObjectID) []model.LeftZone {
	return r.move(ids, zoneHand, r.isNotAbility)
}

func (r *resolution) SacrificeChosen(n int, f ObjectFilter, players ...PlayerID) []model.LeftZone {
	return r.g.permanents.sacrificeEach((*permanentsPort)(r.g), players, func(_ PlayerID, id ObjectID) bool { return r.matches(&f, id) }, max(n, 0), r.object)
}

func (r *resolution) Trigger(reflexive model.ReflexiveTriggering) {
	r.g.triggers.triggerReflexive((*triggersPort)(r.g), r.source, r.you, reflexive)
}

func (r *resolution) CreateDelayedTrigger(a model.TriggeredAbility) {
	r.g.triggers.createDelayed((*triggersPort)(r.g), r.source, r.you, a) // 603.7d-e
}

func (r *resolution) isNotAbility(id ObjectID) bool { return !r.g.objects.IsAbility(id) }

// move moves the objects that can be to the zone of their owners at once (608.2f), as one event ([zoneChanges.moveAll]), and returns what happened: where each really went,
// as a replacement may put it elsewhere (614.1a). An ability ceases to exist instead.
func (r *resolution) move(ids []ObjectID, to zone, can func(ObjectID) bool) []model.LeftZone {
	var moved []model.LeftZone
	var ms []objects.ZoneMove
	r.g.batch.begin() // the abilities ceasing to exist and the moves are one event
	defer r.g.batch.end((*batchPort)(r.g))
	for _, id := range ids {
		if !r.g.objects.Exists(id) || !can(id) {
			continue // gone already, or not moved by this action
		}
		if r.g.objects.IsAbility(id) {
			moved = append(moved, model.LeftZone{Object: id, From: r.g.objects.Object(id).Zone})
			r.g.zoneChanges.removeObject((*zoneChangesPort)(r.g), id)
			continue
		}
		ms = append(ms, objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: to}})
	}
	return append(moved, r.g.zoneChanges.moveAll((*zoneChangesPort)(r.g), ms)...)
}

// together does the action to all the objects at once (608.2f), as one event, leaving out those that don't exist anymore:
// as many times as it is given an object, which can be a target twice (115.3).
func (r *resolution) together(ids []ObjectID, act func(ObjectID)) {
	r.g.batch.begin()
	for _, id := range ids {
		if r.g.objects.Exists(id) {
			act(id)
		}
	}
	r.g.batch.end((*batchPort)(r.g))
}

// inPlayersOrder returns the objects in the order the players make a choice they would make at the same time (101.4): grouped by the player playerOf gives for each,
// the players in APNAP order, and each player's objects in the order that player chooses for the action. It is the order of 401.4's "in any order" across libraries,
// and the order in which objects that receive a timestamp at the same time receive it (613.7m). It leaves out the objects of a player who has left the game.
func (r *resolution) inPlayersOrder(ids []ObjectID, playerOf func(ObjectID) PlayerID, action model.Action) []ObjectID {
	if len(ids) == 1 && r.g.players.InGame(playerOf(ids[0])) {
		return ids // nothing to order, as most instructions have: no allocation
	}
	players := make([]PlayerID, len(ids))
	for i, id := range ids {
		players[i] = playerOf(id)
	}
	ordered := make([]ObjectID, 0, len(ids))
	for _, p := range r.g.players.APNAP(r.g.turn.Active(), players) {
		theirs := make([]ObjectID, 0, len(ids))
		for i, id := range ids {
			if players[i] == p {
				theirs = append(theirs, id)
			}
		}
		ordered = append(ordered, r.Order(p, model.Purpose{Action: action}, theirs)...)
	}
	return ordered
}

// each does the action to all the players still in the game at once (608.2f), as one event, as many times as it is given a player.
func (r *resolution) each(players []PlayerID, act func(PlayerID)) {
	r.g.batch.begin()
	for _, p := range players {
		if r.g.players.InGame(p) {
			act(p)
		}
	}
	r.g.batch.end((*batchPort)(r.g))
}
