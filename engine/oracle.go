package engine

import (
	"cmp"
	"slices"

	"mtg-engine/model"
)

// definitions returns the engine's definitions of the cards, by name.
func definitions(cards []*model.OracleCard) map[string]*CardDef {
	defs := make(map[string]*CardDef, len(cards))
	for _, c := range cards {
		def := definition(c.Front())
		defs[def.Name] = def
	}
	return defs
}

// definition returns the engine's definition of what the copiable values describe.
// It lasts until the engine reads the copiable values themselves, once none of its cards is left in its own catalog.
func definition(v *model.CopiableValues) *CardDef {
	def := &CardDef{
		Name: v.Name, Cost: v.ManaCost, Supertypes: v.Supertypes, Types: v.Types, Subtypes: slices.Collect(v.Subtypes.All()),
		Keywords: v.Keywords, Toxic: v.Toxic, Restrictions: v.Restrictions, Power: v.Power, Toughness: v.Toughness,
	}
	usual := model.NewZoneSet(zoneBattlefield) // 113.6
	if !v.Types.IsPermanent() {
		usual = model.NewZoneSet(zoneStack)
	}
	for _, a := range v.Triggered {
		def.Abilities = append(def.Abilities, Ability{Targets: a.Targets(), triggered: a, zones: cmp.Or(a.Zones(), usual)})
	}
	if s, ok := v.Spell(); ok {
		def.Abilities = append(def.Abilities, Ability{Targets: s.Targets(), resolver: s})
	}
	return def
}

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
	c := v.g.characteristics(id)
	return model.Object{
		Name: c.name, ManaCost: c.cost, Supertypes: c.supertypes, Types: c.types, Subtypes: model.ListOf(c.subtypes...),
		Keywords: c.keywords, Toxic: c.toxic, Restrictions: c.restrictions, Power: c.power, Toughness: c.toughness,
		ID: id, Controller: v.g.controller(id),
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

// resolution is a spell or ability of a card of the [Config] resolving: every action goes through the engine's own path for it.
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
