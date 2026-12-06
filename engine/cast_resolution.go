package engine

import (
	"cmp"
	"slices"

	"mtg-engine/model"
)

// A spell or ability may instruct a player to cast a card as it resolves (608.2g): cascade, discover, "cast it without paying its mana cost". The player casts it
// by the one sequence of 601.2 ([Game.castSpell]) in [castMode] duringResolution; what differs from casting with priority is only that they need none,
// that no timing restriction applies, and that none is passed after it. The choices the sequence needs aren't given beforehand, as the player's act gives them:
// the Chooser makes them, in the order 601.2 announces them (601.2b-c), before anything moves, so that a cast that can't be completed leaves the game as it was (601.2e, 734).
// Casting a copy of a card (707.12) goes through the same sequence in this mode: the copy is created in the zone the card is in ([Game.copyCard]) and cast from there, as the card would be.
// TODO(707.10c): "You may choose new targets" for a copy of a spell, which is the copy of a spell on the stack and not a card; the copy of a card has its targets chosen as it is cast (601.2c).
// TODO(707.12a): an effect that creates several copies and says "may cast" has the player choose for each one whether to cast it; the effects written so far make one.
// TODO(707.13, 707.14): the copy of a card defined by name, or as it last existed in a graveyard (Garth One-Eye, Magar of the Magic Strings).
// TODO(707.10): the copy of a card that another player owns is owned by that player here, and not by the player who casts it, as the copy of a spell is.

// MayCastWithoutPaying has the player you choose whether to cast the card without paying its mana cost, if they can begin to (601.3, 608.2d), then cast it (608.2g).
func (r *resolution) MayCastWithoutPaying(id ObjectID, values model.Numbers) bool {
	if !r.isInGame(r.you) || !r.g.exists(id) || r.g.isAbility(id) {
		return false
	}
	mode := castMode{duringResolution: true, granted: r.freeCast(id, values)}
	cc := newCastCtxIn(r.you, id, mode)
	begin, err := r.g.canBegin(cc)
	if err != nil || !r.May(r.you, model.Purpose{Action: model.ActionCast}) {
		return false
	}
	choices, ok := r.g.chooseCasting(cc, begin, r.object)
	return ok && r.g.castSpell(r.you, id, choices, mode) == nil
}

// freeCast returns the permission the instruction gives to cast the card from where it is without paying its mana cost, for the resulting spells whose mana value is among the values.
func (r *resolution) freeCast(id ObjectID, values model.Numbers) *rule[model.CastPermission] {
	return &rule[model.CastPermission]{
		ref:  Permission{origin: originInstruction, source: r.object},
		view: r.g.view(r.source, r.you),
		r: model.CastPermission{
			From: r.g.objects[id].zone, Spells: model.AnySpell, Instead: model.Alternative(model.WithoutPayingManaCost, model.Cost{}), ManaValue: model.Always(values),
		},
	}
}

// chooseCasting has the player choose, as the Chooser does for them, what 601.2b-c asks of them as they begin to cast the card, among what they may begin it as:
// the form, the optional costs paid, the modes and targets, and what they name for the additional cost. X is 0, as the cost has none to pay (107.3b).
// ok is false if some choice can't be made: no mode with a legal choice of targets, or nothing for an additional cost.
func (g *Game) chooseCasting(cc *castCtx, begin []candidate, resolving ObjectID) (choices CastChoices, ok bool) {
	p, id := cc.p, cc.id
	granted := cc.mode.granted.ref
	begin = slices.DeleteFunc(slices.Clone(begin), func(c candidate) bool { return c.perm.ref != granted })
	if len(begin) == 0 {
		return CastChoices{}, false
	}
	choices.Way = g.chooseForm(p, begin, resolving)
	begin = slices.DeleteFunc(begin, func(c candidate) bool { return c.Way != choices.Way })
	for i := range g.copiable(id, choices.Way.Form).OptionalCosts {
		with := append(slices.Clone(choices.Optional), i)
		if j := slices.IndexFunc(begin, func(c candidate) bool { return slices.Equal(c.Optional, with) }); j >= 0 && g.payableNow(cc, begin[j]) &&
			len(g.choose(Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: model.ActionCast}, Options: []Option{{Kind: OptionKindDo, Number: i}}, Most: 1})) > 0 {
			choices.Optional = with
		}
	}
	spell := g.castAs(cc, choices.Way)
	ability := targetingIn(spell)
	if ability == nil {
		ability = &Ability{}
	}
	announcement := ability.announcement(nil)
	modes, targets, ok := g.chooseAnnounced(id, g.options(announcement, g.view(id, p), 0), p)
	if !ok {
		return CastChoices{}, false
	}
	if announcement.Modal {
		choices.Modes = modes
	}
	choices.Targets = targets
	if candidates := g.paidCandidates(p, id, choices.Way.Form); len(candidates) > 0 {
		action := model.ActionSacrifice
		if g.copiable(id, choices.Way.Form).AdditionalCost.Sacrifice == nil {
			action = 0
		}
		for _, o := range g.choose(Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: action}, Options: objectOptions(candidates), Least: 1, Most: 1}) {
			choices.Paid = append(choices.Paid, o.Object)
		}
	}
	return choices, true
}

// payableNow reports whether the player can pay, with their mana abilities too (601.2g), the total cost of the candidate, before the modes and targets that may change it are chosen (601.2f):
// they can't choose to pay an optional cost they can't pay (608.2d).
func (g *Game) payableNow(cc *castCtx, cand candidate) bool {
	return g.couldPayWithManaAbilities(cc.p, payable(g.totalCost(cc, cand), cand), 0)
}

// chooseForm has the player choose the form the card is cast in among those it may be, 601.3e: itself, or a half or an Adventure.
func (g *Game) chooseForm(p PlayerID, begin []candidate, resolving ObjectID) CastWay {
	var ways []CastWay
	for _, c := range begin {
		if !slices.Contains(ways, c.Way) {
			ways = append(ways, c.Way)
		}
	}
	slices.SortStableFunc(ways, func(a, b CastWay) int { return cmp.Compare(a.Form, b.Form) })
	if len(ways) == 1 {
		return ways[0]
	}
	options := make([]Option, len(ways))
	for i, w := range ways {
		options[i] = Option{Kind: OptionKindText, Number: i, Text: string(w.Form)}
	}
	chosen := g.choose(Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: model.ActionCast}, Options: options, Least: 1, Most: 1})
	return ways[chosen[0].Number]
}

// PutOnBottom puts the cards on the bottom of their owners' libraries at once, in a random order (401.4), one owner's cards after another's.
func (r *resolution) PutOnBottom(ids ...ObjectID) []model.LeftZone {
	ids = slices.DeleteFunc(slices.Clone(ids), func(id ObjectID) bool { return !r.g.exists(id) || r.g.isAbility(id) })
	r.g.rng.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
	var moved []model.LeftZone
	r.g.beginSimultaneous()
	for _, id := range ids {
		moved = append(moved, r.g.move(zoneMove{id: id, enters: objectState{zone: zoneLibrary}, bottom: true}))
	}
	r.g.endSimultaneous()
	return moved
}

// activateManaAbilities has player p, as the Chooser does for them, activate mana abilities (601.2g) of permanents they control while the mana in their pool doesn't pay the cost,
// each only if the mana it adds brings them closer to paying it, and returns what undoes it: a cast that turns out illegal returns the game to the moment before it was proposed
// (601.2e, 734), so the permanents tapped are untapped and the pool is as it was. Mana abilities don't use the stack (605.3b), and no player receives priority.
// A permanent that deals damage as it taps can't have that undone: the player is only offered what is certain, so none is activated for a cast that may fail.
func (g *Game) activateManaAbilities(p PlayerID, spell ObjectID, cost Cost, x int) (undo func()) {
	pool := g.players[p].pool
	var tapped []ObjectID
	undo = func() {
		for _, id := range tapped {
			g.setTapped(id, false)
		}
		g.players[p].pool = pool
	}
	for want := cost.Mana.WithX(x); !g.players[p].pool.CanPay(want); {
		c := Choice{Player: p, Object: spell, Purpose: model.Purpose{Action: model.ActionActivateMana}, Options: g.helpfulMana(p, want, g.players[p].pool, tapped), Most: 1}
		chosen := g.choose(c)
		if len(chosen) == 0 {
			return undo
		}
		o := chosen[0]
		g.setTapped(o.Object, true)
		tapped = append(tapped, o.Object)
		mana, _ := g.manaAdded(p, g.characteristics(o.Object).abilities[o.Number].Mana, ManaChoice{Ability: o.Number, Color: o.Color})
		g.players[p].pool.Add(mana)
	}
	return undo
}

// autoActivated reports whether the ability is a mana ability the game activates for the player to pay a cost: one that deals no damage, which can't be undone (see [Game.activateManaAbilities]).
func autoActivated(a Ability) bool { return a.Mana.Exists() && a.Mana.Damage == 0 }

// helpfulMana returns the mana abilities player p could activate, of the permanents they control that aren't tapped, aren't in skip and can be tapped,
// whose mana brings the pool closer to paying the cost.
func (g *Game) helpfulMana(p PlayerID, cost ManaCost, pool Mana, skip []ObjectID) []Option {
	var options []Option
	for _, id := range g.permanentsControlledBy(p) {
		if g.objects[id].tapped || g.isSummoningSick(id) || slices.Contains(skip, id) {
			continue
		}
		for i, a := range g.characteristics(id).abilities {
			for color := Color(0); color <= ColorColorless && autoActivated(a); color++ {
				mana, err := g.manaAdded(p, a.Mana, ManaChoice{Ability: i, Color: color})
				if err != nil || shortfall(cost, pool) <= shortfall(cost, withMana(pool, mana)) {
					continue
				}
				options = append(options, Option{Kind: OptionKindObject, Object: id, Number: i, Color: color})
				if a.Mana.Kind == model.ManaAbilityKindFixed {
					break // it makes no choice of color
				}
			}
		}
	}
	return options
}

// couldPayWithManaAbilities reports whether player p could pay the cost with the mana in their pool and the mana abilities they could activate, which nothing activates.
func (g *Game) couldPayWithManaAbilities(p PlayerID, cost Cost, x int) bool {
	want, pool := cost.Mana.WithX(x), g.players[p].pool
	if life := cost.life(x); life > g.players[p].life {
		return false
	}
	var used []ObjectID
	for !pool.CanPay(want) {
		options := g.helpfulMana(p, want, pool, used)
		if len(options) == 0 {
			return false
		}
		o := options[0]
		mana, _ := g.manaAdded(p, g.characteristics(o.Object).abilities[o.Number].Mana, ManaChoice{Ability: o.Number, Color: o.Color})
		pool.Add(mana)
		used = append(used, o.Object)
	}
	return true
}

// withMana returns the pool with the mana added.
func withMana(pool Mana, mana Mana) Mana {
	pool.Add(mana)
	return pool
}

// shortfall returns how much mana the pool lacks to pay the cost: colored symbols it holds none of, and generic mana beyond what is left.
func shortfall(cost ManaCost, pool Mana) int {
	missing, left := 0, 0
	for color, n := range cost.Symbols {
		missing += max(n-pool[color], 0)
		left += max(pool[color]-n, 0)
	}
	return missing + max(cost.Generic-left, 0)
}

// CopyCard creates a copy of the card in the zone it is in (707.12), and returns it for the effect to cast (608.2g).
func (r *resolution) CopyCard(id ObjectID) ObjectID {
	if !r.g.exists(id) || r.g.isAbility(id) {
		return 0
	}
	return r.g.copyCard(id)
}
