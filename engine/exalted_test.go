package engine_test

// Akrasan Squire: "Exalted (Whenever a creature you control attacks alone, that creature gets +1/+1 until end of turn.)"

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule702_83a_ACreatureThatAttacksAloneGetsOnePlusOnePerInstanceOfExalted checks 702.83a, 702.83b and 506.5: the Bears attack alone, with two Squires, and then not.
func TestRule702_83a_ACreatureThatAttacksAloneGetsOnePlusOnePerInstanceOfExalted(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		attackers []int // indexes of the permanents of player 0
		power     int
	}{
		"alone":       {attackers: []int{0}, power: 4},
		"with_others": {attackers: []int{0, 1}, power: 2},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, akrasanSquire())}, startAt(model.StepBeginningOfCombat,
				engine.Permanent{Card: "Grizzly Bears"}, engine.Permanent{Card: "Akrasan Squire"}, engine.Permanent{Card: "Akrasan Squire"}))
			permanents := g.Permanents(0)
			passAll(t, g)
			var attacks []model.Attack
			for _, i := range tc.attackers {
				attacks = append(attacks, model.Attack{Attacker: permanents[i], Defender: 1})
			}

			mustDeclareAttackers(t, g, attacks...)
			mustResolveStack(t, g)

			if got := g.Power(permanents[0]); got != tc.power {
				t.Errorf("Power(Grizzly Bears) = %d, want %d", got, tc.power)
			}
		})
	}
}

// TestRule702_83a_ExaltedIgnoresAnOpponentsCreature checks "a creature you control": player 0's Bears attack alone, and the Squire is player 1's.
func TestRule702_83a_ExaltedIgnoresAnOpponentsCreature(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, akrasanSquire())}, startAt(model.StepBeginningOfCombat,
		engine.Permanent{Card: "Grizzly Bears"}, engine.Permanent{Card: "Akrasan Squire", Owner: 1, EnteredUnder: 1}))
	bears := g.Permanents(0)[0]
	passAll(t, g)

	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
	mustResolveStack(t, g)

	if got := g.Power(bears); got != 2 {
		t.Errorf("Power(Grizzly Bears) = %d, want 2", got)
	}
}

func akrasanSquire() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Akrasan Squire",
		ManaCost:  model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Human", "Soldier"),
		Power:     1,
		Toughness: 1,
		Oracle:    "Exalted",
		Abilities: []model.Ability{model.Exalted().Paragraph(1)},
	})
}
