package combat

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/model"
)

// LegalDivision reports whether the options of the indexes, the damage an attacker assigns (510.1c), are a division the rules allow. It is the total assignment
// that is checked (510.1e): the damage assigned so far, this division, and the most the attackers still to assign can. In it, each attacker that assigns damage
// to what it attacks, this one or an earlier one that counts on those after it, must have each of its blockers assigned lethal damage (702.19b).
func (c *Combat) LegalDivision(g board, choice *choices.Choice, chosen []int) bool {
	assigned := slices.Clone(c.assigned)
	for i, o := range choice.Options {
		assigned = append(assigned, damageTo(choice.Object, choosing.TimesChosen(chosen, i), o))
	}
	// The attacks still to assign, and those DealCombatDamage passed over without assigning anything, as they attack nothing or are blocked and have no blocker to assign to:
	// [Combat.mostToAttacked] leaves the latter out, as they can assign nothing to what they attack (510.1b, 510.1c).
	pending := slices.DeleteFunc(c.assigning(g), func(a model.Attack) bool {
		return a.Attacker == choice.Object || slices.ContainsFunc(c.assigned, func(d model.ProposedDamage) bool { return d.Source == a.Attacker })
	})
	total := slices.Concat(assigned, c.mostToAttacked(g, assigned, pending))
	return !slices.ContainsFunc(assigned, func(d model.ProposedDamage) bool {
		blockers := c.Blockers(g, d.Source)
		toBlocker := func(id model.ObjectID) bool { return d.To == model.RecipientObject(id) }
		if d.Amount <= 0 || slices.ContainsFunc(blockers, toBlocker) {
			return false
		}
		return slices.ContainsFunc(blockers, func(id model.ObjectID) bool {
			return amountTo(assigned, d.Source, id) < c.lethalDamage(g, d.Source, id, total)
		})
	})
}

// mostToAttacked returns the most damage each of the attacks can assign to what it attacks, the others assigning theirs after those assigned: all of its power,
// less, if it is blocked, what is lethal to its blockers (702.19b). Attackers of planeswalkers that block can count on each other in a loop (510.1e),
// so each starts at its power and is lowered until what all assign is enough for each. What is left may be less than none, which counts for nothing.
func (c *Combat) mostToAttacked(g board, assigned []model.ProposedDamage, attacks []model.Attack) []model.ProposedDamage {
	var most []model.ProposedDamage
	for _, a := range attacks {
		if to, ok := c.attacked(g, a); ok && c.canDamageAttacked(g, a) {
			most = append(most, damageTo(a.Attacker, g.Power(a.Attacker), to))
		}
	}
	for lowered := true; lowered; {
		lowered = false
		for i, d := range most {
			left := g.Power(d.Source)
			total := slices.Concat(assigned, most)
			for _, blocker := range c.Blockers(g, d.Source) {
				left -= c.lethalDamage(g, d.Source, blocker, total)
			}
			if left < d.Amount {
				most[i].Amount, lowered = left, true
			}
		}
	}
	return most
}

// lethalDamage returns the damage that is lethal to the creature for a source assigning combat damage to it: what its toughness leaves after the damage marked on it (120.6)
// and the damage other creatures have assigned to it in the same combat damage step, which is lethal whatever its amount from a source with deathtouch (702.19b, 702.2c),
// and 1 from a source with deathtouch if any is left (702.2c). Abilities that would change the damage dealt aren't taken into account (702.19b).
func (c *Combat) lethalDamage(g board, source, id model.ObjectID, assigned []model.ProposedDamage) int {
	lethal := g.Toughness(id) - g.Damage(id)
	for _, d := range assigned {
		if d.Source == source || d.To != model.RecipientObject(id) || d.Amount <= 0 {
			continue
		}
		if g.HasKeyword(d.Source, model.KeywordDeathtouch) {
			return 0
		}
		lethal -= d.Amount
	}
	if lethal > 0 && g.HasKeyword(source, model.KeywordDeathtouch) {
		return 1
	}
	return max(lethal, 0)
}

// amountTo returns the damage the source has assigned to the creature.
func amountTo(assigned []model.ProposedDamage, source, id model.ObjectID) int {
	n := 0
	for _, d := range assigned {
		if d.Source == source && d.To == model.RecipientObject(id) {
			n += d.Amount
		}
	}
	return n
}
