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

func (v *view) You() PlayerID                 { return v.you }
func (v *view) Source() ObjectID              { return v.source }
func (v *view) PoisonCounters(p PlayerID) int { return v.g.PoisonCounters(p) }

func (v *view) Object(id ObjectID) model.Object {
	if !v.g.known(id) {
		return model.Object{}
	}
	c := v.g.characteristics(id)
	o := &v.g.objects[id]
	return model.Object{
		Name: c.name, ManaCost: c.cost, Supertypes: c.supertypes, Types: c.types, Subtypes: model.ListOf(c.subtypes...),
		Keywords: c.keywords, Toxic: c.toxic, Restrictions: c.restrictions, Power: c.power, Toughness: c.toughness,
		ID: id, Kind: v.g.kind(id), Token: v.g.cards[o.card].token, Zone: o.zone,
		Owner: v.g.owner(id), Controller: v.g.controller(id), Counters: model.Counters(o.counters), X: o.x,
	}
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

func (r *resolution) X() int              { return r.ctx.x }
func (r *resolution) Target(i int) Target { return r.ctx.Target(i) }
func (r *resolution) Legal(i int) bool    { return r.ctx.Legal(i) }

func (r *resolution) Draw(n int, players ...PlayerID) {
	for _, p := range r.g.apnap(players) {
		for range n {
			r.g.draw(p)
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

func (r *resolution) ReturnToHand(ids ...ObjectID) {
	r.together(ids, func(id ObjectID) { r.g.moveObject(id, zoneHand, r.g.owner(id)) })
}

// together does the action to all the objects at once (608.2f), once each, as one event, leaving out those that don't exist anymore, and abilities.
func (r *resolution) together(ids []ObjectID, act func(ObjectID)) {
	r.g.beginSimultaneous()
	for i, id := range ids {
		if r.g.exists(id) && !r.g.isAbility(id) && !slices.Contains(ids[:i], id) {
			act(id)
		}
	}
	r.g.endSimultaneous()
}

// each does the action to all the players still in the game at once (608.2f), once each, as one event.
func (r *resolution) each(players []PlayerID, act func(PlayerID)) {
	r.g.beginSimultaneous()
	for i, p := range players {
		if r.g.isPlayer(p) && !r.g.players[p].lost && !slices.Contains(players[:i], p) {
			act(p)
		}
	}
	r.g.endSimultaneous()
}
