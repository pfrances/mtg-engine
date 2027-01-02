package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// sanctuaryCard is an enchantment with "Creatures can't attack you or planeswalkers you control", and nothing else.
func sanctuaryCard() *model.OracleCard {
	return model.Permanent(model.CopiableValues{Name: "Sanctuary", Types: model.NewTypeSet(model.CardTypeEnchantment), Abilities: []model.Ability{
		model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
			Scope: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}},
			Mod:   model.CantAttackYou{},
		}}}},
	}})
}

// sanctuaryGame is a game of so many players at player 0's declare attackers step, player 1 having a Sanctuary, and player 0 the Grizzly Bears it returns.
func sanctuaryGame(t *testing.T, players int) (g *engine.Game, bears model.ObjectID) {
	t.Helper()

	cfg, decks := testConfig(t, sanctuaryCard())
	for len(decks) < players {
		decks = append(decks, decks[0])
	}
	g = mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	bears = engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 1, "Sanctuary")
	return g, bears
}

// TestRule508_1c_ACreatureThatCantAttackYouMayAttackAnotherPlayer checks 508.1c: neither the player nor their planeswalker may be attacked by it, another player may.
func TestRule508_1c_ACreatureThatCantAttackYouMayAttackAnotherPlayer(t *testing.T) {
	t.Parallel()

	g, bears := sanctuaryGame(t, 3)
	liliana := putWalker(g, 1, "Liliana, the Last Hope", 3)
	mustPassUntil(t, g, 1, model.StepDeclareAttackers)

	other := model.Attack{Attacker: bears, Defender: 2}
	if got, want := g.AttackOptions(0), []model.Attack{other}; !slices.Equal(got, want) {
		t.Errorf("AttackOptions(0) = %+v, want %+v", got, want)
	}
	for _, barred := range []model.Attack{{Attacker: bears, Defender: 1}, {Attacker: bears, Defender: 1, Planeswalker: liliana}} {
		if err := g.DeclareAttackers(0, []model.Attack{barred}); !errors.Is(err, engine.ErrCantAttack) {
			t.Errorf("DeclareAttackers(0, %+v) = %v, want ErrCantAttack", barred, err)
		}
	}
	mustDeclareAttackers(t, g, other)
}

// TestRule508_1c_ACreatureWithNobodyElseToAttackCantAttack checks 508.1, 508.1c: with no other opponent the creature can't attack, and the game waits on no declaration.
func TestRule508_1c_ACreatureWithNobodyElseToAttackCantAttack(t *testing.T) {
	t.Parallel()

	g, bears := sanctuaryGame(t, 2)
	mustPassUntil(t, g, 1, model.StepBeginningOfCombat)

	if g.CanAttack(bears) {
		t.Errorf("CanAttack(Grizzly Bears) = true, want false")
	}
	passRound(t, g)
	if p, ok := engine.DeclaringPlayer(g); ok || g.Step() != model.StepDeclareAttackers {
		t.Errorf("DeclaringPlayer() = %d, %t in %v, want nobody in the declare attackers step", p, ok, g.Step())
	}
}

// TestRule508_1c_ARestrictionOnAttackingYouLeavesTheCreaturesItDoesntCover checks 508.1c: under "Green creatures can't attack you", a red creature still may.
func TestRule508_1c_ARestrictionOnAttackingYouLeavesTheCreaturesItDoesntCover(t *testing.T) {
	t.Parallel()

	greenOnly := model.Permanent(model.CopiableValues{Name: "Green Sanctuary", Types: model.NewTypeSet(model.CardTypeEnchantment), Abilities: []model.Ability{
		model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
			Scope: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Colors: model.NewColors(model.ColorGreen)}},
			Mod:   model.CantAttackYou{},
		}}}},
	}})
	cfg, decks := testConfig(t, greenOnly)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	bears, giant := engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Hill Giant")
	engine.PutOntoBattlefield(g, 1, "Green Sanctuary")
	mustPassUntil(t, g, 1, model.StepDeclareAttackers)

	if got, want := g.AttackOptions(0), []model.Attack{{Attacker: giant, Defender: 1}}; !slices.Equal(got, want) {
		t.Errorf("AttackOptions(0) = %+v, want %+v: Grizzly Bears %d are green", got, want, bears)
	}
}

// TestRule508_1d_ARequirementNeverAsksForAnAttackARestrictionForbids checks 508.1d: the creature that attacks player 1 if able is under their Sanctuary,
// so attacking player 2 obeys the most requirements it can.
func TestRule508_1d_ARequirementNeverAsksForAnAttackARestrictionForbids(t *testing.T) {
	t.Parallel()

	lure := instant("Lure", model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}), func(ctx model.Ctx, targets []model.ObjectID) {
		ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{
			{Scope: model.TheseObjects(targets), Mod: model.AttacksIfAble{}},
			{Scope: model.TheseObjects(targets), Mod: model.AttacksPlayerIfAble{Player: 1}},
		}})
	}))
	cfg, decks := testConfig(t, sanctuaryCard(), lure)
	decks = append(decks, decks[0])
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 1, "Sanctuary")
	mustCastWith(t, g, 0, "Lure", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))})
	resolveStack(t, g)
	mustPassUntil(t, g, 1, model.StepDeclareAttackers)

	if !g.MustAttack(bears) {
		t.Errorf("MustAttack(Grizzly Bears) = false, want true")
	}
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 2})
}
