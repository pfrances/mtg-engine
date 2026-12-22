package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const tenaciousHunter = "Tenacious Hunter"

// tenaciousHunterCard is Tenacious Hunter, which a test puts in the catalog.
//
// As long as a creature has a -1/-1 counter on it, Tenacious Hunter has vigilance and deathtouch.
func tenaciousHunterCard() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: tenaciousHunter, ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorGreen: 2}},
		Oracle: "As long as a creature has a -1/-1 counter on it, this creature has vigilance and deathtouch.",
		Types:  model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Crocodile"), Power: 4, Toughness: 4,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{This: true, Where: func(v model.View, _ model.Object) bool {
					return len(v.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Where: func(_ model.View, o model.Object) bool {
						return o.Counters.Of(model.CounterKindMinusOneMinusOne) > 0
					}})) > 0
				}}},
				Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordVigilance, model.KeywordDeathtouch)}},
			}},
		},
	})
}

// TestRule510_2_TheSourceOfDamageIsAsItIsBeforeAnyOfTheCombatDamageIsDealt checks 510.2, 120.3, 702.2b: Glistener Elf and a Hill Giant with two +1/+1 counters attack,
// blocked by Grizzly Bears and Tenacious Hunter. The Elf's damage puts the first -1/-1 counter on a creature, but the Hunter's is dealt at once with it,
// by a source that doesn't have deathtouch, so the Giant, 5/5 with 4 damage, isn't destroyed.
func TestRule510_2_TheSourceOfDamageIsAsItIsBeforeAnyOfTheCombatDamageIsDealt(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 0, nil, tenaciousHunterCard())
	elf, giant := engine.PutOntoBattlefield(g, 0, "Glistener Elf"), engine.PutOntoBattlefield(g, 0, "Hill Giant")
	engine.PutCounters(g, giant, engine.CounterKindPlusOnePlusOne, 2)
	bears, hunter := engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), engine.PutOntoBattlefield(g, 1, tenaciousHunter)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: elf, Defender: 1}, engine.Attack{Attacker: giant, Defender: 1})
	passAll(g)
	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: bears, Attacker: elf}, engine.Block{Blocker: hunter, Attacker: giant})
	mustPassUntil(t, g, 1, engine.StepEndOfCombat)

	if got := g.Counters(bears, engine.CounterKindMinusOneMinusOne); got != 1 {
		t.Errorf("-1/-1 counters on Grizzly Bears = %d, want 1", got)
	}
	if got := permanentNames(g, 0); !slices.Contains(got, "Hill Giant") {
		t.Errorf("Permanents(0) = %q, want Hill Giant, which was dealt damage by a source without deathtouch", got)
	}
}
