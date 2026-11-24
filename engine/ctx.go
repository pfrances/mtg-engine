package engine

import "mtg-engine/model"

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

func (r *resolution) Draw(p PlayerID, n int) {
	for range n {
		r.g.draw(p)
	}
}

func (r *resolution) Exile(id ObjectID)          { r.g.moveObject(id, zoneExile, r.g.owner(id)) }
func (r *resolution) GainLife(p PlayerID, n int) { r.g.gainLife(p, n) }

func (r *resolution) GetCounters(p PlayerID, kind CounterKind, n int) {
	r.g.addPlayerCounters(p, kind, n)
}

func (r *resolution) LoseLife(p PlayerID, n int) { r.g.loseLife(p, n) }
func (r *resolution) Proliferate()               { r.g.proliferate(r.you) }
func (r *resolution) ReturnToHand(id ObjectID)   { r.g.moveObject(id, zoneHand, r.g.owner(id)) }
