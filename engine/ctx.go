package engine

import (
	"slices"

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
	table []layeredRow
}

var _ model.View = (*view)(nil)

func (g *Game) view(source ObjectID, you PlayerID) *view {
	v := g.viewValue(source, you)
	return &v
}

// viewValue is [Game.view] as a value, for what keeps many of them and allocates none (the rules in force, [rule]).
func (g *Game) viewValue(source ObjectID, you PlayerID) view {
	return view{g: g, source: source, you: you}
}

// viewOf returns the game as the spell or ability on the stack sees it.
func (g *Game) viewOf(id ObjectID) *view {
	return &view{g: g, source: g.Source(id), you: g.controller(id), x: g.objects[id].x, paid: g.objects[id].paid}
}

func (v *view) You() PlayerID    { return v.you }
func (v *view) Source() ObjectID { return v.source }
func (v *view) X() int           { return v.x }
func (v *view) SpellsCast(p PlayerID) int {
	if !v.g.isPlayer(p) {
		return 0
	}
	return v.g.spellsCast(p)
}

func (v *view) Paid() []ObjectID              { return slices.Clone(v.paid) }
func (v *view) Life(p PlayerID) int           { return v.g.Life(p) }
func (v *view) PoisonCounters(p PlayerID) int { return v.g.PoisonCounters(p) }

func (v *view) Permanents(f ObjectFilter) []ObjectID { return v.matching(v.g.battlefield, &f) }

// CanBeAttached reads the table while the layers apply (see [view.table]): the attachment and the permanent as the layers have made them so far, "you" in the enchant ability being
// the controller the table gives the attachment, or its owner's state if it is no permanent. What isn't a row of the table isn't on the battlefield, and can't be enchanted.
func (v *view) CanBeAttached(attachment, to ObjectID) bool {
	if !v.g.known(attachment) {
		return false
	}
	if v.table == nil {
		return v.g.canBeAttached(attachment, to)
	}
	rows := func(id ObjectID) *layeredRow {
		if i := slices.IndexFunc(v.table, func(r layeredRow) bool { return r.id == id }); i >= 0 {
			return &v.table[i]
		}
		return nil
	}
	a, on := rows(attachment), rows(to)
	if on == nil || attachment == to {
		return false
	}
	if a == nil {
		c := v.g.characteristicsIn(attachment, v.g.ownState(attachment))
		a = &layeredRow{id: attachment, st: v.g.ownState(attachment), c: &c}
	}
	as := &view{g: v.g, source: attachment, you: a.st.controller, table: v.table}
	return as.canBeAttachedAs(a.c, on.c.types, to)
}

func (v *view) Graveyard(p PlayerID, f ObjectFilter) []ObjectID {
	if !v.g.isPlayer(p) {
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
	if !v.g.known(id) {
		return model.Object{}
	}
	if i := slices.IndexFunc(v.table, func(r layeredRow) bool { return r.id == id }); i >= 0 {
		return v.g.objectIn(id, *v.table[i].c, v.table[i].st) // the row in the state it is computed in
	}
	return v.g.objectOf(id)
}

// objectOf returns the object as a card sees it, with the characteristics it has.
func (g *Game) objectOf(id ObjectID) model.Object { return g.objectWith(id, g.characteristics(id)) }

// inScope reports whether the scope of a rule, as the view reads it, covers the object ([lazyObject.covers]).
func (v *view) inScope(s model.Scope, o model.Object) bool {
	l := builtObject(o)
	return l.covers(v, s)
}

// objectWith returns the object as a card sees it, with those characteristics: its own, or those the layers have made so far (613.1).
func (g *Game) objectWith(id ObjectID, c characteristics) model.Object {
	st := g.objects[id].objectState
	st.controller = g.controller(id) // layer 2 may have changed the controller (613.1b)
	return g.objectIn(id, c, st)
}

// objectIn returns the object as a card sees it, with those characteristics, in the state it is, or would be, in: its zone, its controller, and its form,
// the face that's up of a double-faced card (712.6b-e). Its mana value is calculated as c.mv says: the back face of a nonmodal one has that of its front face (202.3b), a copy of it 0.
func (g *Game) objectIn(id ObjectID, c characteristics, st objectState) model.Object {
	o := &g.objects[id]
	obj := model.Object{
		Name: c.name, ManaCost: c.cost, Supertypes: c.supertypes, Types: c.types, Subtypes: c.subtypes,
		Keywords: c.keywords, Restrictions: c.restrictions, Power: c.power, Toughness: c.toughness, ColorIndicator: c.colorIndicator,
		ID: id, Kind: g.kind(id), Token: g.cards[o.card].token, Zone: seenZone(st.zone),
		Owner: g.owner(id), Controller: st.controller, Counters: o.counters, Tapped: o.tapped, X: o.x, Warped: o.warped,
		AlternativeCost: o.alternativeCost, AttachedTo: o.attachedTo, Form: st.form, Commander: g.cards[o.card].commander,
	}
	switch c.mv {
	case mvFront:
		obj.Transformed, obj.FrontCost = true, g.cards[o.card].entry.ManaCost
	case mvZero:
		obj.Transformed = true // with no mana cost to calculate it from
	case mvOwn:
	}
	return obj
}

func (v *view) Opponents() []PlayerID {
	return slices.DeleteFunc(v.Players(), func(p PlayerID) bool { return p == v.you })
}

func (v *view) Players() []PlayerID { return v.g.inAPNAPOrder() }

func (v *view) InGame(p PlayerID) bool { return v.g.inGame(p) }

// resolution is a spell or ability of a card of a [Catalog] resolving: every action goes through the engine's own path for it.
type resolution struct {
	view

	object ObjectID // the spell or ability resolving
}

var _ model.Ctx = (*resolution)(nil)

// end ends the resolution: a card that kept it acts on nothing and sees nothing from then on, a game without players or objects.
func (r *resolution) end() {
	r.g = &Game{cards: []card{{entry: &entry{}}}, objects: make([]object, 1), chooser: DefaultChooser{}}
}

func (r *resolution) Choose(p PlayerID, purpose model.Purpose, among []ObjectID) (chosen ObjectID, ok bool) {
	return first(r.ChooseSome(p, purpose, 1, 1, among))
}

func (r *resolution) MayChoose(p PlayerID, purpose model.Purpose, among []ObjectID) (chosen ObjectID, ok bool) {
	return first(r.ChooseSome(p, purpose, 0, 1, among))
}

func (r *resolution) ChooseSome(p PlayerID, purpose model.Purpose, least, most int, among []ObjectID) []ObjectID {
	var objects []ObjectID
	for _, o := range r.choose(p, Choice{Purpose: purpose, Options: objectOptions(among), Least: least, Most: most}) {
		objects = append(objects, o.Object)
	}
	return objects
}

func (r *resolution) ChoosePlayer(p PlayerID, purpose model.Purpose, among []PlayerID) (chosen PlayerID, ok bool) {
	var options []Option
	for _, q := range among {
		options = append(options, Option{Kind: OptionKindPlayer, Player: q})
	}
	o, ok := first(r.choose(p, Choice{Purpose: purpose, Options: options, Least: 1, Most: 1}))
	return o.Player, ok
}

func (r *resolution) ChooseNumber(p PlayerID, purpose model.Purpose, least, most int) int {
	var options []Option
	for n := least; n <= most; n++ {
		options = append(options, Option{Kind: OptionKindNumber, Number: n})
	}
	o, ok := first(r.choose(p, Choice{Purpose: purpose, Options: options, Least: 1, Most: 1}))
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
	o, _ := first(r.choose(p, Choice{Purpose: purpose, Options: options, Least: 1, Most: 1}))
	return o.Color
}

func (r *resolution) ChooseOption(p PlayerID, purpose model.Purpose, options ...string) int {
	o, _ := first(r.choose(p, Choice{Purpose: purpose, Options: textOptions(options), Least: 1, Most: 1}))
	return o.Number
}

func (r *resolution) Order(p PlayerID, purpose model.Purpose, ids []ObjectID) []ObjectID {
	var objects []ObjectID
	for _, o := range r.choose(p, Choice{Purpose: purpose, Options: objectOptions(ids), Least: len(ids), Most: len(ids), Ordered: true}) {
		objects = append(objects, o.Object)
	}
	return objects
}

func (r *resolution) May(p PlayerID, purpose model.Purpose) bool {
	return len(r.choose(p, Choice{Purpose: purpose, Options: []Option{{Kind: OptionKindDo}}, Most: 1})) > 0
}

func (r *resolution) MayPay(p PlayerID, purpose model.Purpose) bool {
	return r.g.inGame(p) && r.May(p, purpose)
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

// first returns the first element; ok is false if there is none.
func first[T any](s []T) (e T, ok bool) {
	if len(s) == 0 {
		return e, false
	}
	return s[0], true
}

// whoChooses returns the player who makes a choice required of the player: for one who has left the game, the next opponent of the controller in turn order,
// or else the controller (800.4g); ok is false if there is none.
// TODO: let the controller choose which player does.
func (r *resolution) whoChooses(p PlayerID) (chooser PlayerID, ok bool) {
	switch {
	case r.g.inGame(p):
		return p, true
	case !r.g.isPlayer(p):
		return 0, false
	}
	for range r.g.players {
		p = r.g.nextInGame(p)
		if p != r.you {
			return p, true
		}
	}
	return r.you, r.g.inGame(r.you)
}

func (r *resolution) Counter(ids ...ObjectID) []model.LeftZone {
	return r.move(ids, zoneGraveyard, r.g.canBeCountered)
}

func (r *resolution) CreateTokens(token *model.OracleCard, n int) []ObjectID {
	if token.Check() != nil {
		return nil
	}
	def := newEntry(token)
	var created []ObjectID
	r.g.beginSimultaneous()
	for range max(n, 0) {
		if id := r.g.createToken(def, r.you); id != 0 {
			created = append(created, id)
		}
	}
	r.g.endSimultaneous()
	return created
}

func (r *resolution) Damage(source ObjectID, n int, to ...model.Recipient) {
	var dealt []damage
	for _, t := range to {
		if p, ok := t.Player(); ok && r.g.inGame(p) {
			dealt = append(dealt, damage{source: source, amount: n, player: p})
		} else if id, ok := t.Object(); ok && r.g.permanent(id) != nil {
			dealt = append(dealt, damage{source: source, amount: n, permanent: id})
		}
	}
	r.g.dealDamage(dealt)
}

func (r *resolution) Tap(ids ...ObjectID) { r.tapOrUntap(ids, true) } // 701.26a

func (r *resolution) Untap(ids ...ObjectID) { r.tapOrUntap(ids, false) } // 701.26b

// tapOrUntap taps or untaps the permanents among the objects, all at once (608.2f): only an untapped permanent can be tapped, and only a tapped one untapped (701.26a-b),
// so one that is already as wanted is left as it is, with no change to start a generation.
func (r *resolution) tapOrUntap(ids []ObjectID, tapped bool) {
	r.g.beginSimultaneous()
	defer r.g.endSimultaneous()
	for _, id := range ids {
		if p := r.g.permanent(id); p != nil && p.tapped != tapped {
			r.g.setTapped(id, tapped)
		}
	}
}

func (r *resolution) Create(until model.Duration, c model.Continuous) {
	r.g.create(r.source, r.you, until, c)
}

func (r *resolution) Destroy(ids ...ObjectID) []model.LeftZone {
	return r.g.destroy(ids...)
}

func (r *resolution) Draw(n int, players ...PlayerID) []model.LeftZone {
	var drawn []model.LeftZone
	for _, p := range r.g.apnap(players) {
		for _, q := range players {
			if q != p {
				continue
			}
			for range n {
				if left, ok := r.g.draw(p); ok && left.To == zoneHand {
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
		ids = append(ids, r.g.topOf(p, n)...)
	})
	return ids
}

func (r *resolution) Mill(n int, players ...PlayerID) []model.LeftZone {
	ids := r.topCards(n, players)
	return r.move(ids, zoneGraveyard, r.isNotAbility)
}

func (r *resolution) GainLife(n int, players ...PlayerID) int {
	gained := 0
	r.each(players, func(p PlayerID) { gained += r.g.gainLife(p, n) })
	return gained
}

func (r *resolution) GetCounters(kind CounterKind, n int, players ...PlayerID) {
	if !isCounterKind(kind) {
		return
	}
	var proposed []model.ProposedCounters
	for _, p := range players {
		if r.g.inGame(p) {
			proposed = append(proposed, model.ProposedCounters{Putter: r.you, Player: p, Counters: model.CountersOf(kind, n)})
		}
	}
	r.g.putCountersAll(proposed)
}

func (r *resolution) Goad(ids ...ObjectID) {
	r.together(ids, func(id ObjectID) {
		if r.g.permanent(id) != nil && r.g.isCreature(id) {
			r.g.designate(designation{kind: designationGoaded, holder: id, by: r.you, until: durationOf(r.you, r.g.turn, model.UntilYourNextTurn)})
		}
	})
}

func (r *resolution) Attach(attachment, to ObjectID) bool {
	moved := false
	r.together([]ObjectID{attachment}, func(id ObjectID) { moved = r.g.attach(id, to) })
	return moved
}

// Transform has the permanents that transform at once receive their new timestamps in APNAP order of their controllers, each controller's in the order they choose (613.7m, 613.7g).
func (r *resolution) Transform(ids ...ObjectID) []ObjectID {
	cannot := func(id ObjectID) bool {
		if r.g.permanent(id) == nil {
			return true
		}
		_, ok := r.g.otherFace(id)
		return !ok
	}
	if slices.ContainsFunc(ids, cannot) {
		ids = slices.DeleteFunc(slices.Clone(ids), cannot) // the caller's slice is left as it is
	}
	var done []ObjectID
	r.together(r.inPlayersOrder(ids, r.g.controller, model.ActionOrderTimestamps), func(id ObjectID) {
		if o := &r.g.objects[r.object]; o.ability != nil && o.source == id && o.sourceTurnedOver != r.g.objects[id].turnedOver {
			return // 701.27g: it has transformed since the ability was put on the stack
		}
		if r.g.transform(id) {
			done = append(done, id)
		}
	})
	return done
}

func (r *resolution) LoseLife(n int, players ...PlayerID) int {
	lost := 0
	r.each(players, func(p PlayerID) { lost += r.g.loseLife(p, n) })
	return lost
}

func (r *resolution) MayPayLife(p PlayerID, n int) bool {
	if n < 0 || !r.g.inGame(p) || r.g.payableLife(p) < n || !r.MayPay(p, model.Purpose{Action: model.ActionPayLife}) {
		return false
	}
	r.LoseLife(n, p) // 119.4
	return true
}

func (r *resolution) MayPayMana(p PlayerID, cost ManaCost) bool {
	c := Cost{Mana: cost}.spentAsThough(r.g.spendingNow(p)) // 609.4b
	if !r.g.inGame(p) || r.g.checkCost(p, r.object, c, 0, r.g.manaSources(p, true)) != nil || !r.MayPay(p, model.Purpose{Action: model.ActionPayMana}) {
		return false // 608.2d: a player can't choose to pay what they can't
	}
	return r.g.payDuringResolution(p, r.object, c)
}

func (r *resolution) Proliferate() { r.g.proliferate(r.you, r.object) }

func (r *resolution) PutCounters(kind CounterKind, n int, ids ...ObjectID) {
	if !isCounterKind(kind) {
		return
	}
	var proposed []model.ProposedCounters
	for _, id := range ids {
		if r.g.permanent(id) != nil {
			proposed = append(proposed, model.ProposedCounters{Putter: r.you, Object: id, Counters: model.CountersOf(kind, n)})
		}
	}
	r.g.putCountersAll(proposed)
}

func (r *resolution) PutOntoBattlefield(ids ...ObjectID) []model.LeftZone {
	return r.putOntoBattlefield(ids, false)
}

func (r *resolution) PutOntoBattlefieldTapped(ids ...ObjectID) []model.LeftZone {
	return r.putOntoBattlefield(ids, true)
}

func (r *resolution) PutOntoBattlefieldUnder(p PlayerID, tapped bool, ids ...ObjectID) []model.LeftZone {
	if !r.g.inGame(p) {
		return nil
	}
	return r.putOntoBattlefieldUnder(p, ids, tapped)
}

func (r *resolution) PutOntoBattlefieldUnderOwners(ids ...ObjectID) []model.LeftZone {
	return r.putOntoBattlefieldUnderEach(ids, r.g.owner, false)
}

// PutOntoBattlefieldThatIs creates the effect in the batch of the permanents entering, once they have, before it closes: what triggers on their entering is looked for as it closes
// ([Game.closeBatch]), and sees them with it (611.3c), and the effect is stamped after them (613.7n).
// The replacement effects that modify how they enter are applied before the effect exists, where 614.12 has them see it ([Game.replacements] has the TODO):
// the engine reads a permanent as it would exist for its own replacement effects alone, which an effect of a type, Liliana, Death's Majesty's, neither adds nor removes.
func (r *resolution) PutOntoBattlefieldThatIs(mods []model.Mod, ids ...ObjectID) []model.LeftZone {
	r.g.beginSimultaneous()
	defer r.g.endSimultaneous()
	put := r.putOntoBattlefield(ids, false)
	r.g.create(r.source, r.you, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects(model.Became(put)), Mods: mods}) // 611.2e: those that went elsewhere aren't permanents, which create leaves out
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
// (614.1c, 122.6, 616.2), before the next controller makes any (101.4), where [Game.moveAll] would ask the counters' choices only once every move has been replaced.
func (r *resolution) putOntoBattlefieldUnderEach(ids []ObjectID, under func(ObjectID) PlayerID, tapped bool) []model.LeftZone {
	cannot := func(id ObjectID) bool {
		return !r.g.exists(id) || r.g.objects[id].zone == zoneBattlefield || !r.g.characteristics(id).types.IsPermanent()
	}
	if slices.ContainsFunc(ids, cannot) {
		ids = slices.DeleteFunc(slices.Clone(ids), cannot) // the caller's slice is left as it is
	}
	ordered := r.inPlayersOrder(ids, under, model.ActionOrderTimestamps)
	r.g.beginSimultaneous()
	defer r.g.endSimultaneous()
	moved := make([]model.LeftZone, len(ordered))
	for i, id := range ordered {
		moved[i] = r.g.move(zoneMove{id: id, enters: objectState{zone: zoneBattlefield, controller: under(id)}, tapped: tapped})
	}
	return moved
}

func (r *resolution) Search(p PlayerID, f ObjectFilter) (found ObjectID, ok bool) {
	p, ok = r.whoChooses(p)
	if !ok {
		return 0, false
	}
	found = r.g.search(p, f, r.object)
	return found, found != 0
}

func (r *resolution) Shuffle(players ...PlayerID) {
	r.each(players, r.g.shuffle)
}

func (r *resolution) RemoveUpTo(n int, id ObjectID) int {
	if r.g.permanent(id) == nil {
		return 0
	}
	c := Choice{Purpose: model.Purpose{Action: model.ActionRemoveCounters}, Most: max(n, 0)}
	c.Options = r.g.counterOptions(id)
	removed := r.choose(r.you, c)
	r.g.removeChosenCounters(removed)
	return len(removed)
}

func (r *resolution) ReturnToHand(ids ...ObjectID) []model.LeftZone {
	return r.move(ids, zoneHand, r.isNotAbility)
}

func (r *resolution) SacrificeChosen(n int, f ObjectFilter, players ...PlayerID) []model.LeftZone {
	return r.g.sacrificeEach(players, func(_ PlayerID, id ObjectID) bool { return r.matches(&f, id) }, max(n, 0), r.object)
}

func (r *resolution) Trigger(reflexive model.ReflexiveTriggering) {
	t, ok := reflexive.Triggering()
	if !ok {
		return
	}
	r.g.checkTriggering(r.source, t)
	r.g.triggerings++
	r.g.pending = append(r.g.pending, pendingTrigger{
		Source: r.source, Ability: noAbilityIndex, ID: r.g.triggerings, Condition: reflexive.String(), triggering: t,
		controller: r.you, ability: noAbility{},
	})
}

func (r *resolution) CreateDelayedTrigger(a model.TriggeredAbility) {
	r.g.createDelayed(r.source, r.you, a) // 603.7d-e
}

func (r *resolution) isNotAbility(id ObjectID) bool { return !r.g.isAbility(id) }

// move moves the objects that can be to the zone of their owners at once (608.2f), as one event ([Game.moveAll]), and returns what happened: where each really went,
// as a replacement may put it elsewhere (614.1a). An ability ceases to exist instead.
func (r *resolution) move(ids []ObjectID, to zone, can func(ObjectID) bool) []model.LeftZone {
	var moved []model.LeftZone
	var ms []zoneMove
	r.g.beginSimultaneous() // the abilities ceasing to exist and the moves are one event
	defer r.g.endSimultaneous()
	for _, id := range ids {
		if !r.g.exists(id) || !can(id) {
			continue // gone already, or not moved by this action
		}
		if r.g.isAbility(id) {
			moved = append(moved, model.LeftZone{Object: id, From: r.g.objects[id].zone})
			r.g.removeObject(id)
			continue
		}
		ms = append(ms, zoneMove{id: id, enters: objectState{zone: to}})
	}
	return append(moved, r.g.moveAll(ms)...)
}

// together does the action to all the objects at once (608.2f), as one event, leaving out those that don't exist anymore:
// as many times as it is given an object, which can be a target twice (115.3).
func (r *resolution) together(ids []ObjectID, act func(ObjectID)) {
	r.g.beginSimultaneous()
	for _, id := range ids {
		if r.g.exists(id) {
			act(id)
		}
	}
	r.g.endSimultaneous()
}

// inPlayersOrder returns the objects in the order the players make a choice they would make at the same time (101.4): grouped by the player playerOf gives for each,
// the players in APNAP order, and each player's objects in the order that player chooses for the action. It is the order of 401.4's "in any order" across libraries,
// and the order in which objects that receive a timestamp at the same time receive it (613.7m). It leaves out the objects of a player who has left the game.
func (r *resolution) inPlayersOrder(ids []ObjectID, playerOf func(ObjectID) PlayerID, action model.Action) []ObjectID {
	if len(ids) == 1 && r.g.inGame(playerOf(ids[0])) {
		return ids // nothing to order, as most instructions have: no allocation
	}
	players := make([]PlayerID, len(ids))
	for i, id := range ids {
		players[i] = playerOf(id)
	}
	ordered := make([]ObjectID, 0, len(ids))
	for _, p := range r.g.apnap(players) {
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
	r.g.beginSimultaneous()
	for _, p := range players {
		if r.g.inGame(p) {
			act(p)
		}
	}
	r.g.endSimultaneous()
}
