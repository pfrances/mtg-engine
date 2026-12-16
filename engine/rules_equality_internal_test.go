package engine

import (
	"fmt"
	"testing"

	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

// TestRulesInForceAreCollectedAsTheGameDid checks #277: the package of the rules in force collects the effects that affect the rules (613.11), the rules of one kind among them
// and the players they are about as the old Game methods it replaces do, on each state of the corpus. It goes with the old code.
func TestRulesInForceAreCollectedAsTheGameDid(t *testing.T) {
	t.Parallel()

	for _, s := range append(mustCorpus(t), mustRuledState(t)) {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			old := func(g *Game) any {
				came := rulesTold{Effects: toldEach(g.rulesEffectsInto(nil)), HandSizes: toldRules(rulesInForceOf[model.HandSizeRule](g))}
				for p := range g.players.Count() {
					came.CantGain, came.CantLose = append(came.CantGain, isRuledFor[model.CantGainLife](g, p)), append(came.CantLose, isRuledFor[model.CantLoseLife](g, p))
				}
				return came
			}
			tip := func(g *Game) any {
				port := (*rulesPort)(g)
				came := rulesTold{Effects: toldEach(rules.EffectsInForce(port)), HandSizes: toldRules(rules.InForce[model.HandSizeRule](port))}
				for p := range g.players.Count() {
					came.CantGain, came.CantLose = append(came.CantGain, rules.AppliesTo[model.CantGainLife](port, p)), append(came.CantLose, rules.AppliesTo[model.CantLoseLife](port, p))
				}
				return came
			}
			if diff := mustCompare(t, s, old, tip); diff != "" {
				t.Errorf("%s: the game and the package of the rules in force differ (-game +package):\n%s", s.name, diff)
			}
		})
	}
}

// mustRuledState returns a state built for what the corpus' games have none of: a creature with two keywords that change the rules, a rule of a permanent another player than its owner controls (109.5),
// one of an ability an effect grants (613.7a), which no catalog card does, and two of effects resolutions created for other players than the first.
func mustRuledState(t *testing.T) state {
	t.Helper()

	g := mustCorpusGame(t, DefaultChooser{}, 3)
	brute := PutOntoBattlefield(g, 0, "Boggart Brute")
	profusion := PutOntoBattlefield(g, 1, "Null Profusion")
	if !Attach(g, PutOntoBattlefield(g, 0, "Rune of Flight"), brute) || !Attach(g, PutOntoBattlefield(g, 2, "Confiscate"), profusion) {
		t.Fatal("Rune of Flight or Confiscate isn't attached in the state built for the rules in force")
	}
	noMaximum := model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.NoMaximumHandSize{Players: model.You()}}}}
	PutCardOntoBattlefield(g, 0, model.Permanent(model.CopiableValues{
		Name: "Test Standard", Types: model.NewTypeSet(CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(CardTypeCreature)}},
			Mods:    []model.Mod{model.GrantAbility{Ability: model.Static{Effect: noMaximum}}},
		}}},
	}))
	for _, p := range []PlayerID{1, 2} {
		Create(g, brute, p, model.UntilEndOfGame, noMaximum)
	}
	return state{name: "rules in force", game: g, playedOn: map[string]bool{}}
}

// rulesTold is what the code tells of the rules in force: the effects that affect the rules, the rules about hand sizes among them, and the players who can't gain or lose life.
type rulesTold struct {
	Effects, HandSizes []string
	CantGain, CantLose []bool
}

// toldEach returns what each effect says.
func toldEach(effects []rules.Effect) []string {
	var told []string
	for _, e := range effects {
		told = append(told, fmt.Sprintf("%+v", e))
	}
	return told
}

// toldRules returns what each rule says, and of its view, which is of the game asked, only whether there is one.
func toldRules[T any](rs []rules.Rule[T]) []string {
	var told []string
	for _, r := range rs {
		told = append(told, fmt.Sprintf("%+v %+v %+v %+v %t", r.Ref, r.Stamp, r.Scope, r.Mod, r.View != nil))
	}
	return told
}
