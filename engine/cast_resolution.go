package engine

import (
	"cmp"
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

// A spell or ability may instruct a player to cast a card as it resolves (608.2g): cascade, discover, "cast it without paying its mana cost". The player casts it
// by the one sequence of 601.2 ([Game.castSpell]) in [castMode] duringResolution; what differs from casting with priority is only that they need none,
// that no timing restriction applies, and that none is passed after it. The choices the sequence needs aren't given beforehand, as the player's act gives them:
// the Chooser makes them, in the order 601.2 announces them (601.2b-c), before anything moves, so that a cast that can't be completed leaves the game as it was (601.2e, 734).
// Casting a copy of a card (707.12) goes through the same sequence in this mode: the copy is created in the zone the card is in ([zoneChanges.copyCard]) and cast from there, as the card would be.
// TODO(#125, 707.10c): "You may choose new targets" for a copy of a spell, which is the copy of a spell on the stack and not a card; the copy of a card has its targets chosen as it is cast (601.2c).
// TODO(#125, 707.12a): an effect that creates several copies and says "may cast" has the player choose for each one whether to cast it; the effects written so far make one.
// TODO(#125, 707.13, 707.14): the copy of a card defined by name, or as it last existed in a graveyard (Garth One-Eye, Magar of the Magic Strings).
// TODO(#125, 707.10): the copy of a card that another player owns is owned by that player here, and not by the player who casts it, as the copy of a spell is.

// MayCastWithoutPaying has the player you choose whether to cast the card without paying its mana cost, if they can begin to (601.3, 608.2d), then cast it (608.2g).
func (r *resolution) MayCastWithoutPaying(id ObjectID, values model.Numbers) bool {
	if !r.g.players.InGame(r.you) || !r.g.objects.Exists(id) || r.g.objects.IsAbility(id) {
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
func (r *resolution) freeCast(id ObjectID, values model.Numbers) *rules.Rule[model.CastPermission] {
	return &rules.Rule[model.CastPermission]{
		Ref:  rules.Ref{Origin: rules.OriginInstruction, Source: r.object},
		View: r.g.view(r.source, r.you),
		Mod: model.CastPermission{
			From: r.g.objects.Object(id).Zone, Spells: model.AnySpell, Instead: model.WithoutPayingManaCost(), ManaValue: model.Always(values),
		},
	}
}

// chooseCasting has the player choose, as the Chooser does for them, what 601.2b-c asks of them as they begin to cast the card, among what they may begin it as:
// the form, the optional costs paid, the modes and targets, and what they name for the additional cost. X is 0, as the cost has none to pay (107.3b).
// ok is false if some choice can't be made: no mode with a legal choice of targets, or nothing for an additional cost.
func (g *Game) chooseCasting(cc *castCtx, begin []candidate, resolving ObjectID) (choices CastChoices, ok bool) {
	p, id := cc.p, cc.id
	granted := cc.mode.granted.Ref
	begin = slices.DeleteFunc(slices.Clone(begin), func(c candidate) bool { return c.perm.Ref != granted })
	if len(begin) == 0 {
		return CastChoices{}, false
	}
	choices.Way = g.chooseForm(p, begin, resolving)
	begin = slices.DeleteFunc(begin, func(c candidate) bool { return c.Way != choices.Way })
	for i := range g.layers.Copiable((*layersPort)(g), id, choices.Way.Form).OptionalCosts {
		with := append(slices.Clone(choices.Optional), i)
		if j := slices.IndexFunc(begin, func(c candidate) bool { return slices.Equal(c.Optional, with) }); j >= 0 && g.payableNow(cc, begin[j]) &&
			len(g.choose(Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: model.ActionCast}, Options: []Option{{Kind: OptionKindDo, Number: i}}, Most: 1})) > 0 {
			choices.Optional = with
		}
	}
	announcement := targetingIn(g.castAs(cc, choices.Way)).Announcement(nil)
	options := g.targeting.options((*targetingPort)(g), announcement, (*targetingPort)(g).Sight(id, p, 0), 0)
	modes, targets, ok := g.targeting.chooseAnnounced((*targetingPort)(g), id, options, p)
	if !ok {
		return CastChoices{}, false
	}
	if announcement.Modal {
		choices.Modes = modes
	}
	choices.Targets = targets
	if candidates := g.paidCandidates(p, id, choices.Way.Form); len(candidates) > 0 {
		action := model.ActionSacrifice
		if g.layers.Copiable((*layersPort)(g), id, choices.Way.Form).Additional.SacrificeN.N == 0 {
			action = 0
		}
		for _, o := range g.choose(Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: action}, Options: choosing.ObjectOptions(candidates), Least: 1, Most: 1}) {
			choices.Paid = append(choices.Paid, o.Object)
		}
	}
	return choices, true
}

// payableNow reports whether the player can pay, with their mana abilities too (601.2g), the total cost of the candidate, before the modes and targets that may change it are chosen (601.2f):
// they can't choose to pay an optional cost they can't pay (608.2d).
func (g *Game) payableNow(cc *castCtx, cand candidate) bool {
	total, _ := g.costToCast(cc, cand)
	return g.costs.checkCost((*costsPort)(g), cc.p, cc.id, g.payable(cc, total, cand), 0, g.mana.manaAvailable((*costsPort)(g), cc.p)) == nil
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
		options[i] = Option{Kind: OptionKindForm, Number: i, Form: w.Form, Text: g.layers.Copiable((*layersPort)(g), begin[0].id, w.Form).Name}
	}
	chosen := g.choose(Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: model.ActionCast}, Options: options, Least: 1, Most: 1})
	return ways[chosen[0].Number]
}

// PutOnBottom puts the cards on the bottom of their owners' libraries at once, in a random order (401.4), one owner's cards after another's.
func (r *resolution) PutOnBottom(ids ...ObjectID) []model.LeftZone {
	ids = slices.DeleteFunc(slices.Clone(ids), func(id ObjectID) bool { return !r.g.objects.Exists(id) || r.g.objects.IsAbility(id) })
	r.g.rng.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
	ms := make([]objects.ZoneMove, len(ids))
	for i, id := range ids {
		ms[i] = objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneLibrary}, Bottom: true}
	}
	return r.g.zoneChanges.moveAll((*zoneChangesPort)(r.g), ms)
}

// CopyCard creates a copy of the card in the zone it is in (707.12), and returns it for the effect to cast (608.2g).
func (r *resolution) CopyCard(id ObjectID) ObjectID {
	if !r.g.objects.Exists(id) || r.g.objects.IsAbility(id) {
		return 0
	}
	return r.g.zoneChanges.copyCard((*zoneChangesPort)(r.g), id)
}
