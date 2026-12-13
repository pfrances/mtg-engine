package engine

import (
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// isDealt reports whether the damage is dealt, as the effects applied so far have made it: damage of 0 or less isn't (120.8), as damage all of which is prevented isn't (615.6).
func isDealt(d model.ProposedDamage) bool { return d.Amount > 0 }

// damagePrevention is [replacementProcess].prevent of damage.
type damagePrevention = func(g *Game, x *replacementOf[model.ProposedDamage], before, after model.ProposedDamage) model.ProposedDamage

// shieldLimit is the most of one damage the shield of the effect prevents, as the player it is around chose (615.7).
type shieldLimit struct {
	from cardtext.EffectID
	most int
}

// shieldedDamage is the damage events of a batch a shield applies to, those of [damage.dealDamage] by index, with the player who chooses which of it the shield prevents.
type shieldedDamage struct {
	k       int // the shield, by index of [Game].effects
	events  []int
	chooser PlayerID
}

// chooseShielded has the player a prevention shield is around, or its permanent's controller, choose which damage the shield prevents (615.7), for each shield that applies
// to damage from two or more sources, dealt at once, and more than what is left of it: the options are the damage, each one its source with its amount, and as many are chosen
// as the shield has left, each option no more times than its amount. The choices are made in APNAP order of the players (101.4), those of one player in the order of the shields.
// Each event then prevents no more with the shield than what was chosen for it ([damage.prevented]).
// Damage that can't be prevented asks nothing (615.12), as the shield prevents none of it ([damage.preventsNothing]), which its caller sees to.
// TODO(#297, 615.7): the choice is made from the amounts the events propose as the batch starts, so that damage a doubling applied before the shield makes bigger is limited to the amount chosen.
func (g *Game) chooseShielded(events []replacementProcess[model.ProposedDamage]) {
	var shielded []shieldedDamage
	for k := range g.effects {
		if s, ok := g.shieldedDamage(k, events); ok {
			shielded = append(shielded, s)
		}
	}
	slices.SortStableFunc(shielded, func(a, b shieldedDamage) int {
		return g.players.APNAPRank(g.turn.Active(), a.chooser) - g.players.APNAPRank(g.turn.Active(), b.chooser)
	})
	limits := make([][]shieldLimit, len(events))
	for _, s := range shielded {
		options := make([]Option, len(s.events))
		for j, i := range s.events {
			options[j] = Option{Kind: OptionKindObject, Object: events[i].e.Source, Number: events[i].e.Amount}
		}
		affected, _ := events[s.events[0]].e.Affected()
		left := g.effects[s.k].shield
		chosen := g.chosen(Choice{Player: s.chooser, Object: affected, Purpose: model.Purpose{Action: model.ActionPreventDamage}, Options: options, Least: left, Most: left, MoreThanOnce: true})
		for j, i := range s.events {
			limits[i] = append(limits[i], shieldLimit{from: g.effects[s.k].ID, most: choosing.TimesChosen(chosen, j)})
		}
	}
	for i := range events {
		if len(limits[i]) > 0 {
			events[i].prevent = limitedBy(limits[i], events[i].prevent)
		}
	}
}

// shieldedDamage returns the events the shield of the effect, by index, applies to, if it is one that prevents damage from two or more of them, more than what is left of it.
func (g *Game) shieldedDamage(k int, events []replacementProcess[model.ProposedDamage]) (shieldedDamage, bool) {
	e := &g.effects[k]
	s := shieldedDamage{k: k}
	total := 0
	if e.shield == 0 {
		return s, false
	}
	for i := range events {
		j := slices.IndexFunc(events[i].rs, func(x replacementOf[model.ProposedDamage]) bool { return x.from == e.ID })
		if j < 0 || !events[i].rs[j].r.Applies(g.view(events[i].rs[j].source, events[i].rs[j].you), events[i].e) {
			continue
		}
		s.events, total = append(s.events, i), total+events[i].e.Amount
		if affected, player := events[i].e.Affected(); affected != 0 {
			s.chooser = g.controller(affected)
		} else {
			s.chooser = player
		}
	}
	return s, len(s.events) >= 2 && total > e.shield
}

// limitedBy returns the prevention of damage by [damage.prevented], limited for each shield of the limits to the most chosen for it.
func limitedBy(limits []shieldLimit, prevent damagePrevention) damagePrevention {
	return func(g *Game, x *replacementOf[model.ProposedDamage], before, after model.ProposedDamage) model.ProposedDamage {
		if i := slices.IndexFunc(limits, func(l shieldLimit) bool { return l.from == x.from }); i >= 0 {
			after.Amount = before.Amount - min(before.Amount-after.Amount, limits[i].most)
		}
		return prevent(g, x, before, after)
	}
}

// reduceShield reduces the shield of the effect that has the id, which hasn't ended, by the damage it has prevented (615.7): once nothing is left of it, it is used up,
// and ends ([Game.endAt], 615.3).
func (g *Game) reduceShield(id cardtext.EffectID, n int) {
	k, _ := g.effectIndex(id)
	if g.effects[k].shield -= n; g.effects[k].shield == 0 {
		g.endAt(usedUp(g.effects[k].ID))
	}
}
