package engine_test

// Royal Trooper, a 2/2: "Whenever this creature blocks, it gets +2/+2 until end of turn." Loyal Sentry: "When this creature blocks a creature, destroy that creature and this creature."
// Somberwald Alpha, a 3/2: "Whenever a creature you control becomes blocked, it gets +1/+1 until end of turn." Gloom Sower: "Whenever this creature becomes blocked by a creature,
// that creature's controller loses 2 life and you gain 2 life."
// Serra Inquisitors, a 3/3: "Whenever this creature blocks or becomes blocked by one or more black creatures, this creature gets +2/+0 until end of turn." Typhoid Rats is black.
// Swamp Mosquito, a 0/1 with flying: "Whenever this creature attacks and isn't blocked, defending player gets a poison counter."
// Seifer, Balamb Rival: "Whenever a creature attacking one of your opponents becomes blocked by two or more creatures, that attacking creature gains deathtouch until end
// of turn" (509.3e, 508.1b). Liliana, the Last Hope is a planeswalker to attack.

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const (
	royalTrooper = "Royal Trooper"
	loyalSentry  = "Loyal Sentry"
	alpha        = "Somberwald Alpha"
	gloomSower   = "Gloom Sower"
	inquisitors  = "Serra Inquisitors"
	mosquito     = "Swamp Mosquito"
	seifer       = "Seifer, Balamb Rival"
	liliana      = "Liliana, the Last Hope"
)

func TestRule509_3a_AnAbilityOfACreatureThatBlocksTriggersAsItIsDeclaredAsABlocker(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Grizzly Bears"}, []string{royalTrooper, royalTrooper})

	mustDeclareBlockers(t, g, 1, model.Block{Blocker: blockers[0], Attacker: attackers[0]})

	if got, want := len(g.Stack()), 1; got != want {
		t.Fatalf("len(Stack()) = %d, want %d, for the one Trooper that blocks", got, want)
	}
	resolveStack(t, g)
	for i, want := range []int{4, 2} {
		if o, _ := g.Object(blockers[i]); o.Power != want {
			t.Errorf("power of Trooper %d = %d, want %d", i, o.Power, want)
		}
	}
}

func TestRule509_3b_AnAbilityOfACreatureThatBlocksACreatureIsAboutTheCreatureItBlocks(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Hill Giant", "Grizzly Bears"}, []string{loyalSentry})

	mustDeclareBlockers(t, g, 1, model.Block{Blocker: blockers[0], Attacker: attackers[0]})
	resolveStack(t, g)

	if got, want := permanentNames(g, 0), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) = %q, want %q", got, want)
	}
	if got := permanentNames(g, 1); len(got) != 0 {
		t.Errorf("Permanents(1) = %q, want none", got)
	}
}

func TestRule800_4a_TheBlocksDeclaredTriggerAsTheLastDefendingPlayerAwaitedConcedes(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Grizzly Bears"}, {Card: "Hill Giant"},
			{Card: royalTrooper, Owner: 1, EnteredUnder: 1}, {Card: "Grizzly Bears", Owner: 2, EnteredUnder: 2},
		},
	})
	mustReachDeclareAttackers(t, g)
	attackers := g.Permanents(0)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attackers[0], Defender: 1}, model.Attack{Attacker: attackers[1], Defender: 2})
	passAll(t, g)
	trooper := g.Permanents(1)[0]
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: trooper, Attacker: attackers[0]})

	mustConcede(t, g, 2)

	if got, want := len(g.Stack()), 1; got != want {
		t.Fatalf("len(Stack()) = %d, want %d, for the Trooper that blocks", got, want)
	}
	resolveStack(t, g)
	if o, _ := g.Object(trooper); o.Power != 4 {
		t.Errorf("power of Royal Trooper = %d, want 4", o.Power)
	}
}

func TestRule509_3c_AnAbilityOfACreatureThatBecomesBlockedTriggersOnceHoweverManyCreaturesBlockIt(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Grizzly Bears", "Hill Giant", alpha}, []string{"Grizzly Bears", "Grizzly Bears"})

	mustDeclareBlockers(t, g, 1, model.Block{Blocker: blockers[0], Attacker: attackers[0]}, model.Block{Blocker: blockers[1], Attacker: attackers[0]})

	if got, want := len(g.Stack()), 1; got != want {
		t.Fatalf("len(Stack()) = %d, want %d, for the one attacker that became blocked", got, want)
	}
	resolveStack(t, g)
	for i, want := range []int{3, 3, 3} {
		if o, _ := g.Object(attackers[i]); o.Power != want {
			t.Errorf("power of attacker %d = %d, want %d", i, o.Power, want)
		}
	}
}

func TestRule509_3d_AnAbilityOfACreatureThatBecomesBlockedByACreatureTriggersForEachBlocker(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{gloomSower}, []string{"Grizzly Bears", "Grizzly Bears"})

	mustDeclareBlockers(t, g, 1, model.Block{Blocker: blockers[0], Attacker: attackers[0]}, model.Block{Blocker: blockers[1], Attacker: attackers[0]})

	if got, want := len(g.Stack()), 2; got != want {
		t.Fatalf("len(Stack()) = %d, want %d, one for each blocker", got, want)
	}
	resolveStack(t, g)
	if got, want := []int{g.Life(0), g.Life(1)}, []int{24, 16}; !slices.Equal(got, want) {
		t.Errorf("life totals = %v, want %v", got, want)
	}
}

func TestRule509_3e_AnAbilityAboutOneOrMoreBlockersTriggersOnceHoweverManyThereAre(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{inquisitors}, []string{"Typhoid Rats", "Typhoid Rats"})

	mustDeclareBlockers(t, g, 1, model.Block{Blocker: blockers[0], Attacker: attackers[0]}, model.Block{Blocker: blockers[1], Attacker: attackers[0]})

	if got, want := len(g.Stack()), 1; got != want {
		t.Fatalf("len(Stack()) = %d, want %d", got, want)
	}
	resolveStack(t, g)
	if o, _ := g.Object(attackers[0]); o.Power != 5 {
		t.Errorf("power of Serra Inquisitors = %d, want 5", o.Power)
	}
}

func TestRule509_3e_AnAbilityOfACreatureThatBlocksOrBecomesBlockedTriggersAsItBlocks(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{"Typhoid Rats"}, []string{inquisitors})

	mustDeclareBlockers(t, g, 1, model.Block{Blocker: blockers[0], Attacker: attackers[0]})
	resolveStack(t, g)

	if o, _ := g.Object(blockers[0]); o.Power != 5 {
		t.Errorf("power of Serra Inquisitors = %d, want 5", o.Power)
	}
}

func TestRule509_3f_AnAbilityAboutABlockerWithACharacteristicDoesntTriggerForOneWithout(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{inquisitors}, []string{"Grizzly Bears"})

	mustDeclareBlockers(t, g, 1, model.Block{Blocker: blockers[0], Attacker: attackers[0]})

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %q, want none for a green blocker", names(g, got))
	}
}

func TestRule509_3g_AnAbilityOfAnAttackingCreatureNobodyCanBlockTriggers(t *testing.T) {
	t.Parallel()

	g, _, _ := mustAttackedGame(t, []string{mosquito}, []string{"Grizzly Bears"})

	if got, want := len(g.Stack()), 1; got != want {
		t.Fatalf("len(Stack()) = %d, want %d", got, want)
	}
	resolveStack(t, g)
	if got, want := g.PoisonCounters(1), 1; got != want {
		t.Errorf("PoisonCounters(1) = %d, want %d", got, want)
	}
}

func TestRule509_3g_AnAbilityOfAnAttackingCreatureNoBlockerIsDeclaredForTriggers(t *testing.T) {
	t.Parallel()

	g, _, _ := mustAttackedGame(t, []string{mosquito}, []string{"Giant Spider"})

	mustDeclareBlockers(t, g, 1)

	if got, want := len(g.Stack()), 1; got != want {
		t.Fatalf("len(Stack()) = %d, want %d", got, want)
	}
	resolveStack(t, g)
	if got, want := g.PoisonCounters(1), 1; got != want {
		t.Errorf("PoisonCounters(1) = %d, want %d", got, want)
	}
}

func TestRule509_3g_AnAbilityOfAnAttackingCreatureThatIsBlockedDoesntTrigger(t *testing.T) {
	t.Parallel()

	g, attackers, blockers := mustAttackedGame(t, []string{mosquito}, []string{"Giant Spider"})

	mustDeclareBlockers(t, g, 1, model.Block{Blocker: blockers[0], Attacker: attackers[0]})

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %q, want none", names(g, got))
	}
}

func TestRule802_4_TheBlockersOfEveryDefendingPlayerAreDeclaredBeforeAnAbilityTriggers(t *testing.T) {
	t.Parallel()

	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: mosquito}, {Card: mosquito}, {Card: alpha},
			{Card: "Giant Spider", Owner: 1, EnteredUnder: 1}, {Card: "Giant Spider", Owner: 2, EnteredUnder: 2},
		},
	}
	g := mustStartAt(t, engine.Config{}, s)
	mustReachDeclareAttackers(t, g)
	mine := g.Permanents(0)
	mustDeclareAttackers(t, g, model.Attack{Attacker: mine[0], Defender: 1}, model.Attack{Attacker: mine[1], Defender: 2}, model.Attack{Attacker: mine[2], Defender: 1})
	passAll(t, g)

	mustDeclareBlockers(t, g, 1, model.Block{Blocker: g.Permanents(1)[0], Attacker: mine[2]})
	if got := g.Stack(); len(got) != 0 {
		t.Fatalf("Stack() = %q before the last declaration, want none", names(g, got))
	}
	mustDeclareBlockers(t, g, 2)
	resolveStack(t, g)

	if got, want := []int{g.PoisonCounters(1), g.PoisonCounters(2)}, []int{1, 1}; !slices.Equal(got, want) {
		t.Errorf("poison counters = %v, want %v", got, want)
	}
	if o, _ := g.Object(mine[2]); o.Power != 4 {
		t.Errorf("power of Somberwald Alpha = %d, want 4", o.Power)
	}
}

// Coveted Jewel: "Whenever one or more creatures an opponent controls attack you and aren't blocked, that player draws three cards and gains control of this artifact. Untap it."
// The "if" clause stands in for "attack you", which the wording can't say: AttacksAndIsntBlocked takes no whom, unlike Attacks.
func TestRule509_3g_AnAbilityAboutOneOrMoreUnblockedCreaturesTriggersOnceHoweverManyThereAre(t *testing.T) {
	t.Parallel()

	creature := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	jewel := model.PartlyWired(model.Permanent(model.CopiableValues{
		Name:     "Coveted Jewel",
		ManaCost: model.ManaCost{Generic: 6},
		Types:    model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.WheneverThat(
			model.AttacksAndIsntBlocked(model.OneOrMore(creature).ControlledBy(model.AnOpponent())).If(func(v model.View, unblocked model.List[model.BecameUnblocked]) bool {
				return slices.ContainsFunc(slices.Collect(unblocked.All), func(attack model.BecameUnblocked) bool { return attack.Defending == v.You() })
			}),
			model.DoThat(func(ctx model.Ctx, unblocked model.List[model.BecameUnblocked]) {
				attack, _ := unblocked.First()
				ctx.Draw(3, ctx.Object(attack.Attacker).Controller)
			}))},
	}), "the draw as it enters, its mana ability, and that player's control of it, untapped")
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, jewel)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Forest", "Forest", "Forest")}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Grizzly Bears"}, {Card: "Hill Giant"}, {Card: "Coveted Jewel", Owner: 1, EnteredUnder: 1},
		},
	})
	mustReachDeclareAttackers(t, g)
	attackers := g.Permanents(0)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attackers[0], Defender: 1}, model.Attack{Attacker: attackers[1], Defender: 1})

	passAll(t, g)

	if got, want := len(g.Stack()), 1; got != want {
		t.Fatalf("len(Stack()) = %d, want %d for the two unblocked creatures", got, want)
	}
	resolveStack(t, g)
	if got, want := len(g.Hand(0)), 3; got != want {
		t.Errorf("len(Hand(0)) = %d, want %d", got, want)
	}
}

func TestRule800_4a_AnAttackingCreatureThatIsntBlockedTriggersAsTheLastDefendingPlayerAwaitedConcedes(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: mosquito}, {Card: "Hill Giant"},
			{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}, {Card: "Grizzly Bears", Owner: 2, EnteredUnder: 2},
		},
	})
	mustReachDeclareAttackers(t, g)
	attackers := g.Permanents(0)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attackers[0], Defender: 1}, model.Attack{Attacker: attackers[1], Defender: 2})
	passAll(t, g)

	mustConcede(t, g, 2)

	if got, want := len(g.Stack()), 1; got != want {
		t.Fatalf("len(Stack()) = %d, want %d, for the Mosquito", got, want)
	}
	resolveStack(t, g)
	if got, want := g.PoisonCounters(1), 1; got != want {
		t.Errorf("PoisonCounters(1) = %d, want %d", got, want)
	}
}

func TestRule802_4_NothingTriggersAsADefendingPlayerConcedesWhileAnotherIsStillToDeclare(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: mosquito}, {Card: "Hill Giant"},
			{Card: "Giant Spider", Owner: 1, EnteredUnder: 1}, {Card: "Grizzly Bears", Owner: 2, EnteredUnder: 2},
		},
	})
	mustReachDeclareAttackers(t, g)
	attackers := g.Permanents(0)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attackers[0], Defender: 1}, model.Attack{Attacker: attackers[1], Defender: 2})
	passAll(t, g)

	mustConcede(t, g, 2)
	mustDeclareBlockers(t, g, 1)

	if got, want := len(g.Stack()), 1; got != want {
		t.Errorf("len(Stack()) = %d, want %d, the Mosquito's ability once", got, want)
	}
}

// mustAttackedGame is a game in which player 0's creatures, stated first, have attacked player 1, who has creatures of their own, up to the declare blockers step.
func mustAttackedGame(t *testing.T, attackers, blockers []string) (g *engine.Game, attacking, defending []model.ObjectID) {
	t.Helper()

	s := engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}}}
	for _, name := range attackers {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name})
	}
	for _, name := range blockers {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name, Owner: 1, EnteredUnder: 1})
	}
	g = mustStartAt(t, engine.Config{}, s)
	mustReachDeclareAttackers(t, g)
	attacking, defending = g.Permanents(0), g.Permanents(1)
	attacks := make([]model.Attack, len(attacking))
	for i, id := range attacking {
		attacks[i] = model.Attack{Attacker: id, Defender: 1}
	}
	mustDeclareAttackers(t, g, attacks...)
	passAll(t, g)
	return g, attacking, defending
}

func TestRule509_3e_ACreatureBlockedByTwoOrMoreTriggersOnceThatManyBlockIt(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		blocks []int // the attacker each blocker blocks
		want   []bool
	}{
		"one blocker":                      {blocks: []int{0}, want: []bool{false, false}},
		"two blockers":                     {blocks: []int{0, 0}, want: []bool{true, false}},
		"three blockers":                   {blocks: []int{0, 0, 0}, want: []bool{true, false}},
		"one blocker for each of two":      {blocks: []int{0, 1}, want: []bool{false, false}},
		"two blockers for each of the two": {blocks: []int{0, 1, 0, 1}, want: []bool{true, true}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g, attackers, blockers := mustAttackedGame(t, []string{"Grizzly Bears", seifer}, slices.Repeat([]string{"Hill Giant"}, len(tc.blocks)))
			passAll(t, g) // Seifer's goad has resolved, as it attacks a player too
			blocks := make([]model.Block, len(blockers))
			for i, id := range blockers {
				blocks[i] = model.Block{Blocker: id, Attacker: attackers[tc.blocks[i]]}
			}

			mustDeclareBlockers(t, g, 1, blocks...)
			resolveStack(t, g)

			got := []bool{hasDeathtouch(g, attackers[0]), hasDeathtouch(g, attackers[1])}
			if !slices.Equal(got, tc.want) {
				t.Errorf("deathtouch of the attackers = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRule508_1b_ACreatureAttackingAnOpponentIsNotOneAttackingTheirPlaneswalkerOrYou(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		defender     model.PlayerID
		planeswalker bool // whether the attack is on the defender's planeswalker
		want         bool
	}{
		"an opponent":                {defender: 1, want: true},
		"you":                        {defender: 2},
		"an opponent's planeswalker": {defender: 1, planeswalker: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 20}}}
			s.Battlefield = []engine.Permanent{
				{Card: "Grizzly Bears"},
				{Card: liliana, Owner: 1, EnteredUnder: 1, Counters: model.CountersOf(model.CounterKindLoyalty, 3)},
				{Card: "Hill Giant", Owner: tc.defender, EnteredUnder: tc.defender},
				{Card: "Hill Giant", Owner: tc.defender, EnteredUnder: tc.defender},
				{Card: seifer, Owner: 2, EnteredUnder: 2},
			}
			g := mustStartAt(t, engine.Config{}, s)
			mustReachDeclareAttackers(t, g)
			bears := g.Permanents(0)[0]
			attack := model.Attack{Attacker: bears, Defender: tc.defender}
			if tc.planeswalker {
				attack.Planeswalker = permanentNamed(g, 1, liliana)
			}
			mustDeclareAttackers(t, g, attack)
			passAll(t, g)
			var blocks []model.Block
			for _, id := range g.Permanents(tc.defender) {
				if g.Name(id) == "Hill Giant" {
					blocks = append(blocks, model.Block{Blocker: id, Attacker: bears})
				}
			}

			mustDeclareBlockers(t, g, tc.defender, blocks...)
			resolveStack(t, g)

			if got := hasDeathtouch(g, bears); got != tc.want {
				t.Errorf("deathtouch of the attacker = %v, want %v", got, tc.want)
			}
		})
	}
}

// hasDeathtouch reports whether the object has deathtouch.
func hasDeathtouch(g *engine.Game, id model.ObjectID) bool {
	o, ok := g.Object(id)
	return ok && o.Keywords.Has(model.KeywordDeathtouch)
}
