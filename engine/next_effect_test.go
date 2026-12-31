package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCreateRefusesAnEffectForTheNextOccurrenceOfNothingTheEngineUsesUp checks that a resolution whose effect is for the next occurrence only (model.Next), and has modifications, no rules,
// or a rule that nothing ends it by, is a bug in the card, which Create panics at: no code would ever end it before its point does. That includes a [model.DoesntUntap] about
// permanents that no list names: they are read as the rule applies, so no untap step has permanents of its own to use it up for (#123, Frost Breath). The style guide forbids a panic
// but for a bug nothing could have prevented (#121, ADR 0001), and no card of the catalog is wrong this way, so only a direct call reaches it.
func TestCreateRefusesAnEffectForTheNextOccurrenceOfNothingTheEngineUsesUp(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		c    func(target model.ObjectID) model.Continuous
	}{
		{"modifications", func(target model.ObjectID) model.Continuous {
			return model.Continuous{Objects: model.TheseObjects{target}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}}}
		}},
		{"no rules", func(model.ObjectID) model.Continuous { return model.Continuous{} }},
		{"a replacement effect beside a cost effect", func(model.ObjectID) model.Continuous {
			return model.Continuous{
				Rules:        []model.ScopedRulesMod{{Mod: model.CostLess(1, func(model.View, model.AnnouncedCasting) bool { return true })}},
				Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{Text: "A replacement.", Applies: func(model.View, model.ProposedZoneChange) bool { return true }, Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange { return m }}}},
			}
		}},
		{"a rule nothing uses up", func(target model.ObjectID) model.Continuous {
			return model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects{target}, Mod: model.CantBeBlocked{}}}}
		}},
		{"doesn't untap, of the objects a filter matches", func(model.ObjectID) model.Continuous {
			return model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: model.ObjectFilter{Controller: model.AnOpponent()}}, Mod: model.DoesntUntap{}}}}
		}},
		{"doesn't untap, of every object", func(model.ObjectID) model.Continuous {
			return model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.DoesntUntap{}}}}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			angel := engine.PutOntoBattlefield(g, 1, "Serra Angel")

			defer func() {
				if recover() == nil {
					t.Errorf("Create with Next and %s didn't panic, want a panic", tt.name)
				}
			}()
			engine.Create(g, angel, 1, model.Next(model.UntilEndOfGame), tt.c(angel))
		})
	}
}

// TestRule611_2f_ACostEffectForTheTurnIsNotUsedUpByTheSpellItReduces checks 611.2f, 615.3: a resolution's "spells you cast this turn cost {1} less" lasts until end of turn,
// not until used up, though casting a spell uses up the cost effects that applied to it: the effect ends then only if it is for the next spell, or if it is a shield, and it is neither.
// Grizzly Bears ({1}{G}) costs {G}, and Heroic Intervention ({1}{G}) {G} afterwards. No card of the catalog creates such an effect, so a direct call does, from Grizzly Bears.
func TestRule611_2f_ACostEffectForTheTurnIsNotUsedUpByTheSpellItReduces(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, nil)
	source := engine.PutOntoBattlefield(g, 0, bears)
	engine.Create(g, source, 0, model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, func(v model.View, c model.AnnouncedCasting) bool { return c.Player == v.You() })}}})
	mustCastWith(t, g, 0, bears, engine.CastChoices{}, G)

	wantCastCost(t, g, engine.PutInHand(g, 0, "Heroic Intervention")[0], manaCost(0, G))
}
