package engine

import (
	"fmt"
	"testing"

	"mtg-engine/model"
)

// TestDamageDoesAsTheGameDid checks that each method of damage does what the code of the game it replaces does, on each state of the corpus (#277).
// It goes with the old code.
func TestDamageDoesAsTheGameDid(t *testing.T) {
	t.Parallel()

	for _, s := range mustCorpus(t) {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			for _, call := range damageCalls(damageSources(s.game)) {
				if diff := mustCompare(t, s, call.oldCode, call.newCode); diff != "" {
					t.Errorf("%s: the old and the new code differ on %s (-old +new):\n%s", s.name, call.name, diff)
				}
			}
		})
	}
}

// damageCall is one thing damage does, as the old code and as the new one do it.
type damageCall struct {
	name             string
	oldCode, newCode func(g *Game) any
}

// damageCalls are the calls compared on a state, with damage from each of the sources.
func damageCalls(sources []ObjectID) []damageCall {
	calls := []damageCall{{
		name: "what damage is an event and whether it can be prevented",
		oldCode: func(g *Game) any {
			read := []any{g.cantBePrevented()}
			for _, d := range damageFrom(g, sources, -1, 0, 1) {
				read = append(read, g.isDamageEvent(d))
			}
			return read
		},
		newCode: func(g *Game) any {
			read := []any{g.damage.cantBePrevented((*damagePort)(g))}
			for _, d := range damageFrom(g, sources, -1, 0, 1) {
				read = append(read, g.damage.isDamageEvent((*damagePort)(g), d))
			}
			return read
		},
	}}
	for _, combat := range []bool{false, true} {
		calls = append(calls, damageCall{
			// Damage of 0 is what a prevention effect that prevents all of it leaves (615.6).
			name: fmt.Sprintf("each damage a prevention effect left at 0, combat %t", combat),
			oldCode: func(g *Game) any {
				g.beginSimultaneous()
				defer g.endSimultaneous()
				for _, d := range inCombat(damageFrom(g, sources, 0), combat) {
					g.dealOne(d)
				}
				return nil
			},
			newCode: func(g *Game) any {
				g.beginSimultaneous()
				defer g.endSimultaneous()
				for _, d := range inCombat(damageFrom(g, sources, 0), combat) {
					g.damage.dealOne((*damagePort)(g), d)
				}
				return nil
			},
		}, damageCall{
			name: fmt.Sprintf("each source dealing damage to everything, combat %t", combat),
			oldCode: func(g *Game) any {
				for _, source := range sources {
					g.dealDamage(inCombat(damageFrom(g, []ObjectID{source}, 0, 2), combat))
				}
				return nil
			},
			newCode: func(g *Game) any {
				for _, source := range sources {
					g.damage.dealDamage((*damagePort)(g), inCombat(damageFrom(g, []ObjectID{source}, 0, 2), combat))
				}
				return nil
			},
		}, damageCall{
			name: fmt.Sprintf("all the sources dealing damage at once, combat %t", combat),
			oldCode: func(g *Game) any {
				g.dealDamage(inCombat(damageFrom(g, sources, 7), combat)) // more than a planeswalker's loyalty
				return nil
			},
			newCode: func(g *Game) any {
				g.damage.dealDamage((*damagePort)(g), inCombat(damageFrom(g, sources, 7), combat))
				return nil
			},
		})
	}
	return calls
}

// damageSources returns the objects compared as sources of damage: the creatures the game has had, those that left as they last existed, and one that isn't a creature.
func damageSources(g *Game) []ObjectID {
	var sources []ObjectID
	other := ObjectID(0)
	for id := range ObjectID(len(g.objects.byID)) {
		switch {
		case !g.objects.known(id) || g.objects.isAbility(id):
		case g.isCreature(id):
			sources = append(sources, id)
		case other == 0 && g.objects.permanent(id) != nil:
			other = id
			sources = append(sources, id)
		}
	}
	return sources
}

// damageFrom returns damage of each of the amounts from each source to each player and each permanent, by recipient.
func damageFrom(g *Game, sources []ObjectID, amounts ...int) []model.ProposedDamage {
	var recipients []model.Recipient
	for p := range g.players.Count() {
		recipients = append(recipients, model.RecipientPlayer(p))
	}
	for _, id := range g.objects.battlefield {
		recipients = append(recipients, model.RecipientObject(id))
	}
	var dealt []model.ProposedDamage
	for _, to := range recipients {
		for _, source := range sources {
			for _, n := range amounts {
				dealt = append(dealt, model.ProposedDamage{Source: source, Amount: n, To: to})
			}
		}
	}
	return dealt
}

// inCombat returns the damage as combat damage, or not.
func inCombat(dealt []model.ProposedDamage, combat bool) []model.ProposedDamage {
	for i := range dealt {
		dealt[i].Combat = combat
	}
	return dealt
}
