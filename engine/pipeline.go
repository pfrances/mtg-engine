package engine

// PROTOTYPE (explore/cast-pipeline): whether, how and for what a player can cast a card, as one pipeline (see model/castrules.go):
//
//  1. permissions ([Game.castCandidates], [Game.covers]): the ways the card may be cast, each through a permission (601.3);
//  2. timing ([Game.timing]): as a sorcery, or as though it had flash, maybe for more (117.1a, 601.3b-c);
//  3. prohibitions ([Game.prohibited]): none applies, with every value of X considered (101.2, 601.3a);
//  4. cost ([Game.totalCost]): 601.2f in its order, then what applies to the total cost;
//  5. payment ([payable]): what mana can pay it (609.4b).
//
// Stages 1 to 3 run for each value of X the player could announce, so that "castable if X is odd" comes out as the set of values for which it is.

import (
	"errors"
	"slices"

	"mtg-engine/model"
)

// ErrProhibited is returned when an effect prohibits the player from casting the spell (101.2, 601.3).
var ErrProhibited = errors.New("an effect prohibits casting this spell")

// maxX is the greatest value of X the pipeline considers when it lists what can be cast. A prototype's bound: the real one is what the player can pay.
const maxX = 9

// origin is who holds a rule about casting.
type origin int

const (
	originRules  origin = iota + 1 // the rules of the game: the hand (601.3), 117.1a, warp (702.185b), the command zone (903.8)
	originOwn                      // the card itself (113.6e-f)
	originStatic                   // a static ability of a permanent on the battlefield (611.3)
	originHeld                     // an effect created by a resolving spell or ability, for a while (611.2a)
)

// heldRules are rules about casting a resolving spell or ability created ([model.Ctx.Allow]), with whose they are and how long they last.
type heldRules struct {
	id     int // unique in the game, so that a permission of it can be counted
	source ObjectID
	you    PlayerID
	rules  model.CastRules
	until  model.Until
	turn   int // the turn it was created
}

// permissionRef names a permission in force, so that the spells cast through it this turn can be counted (PerTurn).
type permissionRef struct {
	origin origin
	source ObjectID // the card or the permanent it is on, or what created it; 0 for the rules
	held   int      // the id of the heldRules it is in
	index  int
}

// rule is a rule in force, with the view its filter reads: from its source, for its controller.
type rule[T any] struct {
	ref  permissionRef
	view *view
	r    T
}

// rulesInForce returns the rules about casting the card that are in force, besides the rules of the game: the card's own, the static abilities of permanents,
// and those resolving spells and abilities created.
func (g *Game) rulesInForce(id ObjectID, p PlayerID) (perms []rule[model.CastPermission], prohibs []rule[model.CastProhibition]) {
	add := func(ref permissionRef, v *view, rs model.CastRules) {
		for i, r := range rs.Permissions {
			ref.index = i
			perms = append(perms, rule[model.CastPermission]{ref, v, r})
		}
		for _, r := range rs.Prohibitions {
			prohibs = append(prohibs, rule[model.CastProhibition]{ref, v, r})
		}
	}
	own := g.cards[g.objects[id].card].def.Own
	add(permissionRef{origin: originOwn, source: id}, g.view(id, p), own) // its "you" is who casts it
	for _, h := range g.heldRules {
		add(permissionRef{origin: originHeld, source: h.source, held: h.id}, g.view(h.source, h.you), h.rules)
	}
	for _, perm := range g.battlefield {
		add(permissionRef{origin: originStatic, source: perm}, g.view(perm, g.controller(perm)), g.cards[g.objects[perm].card].def.Static)
	}
	return perms, prohibs
}

// candidate is a way a permission lets the card be cast, before its filter is checked against the spell (stage 1).
type candidate struct {
	way  CastWay
	perm rule[model.CastPermission]
}

// castCandidates returns the ways player p may cast the card from the zone it is in, each through a permission that allows it: the rules' first, then the card's,
// then effects', then permanents', and those with a limit after those without, so that Lurrus isn't used up for a way another permission allows.
// A way several permissions allow is listed once for each: their filters decide, in stage 1, which of them applies.
func (g *Game) castCandidates(p PlayerID, id ObjectID) []candidate {
	o := &g.objects[id]
	perms, _ := g.rulesInForce(id, p)
	perms = append(g.rulePermissions(p), perms...)
	slices.SortStableFunc(perms, func(a, b rule[model.CastPermission]) int { return min(a.r.PerTurn, 1) - min(b.r.PerTurn, 1) })
	var cands []candidate
	for _, perm := range perms {
		if perm.r.From != o.zone || perm.view.you != p {
			continue // "you may cast": a permission is for its controller
		}
		if perm.ref.origin == originOwn && g.owner(id) != p {
			continue // "You may cast this card from your graveyard": its owner's
		}
		for _, way := range g.waysThrough(id, perm.r) {
			cands = append(cands, candidate{way, perm})
		}
	}
	return cands
}

// rulePermissions are the permissions the rules of the game give: casting a card from one's hand (601.3), a warped card from exile on a later turn (702.185b),
// and one's commander from the command zone, with the commander tax (903.8).
func (g *Game) rulePermissions(p PlayerID) []rule[model.CastPermission] {
	v := g.view(0, p)
	ref := permissionRef{origin: originRules}
	warped := func(_ model.View, c model.Casting) bool {
		o := &g.objects[c.Spell.ID]
		return o.warped && o.enteredTurn < g.turn
	}
	commander := func(_ model.View, c model.Casting) bool {
		return g.isCommander(c.Spell.ID) && c.Spell.Owner == c.Player
	}
	return []rule[model.CastPermission]{
		{ref, v, model.CastPermission{From: zoneHand}},
		{ref, v, model.CastPermission{From: zoneExile, Spells: warped}},
		{ref, v, model.CastPermission{From: zoneCommand, Spells: commander, Tax: commanderTax}},
	}
}

// waysThrough returns the ways the permission lets the card be cast: the cost it gives, and, unless that one is required, the card's own costs,
// or the one it names. An alternative cost the card may be cast for from the hand only, as warp is, is one only from the hand, or if the permission names it.
func (g *Game) waysThrough(id ObjectID, perm model.CastPermission) []CastWay {
	var ways []CastWay
	if perm.Instead != nil {
		ways = append(ways, CastWay{From: perm.From, Cost: perm.Instead.Name})
		if perm.Required {
			return ways
		}
	}
	def := g.cards[g.objects[id].card].def
	if perm.Using == "" {
		ways = append(ways, CastWay{From: perm.From})
	}
	for _, alt := range def.AlternativeCosts {
		named := perm.Using == alt.Name
		if named || (perm.Using == "" && (!alt.FromHand || perm.From == zoneHand)) {
			ways = append(ways, CastWay{From: perm.From, Cost: alt.Name})
		}
	}
	return ways
}

// casting returns the spell player p proposes to cast, as the rules about casting see it: the card as it would be on the stack, with X = x
// and the optional cost paid, if one is (601.3a-c).
// PROTOTYPE: the static abilities of permanents that give keywords apply here only, to the spell proposed; the engine would apply them in layer 6 (613.1f).
func (g *Game) casting(p PlayerID, id ObjectID, way CastWay, x int, paid *model.OptionalCost) model.Casting {
	spell := g.view(id, p).Object(id)
	spell.Zone, spell.X, spell.Controller = zoneStack, x, p
	if paid != nil {
		spell.Keywords |= paid.Keywords
	}
	for _, perm := range g.battlefield {
		v := g.view(perm, g.controller(perm))
		for _, gr := range g.cards[g.objects[perm].card].def.Grants {
			if gr.Objects(v, spell) {
				spell.Keywords |= gr.Keywords
			}
		}
	}
	return model.Casting{Player: p, Spell: spell, From: way.From, Cost: way.Cost, Active: g.active, Step: g.step, SorceryTiming: g.canActAtSorcerySpeed(p)}
}

// covers reports whether the permission allows the casting (stage 1): its filter, and how many spells it let be cast this turn.
func (g *Game) covers(cand candidate, c model.Casting) bool {
	perm := cand.perm
	if perm.r.Spells != nil && !perm.r.Spells(perm.view, c) {
		return false
	}
	used := 0
	for _, ref := range g.castThrough {
		if ref == perm.ref {
			used++
		}
	}
	return perm.r.PerTurn == 0 || used < perm.r.PerTurn
}

// timing reports whether the player may cast the spell now (stage 2): at sorcery speed, or any time if it is an instant or has flash (117.1a, 702.8a),
// read off the spell as it would be on the stack, with the keywords the optional costs chosen and the static abilities of permanents give it.
func timing(c model.Casting) bool {
	return c.SorceryTiming || c.Spell.Types.Has(CardTypeInstant) || c.Spell.Keywords.Has(model.KeywordFlash)
}

// prohibited reports whether a prohibition applies to the casting (stage 3).
func prohibited(c model.Casting, prohibs []rule[model.CastProhibition]) bool {
	return slices.ContainsFunc(prohibs, func(r rule[model.CastProhibition]) bool { return r.r.Spells(r.view, c) })
}

// castOption is a way the card can be cast now, found by stages 1 to 4.
type castOption struct {
	way   CastWay
	perm  rule[model.CastPermission]
	extra ManaCost // the optional cost paid, if one must be for it to be cast now: Rout's {2} for flash (601.3c)
	xs    []int    // the values of X for which it can be cast; only 0 for a spell without X
	cost  Cost
}

// castOptions returns the ways player p can cast the card now, through stages 1 to 4. A stage that fails for every value of X leaves the way out;
// err is why, from the stage furthest along, if no way is left.
func (g *Game) castOptions(p PlayerID, id ObjectID) (opts []castOption, err error) {
	c := g.characteristics(id)
	if c.types.Has(CardTypeLand) {
		return nil, ErrCantCastLand
	}
	xs := []int{0}
	if g.cards[g.objects[id].card].def.Cost.X > 0 {
		xs = make([]int, maxX+1)
		for i := range xs {
			xs[i] = i
		}
	}
	_, prohibs := g.rulesInForce(id, p)
	paid := []*model.OptionalCost{nil} // paying none first, then each
	for i := range g.cards[g.objects[id].card].def.OptionalCosts {
		paid = append(paid, &g.cards[g.objects[id].card].def.OptionalCosts[i])
	}
	err = ErrNotInHand
	stage := 0
	fail := func(s int, e error) {
		if s > stage {
			stage, err = s, e
		}
	}
	for _, cand := range g.castCandidates(p, id) {
		if slices.ContainsFunc(opts, func(o castOption) bool { return o.way == cand.way }) {
			continue // a way another permission already allows
		}
		opt := castOption{way: cand.way, perm: cand.perm}
		for _, x := range xs {
			for _, pay := range paid {
				cast := g.casting(p, id, cand.way, x, pay)
				if !g.covers(cand, cast) {
					fail(1, ErrNotInHand) // no permission covers it: as good as not there
					continue
				}
				if !timing(cast) {
					fail(2, ErrCantCastNow)
					continue
				}
				if prohibited(cast, prohibs) {
					fail(3, ErrProhibited)
					continue
				}
				if len(opt.xs) == 0 && pay != nil {
					opt.extra = pay.Extra
				}
				opt.xs = append(opt.xs, x)
				break
			}
		}
		if len(opt.xs) > 0 {
			opt.cost = g.totalCost(p, id, opt)
			opts = append(opts, opt)
		}
	}
	if len(opts) > 0 {
		err = nil
	}
	return opts, err
}

// castOption returns the way the player casts the card in, with X = x, or why they can't.
func (g *Game) castOption(p PlayerID, id ObjectID, way CastWay, x int) (castOption, error) {
	opts, err := g.castOptions(p, id)
	if err != nil {
		return castOption{}, err
	}
	i := slices.IndexFunc(opts, func(o castOption) bool { return o.way == way })
	if i < 0 {
		return castOption{}, ErrNoSuchWay
	}
	if g.cards[g.objects[id].card].def.Cost.X > 0 && !slices.Contains(opts[i].xs, x) {
		if x < 0 {
			return castOption{}, ErrIllegalX
		}
		if x > maxX {
			return opts[i], nil // beyond what the prototype looks at, it trusts the rest
		}
		return castOption{}, ErrProhibited
	}
	return opts[i], nil
}

// totalCost returns the total cost of the spell cast in that way (stage 4, 601.2f), in this order: the mana cost, or the alternative cost (the card's own, or the one
// the permission gives), which the card's Cast changes (118.9d); plus the additional costs: the card's, the optional one paid, the commander tax;
// plus and minus what the static abilities of permanents add and take (Thalia); floored at {0}; then what applies to the total cost (Trinisphere).
func (g *Game) totalCost(p PlayerID, id ObjectID, opt castOption) Cost {
	c := g.characteristics(id)
	def := g.cards[g.objects[id].card].def
	v := g.view(id, p)
	base := model.Cost{Mana: c.cost}
	switch perm := opt.perm.r; {
	case perm.Instead != nil && opt.way.Cost == perm.Instead.Name:
		base = perm.Instead.Of(g.casting(p, id, opt.way, 0, nil).Spell) // 118.9
	case opt.way.Cost != "":
		i := slices.IndexFunc(def.AlternativeCosts, func(a model.AlternativeCost) bool { return a.Name == opt.way.Cost })
		base = def.AlternativeCosts[i].Cost // 118.9
	}
	if def.Cast != nil {
		base = def.Cast(v, base) // 118.9d
	}
	base.Mana = base.Mana.Plus(def.AdditionalCost.Mana).Plus(opt.extra)
	if tax := opt.perm.r.Tax; tax > 0 {
		base.Mana.Generic += tax * g.cards[g.objects[id].card].commandZoneCasts // 903.8
	}
	base = g.costEffects(v, base)
	base = base.Total() // 601.2f: never below {0}
	base = g.totalCostEffects(v, base)
	total := def.AdditionalCost // with its X life, if it has one, which the cost's life adds to
	total.Mana = base.Mana
	if base.Life > 0 {
		total.Life = Fixed(total.Life.n + base.Life)
	}
	return total
}

// totalCostEffects applies to the total cost what applies to it once it is determined (601.2f): Trinisphere raises it to a mana value of three with generic mana.
func (g *Game) totalCostEffects(v *view, c model.Cost) model.Cost {
	spell := v.Object(v.source)
	for _, id := range g.battlefield {
		for _, e := range g.cards[g.objects[id].card].def.TotalCosts {
			if e.Spells(g.view(id, g.controller(id)), spell) {
				c.Mana.Generic += max(e.Minimum-c.Mana.ManaValue(), 0)
			}
		}
	}
	return c
}

// payable returns the cost as the player's mana pays it (stage 5): if mana of any type can be spent to cast the spell, every symbol is paid as generic mana is,
// though the cost doesn't change (609.4b).
func payable(c Cost, opt castOption) Cost {
	if opt.perm.r.AnyMana {
		c.Mana = ManaCost{Generic: c.Mana.ManaValue(), X: c.Mana.X}
	}
	return c
}

// endCastRules ends the rules about casting that last until the end of this turn, as the cleanup step begins (514.2),
// and those that last until the end of their controller's next turn, at the end of that one.
func (g *Game) endCastRules() {
	g.heldRules = slices.DeleteFunc(g.heldRules, func(h heldRules) bool {
		switch h.until {
		case model.UntilEndOfTurn:
			return true
		case model.UntilEndOfYourNextTurn:
			return g.active == h.you && g.turn > h.turn
		case model.UntilObjectsChange:
		}
		return false
	})
}

// Allow creates the rules about casting, which last as long as until says (611.2a).
func (r *resolution) Allow(rules model.CastRules, until model.Until) {
	g := r.g
	g.heldRulesMade++
	g.heldRules = append(g.heldRules, heldRules{id: g.heldRulesMade, source: r.source, you: r.you, rules: rules, until: until, turn: g.turn})
}
