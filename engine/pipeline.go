package engine

// PROTOTYPE (explore/cast-pipeline): whether, how and for what a player can cast a card, as one pipeline (see model/castrules.go):
//
//  1. permissions ([Game.covers]): the permission the player casts it through allows it, from the zone it is in, for the cost they chose (601.3);
//  2. timing ([timing]): as a sorcery, or any time for an instant or a spell with flash, read off the spell (117.1a, 702.8a),
//     or as though it had flash, which a rule in force or the optional cost paid allows (601.3b-c);
//  3. prohibitions ([prohibited]): none applies (101.2, 601.3);
//  4. cost ([Game.totalCost]): 601.2f in its order, then what applies to the total cost;
//  5. payment ([payable]): what mana can pay it (609.4b).
//
// A [proposal] is the choices the player makes as they cast: the way, the permission, the optional costs, X. The engine chooses none of them.
// [Game.propose] checks the choices once made (601.2e). [Game.canBegin] lists, for [Game.Actions], what the player may begin to cast (601.3):
// every way, permission and optional cost there is, as there are few, with X left open.

import (
	"errors"
	"slices"

	"mtg-engine/model"
)

var (
	// ErrProhibited is returned when an effect prohibits the player from casting the spell (101.2, 601.3).
	ErrProhibited = errors.New("an effect prohibits casting this spell")
	// ErrWhichPermission is returned when a player doesn't say which permission they cast a card through, and several allow the way they cast it.
	ErrWhichPermission = errors.New("several permissions allow casting it that way: say which")
)

// origin is who holds a rule about casting.
type origin int

const (
	originRules  origin = iota + 1 // the rules of the game: the hand (601.3), warp (702.185b), the command zone (903.8)
	originOwn                      // the card itself (113.6e-f)
	originStatic                   // a static ability of a permanent on the battlefield (611.3)
	originEffect                   // a continuous effect a resolving spell or ability created (611.2)
)

// Permission names a permission to cast spells in force (601.3), the one a player casts a spell through: they choose it, as it has consequences
// (Kess exiles the spell, Lurrus is used up for the turn). The zero Permission is "the only one that allows it".
type Permission struct {
	origin origin
	source ObjectID // the card or the permanent it is on, or what created it; 0 for the rules
	effect int      // the id of the continuous effect it is in
	index  int
}

// Source returns the object the permission comes from: the card itself, a permanent, the spell or ability that created it; 0 for the rules of the game.
func (p Permission) Source() ObjectID { return p.source }

// rule is a rule in force, with the view its filter reads: from its source, for its controller.
type rule[T any] struct {
	ref  Permission
	view *view
	r    T
}

// inForce are the rules about casting a card that are in force, of each kind.
type inForce struct {
	perms   []rule[model.CastPermission]
	prohibs []rule[model.CastProhibition]
	flash   []rule[model.CastFilter] // "you may cast ... as though they had flash" (601.3b)
}

// rulesInForce returns the rules about casting the card that are in force: the rules of the game's, the card's own, those continuous effects hold,
// and the static abilities of permanents.
func (g *Game) rulesInForce(id ObjectID, p PlayerID) inForce {
	var in inForce
	add := func(ref Permission, v *view, rs model.CastRules) {
		for i, r := range rs.Permissions {
			ref.index = i
			in.perms = append(in.perms, rule[model.CastPermission]{ref, v, r})
		}
		for _, r := range rs.Prohibitions {
			in.prohibs = append(in.prohibs, rule[model.CastProhibition]{ref, v, r})
		}
		for _, r := range rs.AsThoughFlash {
			in.flash = append(in.flash, rule[model.CastFilter]{ref, v, r})
		}
	}
	add(Permission{origin: originRules}, g.view(0, p), g.gameRules())
	add(Permission{origin: originOwn, source: id}, g.view(id, p), g.cards[g.objects[id].card].def.Own) // its "you" is who would cast it (109.5)
	for _, e := range g.effects {
		if e.cast != nil {
			add(Permission{origin: originEffect, source: e.source, effect: e.id}, g.view(e.source, e.you), *e.cast)
		}
	}
	for _, perm := range g.battlefield {
		add(Permission{origin: originStatic, source: perm}, g.view(perm, g.controller(perm)), g.cards[g.objects[perm].card].def.Static)
	}
	return in
}

// gameRules are the permissions the rules of the game give: casting a card from one's hand (601.3), a warped card from exile on a later turn (702.185b),
// and one's commander from the command zone, with the commander tax (903.8).
func (g *Game) gameRules() model.CastRules {
	warped := func(_ model.View, c model.Casting) bool {
		o := &g.objects[c.Spell.ID]
		return o.warped && o.enteredTurn < g.turn
	}
	commander := func(_ model.View, c model.Casting) bool {
		return g.isCommander(c.Spell.ID) && c.Spell.Owner == c.Player
	}
	return model.CastRules{Permissions: []model.CastPermission{
		{From: zoneHand},
		{From: zoneExile, Spells: warped},
		{From: zoneCommand, Spells: commander, Tax: commanderTax},
	}}
}

// proposal is a spell a player proposes to cast, with the choices they make as they do (601.2a-b): the way, the permission, the optional costs paid
// (indices into the card's), and X.
type proposal struct {
	id       ObjectID
	way      CastWay
	perm     rule[model.CastPermission]
	optional []int
	x        int
}

// proposals returns the spells player p could propose by casting the card from the zone it is in with X = x, before any is checked:
// each way each permission that is theirs gives, with each set of the optional costs.
func (g *Game) proposals(p PlayerID, id ObjectID, x int) []proposal {
	o := &g.objects[id]
	var props []proposal
	for _, perm := range g.rulesInForce(id, p).perms {
		if perm.r.From != o.zone || perm.view.you != p {
			continue // "you may cast": a permission is for its "you", the would-be controller for the card's own (109.5)
		}
		if personal(o.zone) && g.owner(id) != p {
			continue // "your hand", "your graveyard", "your library": a card is in its owner's (400.3)
		}
		for _, way := range g.waysThrough(id, perm.r) {
			for _, opt := range subsets(len(g.cards[o.card].def.OptionalCosts)) {
				props = append(props, proposal{id: id, way: way, perm: perm, optional: opt, x: x})
			}
		}
	}
	return props
}

// personal reports whether each player has a zone of that kind of their own (400.1): a permission from one names its "you"'s.
func personal(z model.Zone) bool { return z == zoneHand || z == zoneLibrary || z == zoneGraveyard }

// subsets returns the sets of indices below n, the empty one first.
func subsets(n int) [][]int {
	sets := [][]int{nil}
	for i := range n {
		for _, s := range sets {
			sets = append(sets, append(slices.Clone(s), i))
		}
	}
	return sets
}

// waysThrough returns the ways the permission lets the card be cast: the cost it gives, if it gives one; otherwise the card's own costs, or the one it names.
func (g *Game) waysThrough(id ObjectID, perm model.CastPermission) []CastWay {
	if perm.Instead != nil {
		return []CastWay{{From: perm.From, Cost: perm.Instead.Name}}
	}
	if perm.Using != "" {
		return []CastWay{{From: perm.From, Cost: perm.Using}}
	}
	ways := []CastWay{{From: perm.From}}
	for _, alt := range g.cards[g.objects[id].card].def.AlternativeCosts {
		ways = append(ways, CastWay{From: perm.From, Cost: alt.Name})
	}
	return ways
}

// casting returns the proposal as the rules about casting see it: the card as it would be on the stack, with its X (601.3a-b).
// Its keywords are the card's where it is, as the layers make them: Teferi, Mage of Zhalfir's flash is the card's in the hand (613.1f, 702.8a).
func (g *Game) casting(p PlayerID, pr proposal) model.Casting {
	spell := g.view(pr.id, p).Object(pr.id)
	spell.Zone, spell.X, spell.Controller = zoneStack, pr.x, p
	return model.Casting{Player: p, Spell: spell, From: pr.way.From, Cost: pr.way.Cost, Active: g.active, Step: g.step, SorceryTiming: g.canActAtSorcerySpeed(p)}
}

// covers reports whether the permission allows the casting (stage 1): its filter, and how many spells were cast through it this turn.
func (g *Game) covers(perm rule[model.CastPermission], c model.Casting) bool {
	if perm.r.Spells != nil && !perm.r.Spells(perm.view, c) {
		return false
	}
	if perm.r.PerTurn == 0 {
		return true
	}
	used := 0
	for _, s := range g.castThisTurn {
		if s.via == perm.ref {
			used++
		}
	}
	return used < perm.r.PerTurn
}

// timing reports whether the player may cast the spell now (stage 2): at sorcery speed, or any time if it is an instant or has flash (117.1a, 702.8a),
// read off the spell as it would be on the stack, or if they may cast it as though it had flash (601.3b-c).
func timing(c model.Casting, asThoughFlash bool) bool {
	return c.SorceryTiming || c.Spell.Types.Has(CardTypeInstant) || c.Spell.Keywords.Has(model.KeywordFlash) || asThoughFlash
}

// asThoughFlash reports whether player p may cast the proposal as though it had flash: an optional cost they pay allows it (601.3c),
// or a rule in force whose "you" they are covers the casting (601.3b). The spell doesn't have flash for that.
func asThoughFlash(p PlayerID, pr proposal, def *CardDef, c model.Casting, flash []rule[model.CastFilter]) bool {
	for _, i := range pr.optional {
		if def.OptionalCosts[i].AsThoughFlash {
			return true
		}
	}
	return slices.ContainsFunc(flash, func(r rule[model.CastFilter]) bool { return r.view.you == p && (r.r == nil || r.r(r.view, c)) })
}

// prohibited reports whether a prohibition applies to the casting (stage 3).
func prohibited(c model.Casting, prohibs []rule[model.CastProhibition]) bool {
	return slices.ContainsFunc(prohibs, func(r rule[model.CastProhibition]) bool { return r.r.Spells(r.view, c) })
}

// checkProposal returns why player p can't cast the proposal, through stages 1 to 3, or nil, and the stage that failed.
// When beginning, X isn't chosen yet: it counts as 0, as it does off the stack (202.3e), and a prohibition doesn't stop a spell with X,
// as a value of X could get around it (601.3a).
// PROTOTYPE: a prohibition no value of X gets around, as Gaddock Teeg's "spells with {X} in their mana costs", lets it begin all the same:
// casting it then fails, which is the game going back to before it was proposed (601.2e, 734).
func (g *Game) checkProposal(p PlayerID, pr proposal, in inForce, beginning bool) (stage int, err error) {
	c := g.casting(p, pr)
	def := g.cards[g.objects[pr.id].card].def
	switch {
	case !g.covers(pr.perm, c):
		return 1, ErrNotInHand // no permission covers it: as good as not there
	case !timing(c, asThoughFlash(p, pr, def, c, in.flash)):
		return 2, ErrCantCastNow
	case prohibited(c, in.prohibs) && (!beginning || def.Cost.X == 0):
		return 3, ErrProhibited
	}
	return 0, nil
}

// canBegin returns what player p may begin to cast the card as (601.3): every proposal that passes stages 1 to 3, with X left open;
// err is why, from the stage furthest along, if none does.
func (g *Game) canBegin(p PlayerID, id ObjectID) (props []proposal, err error) {
	if g.characteristics(id).types.Has(CardTypeLand) {
		return nil, ErrCantCastLand
	}
	in := g.rulesInForce(id, p)
	err = ErrNotInHand
	furthest := 0
	for _, pr := range g.proposals(p, id, 0) {
		stage, e := g.checkProposal(p, pr, in, true)
		if e == nil {
			props = append(props, pr)
		} else if stage > furthest {
			furthest, err = stage, e
		}
	}
	if len(props) > 0 {
		err = nil
	}
	return props, err
}

// propose returns the spell player p proposes with the choices they made, once checked (601.2e), or why it can't be cast.
// Without a permission named, it is the only one that allows the way they cast it.
func (g *Game) propose(p PlayerID, id ObjectID, choices CastChoices) (proposal, error) {
	if choices.X < 0 {
		return proposal{}, ErrIllegalX
	}
	if g.characteristics(id).types.Has(CardTypeLand) {
		return proposal{}, ErrCantCastLand
	}
	way := CastWay{From: g.objects[id].zone, Cost: choices.Cost}
	in := g.rulesInForce(id, p)
	var legal []proposal
	err, furthest, matched := ErrNotInHand, 0, false
	props := g.proposals(p, id, choices.X)
	for _, pr := range props {
		if pr.way != way || !slices.Equal(pr.optional, choices.Optional) || (choices.Via != Permission{} && pr.perm.ref != choices.Via) {
			continue
		}
		matched = true
		stage, e := g.checkProposal(p, pr, in, false)
		if e == nil {
			legal = append(legal, pr)
		} else if stage > furthest {
			furthest, err = stage, e
		}
	}
	switch {
	case len(legal) == 1:
		return legal[0], nil
	case len(legal) > 1:
		return proposal{}, ErrWhichPermission
	case !matched && len(props) > 0:
		return proposal{}, ErrNoSuchWay // a permission allows the card from here, but not that way
	}
	return proposal{}, err
}

// totalCost returns the total cost of the proposal (stage 4, 601.2f), in this order: the mana cost, or the alternative cost (the one the permission gives,
// or the card's own), which the card's Cast changes (118.9d); plus the additional costs: the card's, the optional ones paid, the commander tax;
// plus and minus what the static abilities of permanents add and take (Thalia); floored at {0}; then what applies to the total cost (Trinisphere).
func (g *Game) totalCost(p PlayerID, pr proposal) Cost {
	id := pr.id
	c := g.characteristics(id)
	def := g.cards[g.objects[id].card].def
	v := g.view(id, p)
	base := model.Cost{Mana: c.cost}
	if pr.way.Cost != "" {
		base = g.namedCost(id, pr.way.Cost, g.casting(p, pr).Spell) // 118.9
	}
	if def.Cast != nil {
		base = def.Cast(v, base) // 118.9d
	}
	base.Mana = base.Mana.Plus(def.AdditionalCost.Mana)
	for _, i := range pr.optional {
		base.Mana = base.Mana.Plus(def.OptionalCosts[i].Extra)
	}
	if tax := pr.perm.r.Tax; tax > 0 {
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

// namedCost returns the alternative cost of that name the card may be cast for (118.9): one a permission in force gives, as the card's own warp does,
// or one of the card's alternative costs.
func (g *Game) namedCost(id ObjectID, name string, spell model.Object) model.Cost {
	for _, perm := range g.rulesInForce(id, spell.Controller).perms {
		if perm.r.Instead != nil && perm.r.Instead.Name == name {
			return perm.r.Instead.Of(spell)
		}
	}
	def := g.cards[g.objects[id].card].def
	i := slices.IndexFunc(def.AlternativeCosts, func(a model.AlternativeCost) bool { return a.Name == name })
	return def.AlternativeCosts[i].Cost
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
func payable(c Cost, pr proposal) Cost {
	if pr.perm.r.AnyMana {
		c.Mana = ManaCost{Generic: c.Mana.ManaValue(), X: c.Mana.X}
	}
	return c
}

// castRecord is a spell cast this turn (601.2i): who cast it, what it was as it became cast, and the permission it was cast through.
// The counts read it: Lurrus's once each turn, Rule of Law, and what Ethersworn Canonist or Muldrotha would ask.
type castRecord struct {
	player PlayerID
	spell  model.Object
	via    Permission
}

// spellsCast returns how many spells player p cast this turn.
func (g *Game) spellsCast(p PlayerID) int {
	n := 0
	for _, s := range g.castThisTurn {
		if s.player == p {
			n++
		}
	}
	return n
}

// Allow creates a continuous effect that holds the rules about casting, which lasts as long as until says (611.2a).
func (r *resolution) Allow(rules model.CastRules, until model.Until) {
	d := map[model.Until]duration{
		model.UntilEndOfTurn: durationEndOfTurn, model.UntilEndOfYourNextTurn: durationEndOfYourNextTurn, model.UntilObjectsChange: durationObjects,
	}[until]
	r.g.addEffect(continuousEffect{source: r.source, you: r.you, cast: &rules, duration: d})
}
