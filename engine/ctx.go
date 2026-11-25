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
}

var _ model.View = (*view)(nil)

func (g *Game) view(source ObjectID, you PlayerID) *view {
	return &view{g: g, source: source, you: you}
}

func (v *view) You() PlayerID                 { return v.you }
func (v *view) Source() ObjectID              { return v.source }
func (v *view) Life(p PlayerID) int           { return v.g.Life(p) }
func (v *view) PoisonCounters(p PlayerID) int { return v.g.PoisonCounters(p) }

func (v *view) Permanents(f ObjectFilter) []ObjectID { return v.matching(v.g.battlefield, &f) }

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

func (v *view) AttackingCreatures() []model.AttackingCreature {
	var attacking []model.AttackingCreature
	for _, a := range v.g.combat.attacks {
		creature := model.AttackingCreature{Creature: a.Attacker}
		if !v.g.players[a.Defender].lost {
			creature.Attacked = model.RecipientPlayer(a.Defender)
		}
		attacking = append(attacking, creature)
	}
	return attacking
}

func (v *view) Object(id ObjectID) model.Object {
	if !v.g.known(id) {
		return model.Object{}
	}
	c := v.g.characteristics(id)
	return v.g.object(id, &c)
}

func (v *view) CopiableValues(id ObjectID) model.CopiableValues {
	if !v.g.known(id) || v.g.isAbility(id) {
		return model.CopiableValues{}
	}
	return v.g.copiableValues(id)
}

// object returns the object, of the characteristics, as the model has it: while the layers apply, what is read of it is noted.
func (g *Game) object(id ObjectID, c *characteristics) model.Object {
	o := &g.objects[id]
	var read *model.LayerSet
	if g.layering != nil {
		read = &g.layeringRead
	}
	return model.Object{
		ID: id, Kind: g.kind(id), Token: g.cards[o.card].token, Zone: o.zone,
		Owner: g.owner(id), Counters: model.Counters(o.counters), X: o.x,
	}.As(c.Characteristics, g.controller(id), read)
}

func (v *view) Opponents() []PlayerID {
	var opponents []PlayerID
	for p := range v.g.playerCount() {
		if p != v.you && !v.g.players[p].lost {
			opponents = append(opponents, p)
		}
	}
	return opponents
}

// resolution is a spell or ability of a card of a [Catalog] resolving: every action goes through the engine's own path for it.
type resolution struct {
	view

	ctx *ResolveCtx
}

var _ model.Ctx = (*resolution)(nil)

// end ends the resolution: a card that kept it acts on nothing and sees nothing from then on, a game without players or objects.
func (r *resolution) end() {
	r.g = &Game{cards: []card{{def: &CardDef{}}}, objects: make([]object, 1), chooser: DefaultChooser{}}
}

func (r *resolution) X() int              { return r.ctx.x }
func (r *resolution) Target(i int) Target { return r.ctx.Target(i) }
func (r *resolution) Legal(i int) bool    { return r.ctx.Legal(i) }

func (r *resolution) Choose(p PlayerID, among []ObjectID) (chosen ObjectID, ok bool) {
	return r.choose(p, among, false)
}

func (r *resolution) MayChoose(p PlayerID, among []ObjectID) (chosen ObjectID, ok bool) {
	return r.choose(p, among, true)
}

// choose returns the object [Chooser.Choose] returns for the player, if it is one of those to choose among; or else none if they may choose none, or the first one.
func (r *resolution) choose(p PlayerID, among []ObjectID, mayChooseNone bool) (chosen ObjectID, ok bool) {
	p, ok = r.whoChooses(p)
	if len(among) == 0 || !ok {
		return 0, false
	}
	chosen = r.g.chooser.Choose(r.g, p, r.ctx.object, slices.Clone(among), mayChooseNone)
	switch {
	case slices.Contains(among, chosen):
		return chosen, true
	case mayChooseNone:
		return 0, false
	default:
		return among[0], true
	}
}

// whoChooses returns the player who makes a choice required of the player: for one who has left the game, the next opponent of the controller in turn order,
// or else the controller (800.4g); ok is false if there is none.
// TODO: let the controller choose which player does.
func (r *resolution) whoChooses(p PlayerID) (chooser PlayerID, ok bool) {
	switch {
	case !r.g.isPlayer(p):
		return 0, false
	case !r.g.players[p].lost:
		return p, true
	}
	for range r.g.players {
		p = r.g.nextInGame(p)
		if p != r.you {
			return p, true
		}
	}
	return r.you, !r.g.players[r.you].lost
}

func (r *resolution) Affect(d model.Duration, ids []ObjectID, changes ...model.Change) {
	r.g.affect(&r.view, d, ids, changes)
}

func (r *resolution) Restrict(d model.Duration, f ObjectFilter, restrictions ...model.Restriction) {
	r.g.restrict(&r.view, d, f, restrictions)
}

func (r *resolution) CreateTokens(n int, v model.CopiableValues) {
	if model.Permanent(v).Check() != nil {
		return
	}
	def := definition(v)
	r.g.beginSimultaneous()
	for range n {
		c := r.g.newCard(def, r.you, false) // 111.2
		r.g.cards[c].token, r.g.hasTokens = true, true
		r.g.changed()
		id := r.g.putCard(c, zoneBattlefield, r.you)
		r.g.record(model.EnteredZone{Object: id, To: zoneBattlefield})
	}
	r.g.endSimultaneous()
}

func (r *resolution) Draw(n int, players ...PlayerID) {
	for _, p := range r.g.apnap(players) {
		for _, q := range players {
			if q != p {
				continue
			}
			for range n {
				r.g.draw(p)
			}
		}
	}
}

func (r *resolution) Exile(ids ...ObjectID) {
	r.together(ids, func(id ObjectID) { r.g.moveObject(id, zoneExile, r.g.owner(id)) })
}

func (r *resolution) GainLife(n int, players ...PlayerID) {
	r.each(players, func(p PlayerID) { r.g.gainLife(p, max(n, 0)) })
}

func (r *resolution) GetCounters(kind CounterKind, n int, players ...PlayerID) {
	if !isCounterKind(kind) {
		return
	}
	r.each(players, func(p PlayerID) { r.g.addPlayerCounters(p, kind, max(n, 0)) })
}

func (r *resolution) LoseLife(n int, players ...PlayerID) {
	r.each(players, func(p PlayerID) { r.g.loseLife(p, max(n, 0)) })
}

func (r *resolution) Proliferate() { r.g.proliferate(r.you) }

func (r *resolution) PutCounters(kind CounterKind, n int, ids ...ObjectID) {
	if !isCounterKind(kind) {
		return
	}
	r.together(ids, func(id ObjectID) {
		if r.g.permanent(id) != nil {
			r.g.addCounters(id, kind, max(n, 0))
		}
	})
}

func (r *resolution) PutOntoBattlefield(ids ...ObjectID) {
	r.together(ids, func(id ObjectID) {
		if r.g.permanent(id) == nil && r.g.characteristics(id).Types.IsPermanent() {
			r.g.putOntoBattlefield(id, r.you, false)
		}
	})
}

func (r *resolution) ReturnToHand(ids ...ObjectID) {
	r.together(ids, func(id ObjectID) { r.g.moveObject(id, zoneHand, r.g.owner(id)) })
}

func (r *resolution) SacrificeChosen(n int, f ObjectFilter, players ...PlayerID) {
	r.g.sacrificeEach(players, func(_ PlayerID, id ObjectID) bool { return r.matches(&f, id) }, max(n, 0))
}

// together does the action to all the objects at once (608.2f), as one event, leaving out those that don't exist anymore, and abilities:
// as many times as it is given an object, which can be a target twice (115.3).
func (r *resolution) together(ids []ObjectID, act func(ObjectID)) {
	r.g.beginSimultaneous()
	for _, id := range ids {
		if r.g.exists(id) && !r.g.isAbility(id) {
			act(id)
		}
	}
	r.g.endSimultaneous()
}

// each does the action to all the players still in the game at once (608.2f), as one event, as many times as it is given a player.
func (r *resolution) each(players []PlayerID, act func(PlayerID)) {
	r.g.beginSimultaneous()
	for _, p := range players {
		if r.g.isPlayer(p) && !r.g.players[p].lost {
			act(p)
		}
	}
	r.g.endSimultaneous()
}
