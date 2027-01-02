package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule702_9b_FlyingCanBeBlockedOnlyByFlyingOrReach checks 702.9b, 702.17b, 509.1b: a creature with flying can't be blocked except by creatures with flying and/or reach.
func TestRule702_9b_FlyingCanBeBlockedOnlyByFlyingOrReach(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name              string
		attacker, blocker string
		wantErr           error
	}{
		{name: "flyer_blocked_without_flying_or_reach", attacker: "Serra Angel", blocker: "Grizzly Bears", wantErr: engine.ErrCantBlock},
		{name: "flyer_blocked_with_reach", attacker: "Serra Angel", blocker: "Giant Spider"},
		{name: "flyer_blocked_with_flying", attacker: "Serra Angel", blocker: "Vampire Nighthawk"},
		{name: "flyer_blocks_nonflyer", attacker: "Grizzly Bears", blocker: "Vampire Nighthawk"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			attacker := engine.PutOntoBattlefield(g, 0, tc.attacker)
			blocker := engine.PutOntoBattlefield(g, 1, tc.blocker)
			engine.PutOntoBattlefield(g, 1, "Giant Spider") // so player 1 has a declaration to make (509.1b)
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
			passAll(t, g)

			blocks := []model.Block{{Blocker: blocker, Attacker: attacker}}
			if err := g.DeclareBlockers(1, blocks); !errors.Is(err, tc.wantErr) {
				t.Errorf("DeclareBlockers(1, %s blocking %s) error = %v, want %v", tc.blocker, tc.attacker, err, tc.wantErr)
			}
		})
	}
}

// TestRule702_20b_VigilanceAttacksWithoutTapping checks 702.20b, 508.1f: attacking doesn't cause a creature with vigilance to tap.
func TestRule702_20b_VigilanceAttacksWithoutTapping(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	angel := engine.PutOntoBattlefield(g, 0, "Serra Angel")
	mustReachDeclareAttackers(t, g)

	mustDeclareAttackers(t, g, model.Attack{Attacker: angel, Defender: 1})

	if tapped, ok := g.IsTapped(angel); tapped || !ok {
		t.Errorf("IsTapped(Serra Angel) after attacking = %t, %t, want false, true", tapped, ok)
	}
}

// TestRule704_5h_DeathtouchDamageDestroysTheCreature checks 704.5h, 702.2b: a creature dealt damage by a source with deathtouch since state-based actions were last checked is destroyed,
// however little damage that is.
func TestRule704_5h_DeathtouchDamageDestroysTheCreature(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	rats := engine.PutOntoBattlefield(g, 1, "Typhoid Rats")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: giant, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: rats, Attacker: giant})

	passAll(t, g) // combat damage: Typhoid Rats deal 1 damage to Hill Giant

	if got, want := names(g, g.Graveyard(0)), []string{"Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}

// TestRule702_2c_DeathtouchAssignsOneLethalDamageToEachBlocker checks 702.2c, 510.1c: any nonzero combat damage a source with deathtouch assigns to a creature counts as lethal,
// so the default assignment gives each blocker 1 and moves on: Vampire Nighthawk's 2 damage destroys both Giant Spiders blocking it.
func TestRule702_2c_DeathtouchAssignsOneLethalDamageToEachBlocker(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	nighthawk := engine.PutOntoBattlefield(g, 0, "Vampire Nighthawk")
	first, second := engine.PutOntoBattlefield(g, 1, "Giant Spider"), engine.PutOntoBattlefield(g, 1, "Giant Spider")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: nighthawk, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: first, Attacker: nighthawk}, model.Block{Blocker: second, Attacker: nighthawk})

	passAll(t, g) // combat damage

	if got, want := names(g, g.Graveyard(1)), []string{"Giant Spider", "Giant Spider"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
}

// TestRule702_15b_LifelinkGainsAsMuchLifeAsTheDamageDealt checks 702.15b, 120.3f: damage dealt by a source with lifelink makes its controller gain that much life,
// in addition to the damage's other results.
func TestRule702_15b_LifelinkGainsAsMuchLifeAsTheDamageDealt(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	nighthawk := engine.PutOntoBattlefield(g, 0, "Vampire Nighthawk")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: nighthawk, Defender: 1})

	mustPassUntil(t, g, 1, model.StepEndOfCombat)

	if got := g.Life(1); got != 38 {
		t.Errorf("Life(1) = %d, want 38", got)
	}
	if got := g.Life(0); got != 42 {
		t.Errorf("Life(0) = %d, want 42", got)
	}
}

// TestRule702_164c_ToxicGivesPoisonCountersWithCombatDamage checks 702.164c, 120.3g: combat damage dealt to a player by a creature with toxic gives them poison counters
// equal to its total toxic value, in addition to the damage's other results: Pestilent Syphoner (toxic 1) makes them lose 1 life and gives them 1 poison counter.
func TestRule702_164c_ToxicGivesPoisonCountersWithCombatDamage(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	syphoner := engine.PutOntoBattlefield(g, 0, "Pestilent Syphoner")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: syphoner, Defender: 1})

	mustPassUntil(t, g, 1, model.StepEndOfCombat)

	if got := g.Life(1); got != 39 {
		t.Errorf("Life(1) = %d, want 39", got)
	}
	if got := g.PoisonCounters(1); got != 1 {
		t.Errorf("PoisonCounters(1) = %d, want 1", got)
	}
}

// TestRule702_164c_ToxicGivesNoPoisonCountersWithDamageThatIsntCombatDamage checks 702.164c, 120.3g: Pestilent Syphoner (toxic 1), enchanted by Fire Whip, deals 1 damage to a player
// with the ability Fire Whip gives it, which isn't combat damage: they lose 1 life and get no poison counter.
func TestRule702_164c_ToxicGivesNoPoisonCountersWithDamageThatIsntCombatDamage(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	syphoner := engine.PutOntoBattlefield(g, 0, "Pestilent Syphoner")
	mustAttach(t, g, engine.PutOntoBattlefield(g, 0, "Fire Whip"), syphoner)

	if err := g.ActivateAbility(0, syphoner, 1, engine.CastChoices{Targets: oneEach(model.TargetPlayer(1))}); err != nil {
		t.Fatalf("ActivateAbility(0, Pestilent Syphoner, Fire Whip's ability) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := g.Life(1); got != 39 {
		t.Errorf("Life(1) = %d, want 39", got)
	}
	if got := g.PoisonCounters(1); got != 0 {
		t.Errorf("PoisonCounters(1) = %d, want 0", got)
	}
}

// TestRule702_10b_HasteLiftsSummoningSickness checks 702.10b, 302.6: a creature with haste can attack, and its {T} abilities can be activated,
// even if its controller hasn't controlled it continuously since their most recent turn began.
func TestRule702_10b_HasteLiftsSummoningSickness(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	def := healerWith(model.NewKeywordSet(model.KeywordHaste))
	healer, hasty := mustCastDef(t, g, def, model.ColorGreen), mustCastDef(t, g, def, model.ColorGreen)

	if err := g.ActivateAbility(0, healer, 0, engine.CastChoices{}); err != nil {
		t.Errorf("ActivateAbility(0, Test Healer with haste) on the turn it entered returned unexpected error: %v", err)
	}
	mustPassUntil(t, g, 1, model.StepDeclareAttackers)
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: hasty, Defender: 1}}); err != nil {
		t.Errorf("DeclareAttackers(0, Test Healer with haste attacking 1) on the turn it entered returned unexpected error: %v", err)
	}
}

// TestRule702_7b_FirstStrikeDealsDamageInAnExtraStepFirst checks 702.7b, 510.4: when an attacking or blocking creature has first strike, the combat damage step
// splits in two, players receiving priority after each: only creatures with first strike assign combat damage in the first, and the others in the second.
// So Youthful Knight (2/1, first strike) destroys the blocking Grizzly Bears before they deal damage, and a creature dealt lethal damage in the first step,
// removed from combat, deals none in the second (510.1d).
func TestRule702_7b_FirstStrikeDealsDamageInAnExtraStepFirst(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	knight := engine.PutOntoBattlefield(g, 0, "Youthful Knight")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: knight, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: bears, Attacker: knight})
	passAll(t, g) // declare blockers

	if got := g.Step(); got != model.StepCombatDamage {
		t.Fatalf("Step() after the first combat damage step began = %v, want %v", got, model.StepCombatDamage)
	}
	if got, want := names(g, g.Graveyard(1)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) after the first combat damage step = %q, want %q", got, want)
	}
	passAll(t, g) // first combat damage step
	if got := g.Step(); got != model.StepCombatDamage {
		t.Fatalf("Step() after the first combat damage step = %v, want a second %v", got, model.StepCombatDamage)
	}
	if got, ok := damageOn(g, 0, knight); !ok || got != 0 {
		t.Errorf("damageOn(0, Youthful Knight) as the second combat damage step begins = %d, %t, want 0, true", got, ok)
	}
	passAll(t, g) // second combat damage step
	if got := g.Step(); got != model.StepEndOfCombat {
		t.Errorf("Step() after the second combat damage step = %v, want %v", got, model.StepEndOfCombat)
	}
}

// TestRule510_4_DamageStepTellsTheTwoCombatDamageStepsApart checks 510.4: with a creature with first strike in combat, [engine.Game.DamageStep] reports
// the first combat damage step, then the second, so a player with priority can tell them apart; it reports none outside a combat damage step.
func TestRule510_4_DamageStepTellsTheTwoCombatDamageStepsApart(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	knight := engine.PutOntoBattlefield(g, 0, "Youthful Knight")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: knight, Defender: 1})
	if got := g.DamageStep(); got != model.DamageStepNone {
		t.Errorf("DamageStep() in the declare attackers step = %v, want %v", got, model.DamageStepNone)
	}

	mustPassUntil(t, g, 1, model.StepCombatDamage)
	if got := g.DamageStep(); got != model.DamageStepFirstStrike {
		t.Errorf("DamageStep() in the first combat damage step = %v, want %v", got, model.DamageStepFirstStrike)
	}
	passAll(t, g)
	if got := g.DamageStep(); got != model.DamageStepRegular {
		t.Errorf("DamageStep() in the second combat damage step = %v, want %v", got, model.DamageStepRegular)
	}
	passAll(t, g)
	if got := g.DamageStep(); got != model.DamageStepNone {
		t.Errorf("DamageStep() in the end of combat step = %v, want %v", got, model.DamageStepNone)
	}
}

// TestRule510_4_DamageStepIsRegularWithoutFirstStrike checks 510.4: with no creature with first strike or double strike in combat,
// the only combat damage step is the regular one.
func TestRule510_4_DamageStepIsRegularWithoutFirstStrike(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})

	mustPassUntil(t, g, 1, model.StepCombatDamage)
	if got := g.DamageStep(); got != model.DamageStepRegular {
		t.Errorf("DamageStep() in the combat damage step = %v, want %v", got, model.DamageStepRegular)
	}
}

// TestRule702_7b_FirstStrikeDealsNoDamageInTheSecondStep checks 702.7b, 510.4: a creature with first strike that assigned combat damage in the first combat damage step
// assigns none in the second, so an unblocked Youthful Knight deals its 2 damage once.
func TestRule702_7b_FirstStrikeDealsNoDamageInTheSecondStep(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	knight := engine.PutOntoBattlefield(g, 0, "Youthful Knight")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: knight, Defender: 1})

	mustPassUntil(t, g, 1, model.StepEndOfCombat)

	if got := g.Life(1); got != 38 {
		t.Errorf("Life(1) = %d, want 38", got)
	}
}

// TestRule702_4b_DoubleStrikeDealsDamageInBothSteps checks 702.4b, 510.4: a creature with double strike assigns combat damage in both combat damage steps,
// so an unblocked Fencing Ace (1/1) deals 1 damage twice, while a Grizzly Bears attacking beside it deals its damage once, in the second.
func TestRule702_4b_DoubleStrikeDealsDamageInBothSteps(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	ace, bears := engine.PutOntoBattlefield(g, 0, "Fencing Ace"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: ace, Defender: 1}, model.Attack{Attacker: bears, Defender: 1})
	mustPassUntil(t, g, 1, model.StepCombatDamage)

	if got := g.Life(1); got != 39 {
		t.Errorf("Life(1) after the first combat damage step = %d, want 39", got)
	}
	mustPassUntil(t, g, 1, model.StepEndOfCombat)
	if got := g.Life(1); got != 36 {
		t.Errorf("Life(1) after the second combat damage step = %d, want 36", got)
	}
}

// TestRule702_19b_TrampleAssignsTheExcessToThePlayer checks 702.19b, 510.1c: a blocked creature with trample assigns lethal damage to its blockers
// and the rest of its damage to the player it attacks, so Colossal Dreadmaw (6/6) blocked by Grizzly Bears (2/2) deals 2 to them and 4 to the player.
func TestRule702_19b_TrampleAssignsTheExcessToThePlayer(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	dreadmaw := engine.PutOntoBattlefield(g, 0, "Colossal Dreadmaw")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: dreadmaw, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: bears, Attacker: dreadmaw})

	passAll(t, g) // combat damage

	if got := g.Life(1); got != 36 {
		t.Errorf("Life(1) = %d, want 36", got)
	}
	if got, want := names(g, g.Graveyard(1)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
}

// TestRule702_19d_TrampleWithNoBlockerLeftAssignsAllToThePlayer checks 702.19d, 506.4: a creature with trample whose blockers have all left combat
// assigns all its combat damage to the player it attacks, while a blocked creature without trample assigns none (509.1h, 510.1c).
func TestRule702_19d_TrampleWithNoBlockerLeftAssignsAllToThePlayer(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	dreadmaw, giant := engine.PutOntoBattlefield(g, 0, "Colossal Dreadmaw"), engine.PutOntoBattlefield(g, 0, "Hill Giant")
	first, second := engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: dreadmaw, Defender: 1}, model.Attack{Attacker: giant, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: first, Attacker: dreadmaw}, model.Block{Blocker: second, Attacker: giant})
	engine.ExilePermanent(g, first)
	engine.ExilePermanent(g, second)

	passAll(t, g) // combat damage

	if got := g.Life(1); got != 34 {
		t.Errorf("Life(1) = %d, want 34", got)
	}
}

// TestRule702_19b_TrampleWithDeathtouchAssignsOneToEachBlocker checks 702.19b, 702.2c: for a creature with trample and deathtouch, 1 damage is lethal to each blocker,
// so a 3/3 blocked by two Grizzly Bears assigns 1 to each and tramples over for 1.
func TestRule702_19b_TrampleWithDeathtouchAssignsOneToEachBlocker(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	trampler := mustCastDef(t, g, model.Permanent(model.CopiableValues{
		Name: "Test Trampler", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}}, Types: model.NewTypeSet(model.CardTypeCreature),
		Keywords: model.NewKeywordSet(model.KeywordTrample, model.KeywordDeathtouch, model.KeywordHaste), Power: 3, Toughness: 3,
	}), model.ColorGreen)
	first, second := engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: trampler, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: first, Attacker: trampler}, model.Block{Blocker: second, Attacker: trampler})

	passAll(t, g) // combat damage

	if got := g.Life(1); got != 39 {
		t.Errorf("Life(1) = %d, want 39", got)
	}
	if got, want := names(g, g.Graveyard(1)), []string{"Grizzly Bears", "Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
}

// TestRule702_111b_MenaceCanBeBlockedOnlyByTwoOrMoreCreatures checks 702.111b, 509.1b: a creature with menace can't be blocked except by two or more creatures.
func TestRule702_111b_MenaceCanBeBlockedOnlyByTwoOrMoreCreatures(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		blockers int
		wantErr  error
	}{
		{name: "one_blocker", blockers: 1, wantErr: engine.ErrCantBlock},
		{name: "two_blockers", blockers: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			brute := engine.PutOntoBattlefield(g, 0, "Boggart Brute")
			var blocks []model.Block
			for range tc.blockers {
				blocks = append(blocks, model.Block{Blocker: engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), Attacker: brute})
			}
			engine.PutOntoBattlefield(g, 1, "Grizzly Bears") // so player 1 has a declaration to make (509.1b)
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: brute, Defender: 1})
			passAll(t, g)

			if err := g.DeclareBlockers(1, blocks); !errors.Is(err, tc.wantErr) {
				t.Errorf("DeclareBlockers(1, %d Grizzly Bears blocking Boggart Brute) error = %v, want %v", tc.blockers, err, tc.wantErr)
			}
		})
	}
}

// TestRule702_111b_MenaceCountsTheBlockersOfEachAttacker checks 702.111b, 509.1b: each creature with menace needs two blockers of its own, so with two of them attacking, two Grizzly Bears
// blocking one and a third the other don't make a legal declaration, and two blocking each do.
func TestRule702_111b_MenaceCountsTheBlockersOfEachAttacker(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		onSecondBrute int
		wantErr       error
	}{
		{name: "two_and_one", onSecondBrute: 1, wantErr: engine.ErrCantBlock},
		{name: "two_and_two", onSecondBrute: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			first, second := engine.PutOntoBattlefield(g, 0, "Boggart Brute"), engine.PutOntoBattlefield(g, 0, "Boggart Brute")
			var bears []model.ObjectID
			for range 4 {
				bears = append(bears, engine.PutOntoBattlefield(g, 1, "Grizzly Bears"))
			}
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: first, Defender: 1}, model.Attack{Attacker: second, Defender: 1})
			passAll(t, g)

			blocks := []model.Block{{Blocker: bears[0], Attacker: first}, {Blocker: bears[1], Attacker: first}}
			for i := range tc.onSecondBrute {
				blocks = append(blocks, model.Block{Blocker: bears[2+i], Attacker: second})
			}
			if err := g.DeclareBlockers(1, blocks); !errors.Is(err, tc.wantErr) {
				t.Errorf("DeclareBlockers(1, two Grizzly Bears blocking a Boggart Brute and %d the other) error = %v, want %v", tc.onSecondBrute, err, tc.wantErr)
			}
		})
	}
}

// TestRule702_111b_MenaceIsAboutTheCreatureThatHasIt checks 702.111b: a creature with menace is no restriction on the creatures it blocks, so Boggart Brute alone can block Grizzly Bears.
func TestRule702_111b_MenaceIsAboutTheCreatureThatHasIt(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	brute := engine.PutOntoBattlefield(g, 1, "Boggart Brute")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
	passAll(t, g)

	if err := g.DeclareBlockers(1, []model.Block{{Blocker: brute, Attacker: bears}}); err != nil {
		t.Errorf("DeclareBlockers(1, Boggart Brute blocking Grizzly Bears) returned unexpected error: %v", err)
	}
}

// TestRule702_9b_FlyingAndMenaceHoldWhileAStaticAbilityAppliesInALayer checks 702.9b, 702.111b, 113.3d, 613.1f: Glorious Anthem, whose static ability applies in a layer, doesn't take
// from Serra Angel its flying or from Boggart Brute its menace, and Galerider Sliver, whose static ability gives Slivers flying, gives it to itself: Grizzly Bears alone can't block them.
func TestRule702_9b_FlyingAndMenaceHoldWhileAStaticAbilityAppliesInALayer(t *testing.T) {
	t.Parallel()

	for _, attacker := range []string{"Serra Angel", "Boggart Brute", "Galerider Sliver"} {
		t.Run(attacker, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			attacking := engine.PutOntoBattlefield(g, 0, attacker)
			other := engine.PutOntoBattlefield(g, 0, "Grizzly Bears") // so player 1 has a declaration to make (509.1b)
			engine.PutOntoBattlefield(g, 0, "Glorious Anthem")
			blocker := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: attacking, Defender: 1}, model.Attack{Attacker: other, Defender: 1})
			passAll(t, g)

			if err := g.DeclareBlockers(1, []model.Block{{Blocker: blocker, Attacker: attacking}}); !errors.Is(err, engine.ErrCantBlock) {
				t.Errorf("DeclareBlockers(1, Grizzly Bears blocking %s) under Glorious Anthem error = %v, want %v", attacker, err, engine.ErrCantBlock)
			}
		})
	}
}

// TestRule509_1b_CreatureThatCantBeBlocked checks 509.1b: a creature whose static ability reads "[this] can't be blocked", such as Blighted Agent, can't be blocked,
// not even by a creature with flying or reach.
func TestRule509_1b_CreatureThatCantBeBlocked(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	agent, bears := engine.PutOntoBattlefield(g, 0, "Blighted Agent"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	spider := engine.PutOntoBattlefield(g, 1, "Giant Spider")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: agent, Defender: 1}, model.Attack{Attacker: bears, Defender: 1}) // so player 1 has a declaration to make (509.1b)
	passAll(t, g)

	blocks := []model.Block{{Blocker: spider, Attacker: agent}}
	if err := g.DeclareBlockers(1, blocks); !errors.Is(err, engine.ErrCantBlock) {
		t.Errorf("DeclareBlockers(1, Giant Spider blocking Blighted Agent) error = %v, want %v", err, engine.ErrCantBlock)
	}
}

// TestRule509_1b_CreatureThatCantBlock checks 509.1a, 509.1b: a creature whose static ability reads "[this] can't block", such as Skrelv, Defector Mite, isn't declared as a blocker.
func TestRule509_1b_CreatureThatCantBlock(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	skrelv := engine.PutOntoBattlefield(g, 1, "Skrelv, Defector Mite")
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears") // so player 1 has a declaration to make
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
	passAll(t, g)

	blocks := []model.Block{{Blocker: skrelv, Attacker: bears}}
	if err := g.DeclareBlockers(1, blocks); !errors.Is(err, engine.ErrCantBlock) {
		t.Errorf("DeclareBlockers(1, Skrelv blocking Grizzly Bears) error = %v, want %v", err, engine.ErrCantBlock)
	}
}

// TestRule702_11b_HexproofCantBeTargetedByOpponents checks 702.11b, 115.1, 601.2c: a permanent with hexproof can't be the target of spells or abilities its controller's opponents control,
// but its controller can target it.
func TestRule702_11b_HexproofCantBeTargetedByOpponents(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		controller model.PlayerID
		wantErr    error
	}{
		{name: "opponents_spell", controller: 1, wantErr: engine.ErrIllegalTarget},
		{name: "controllers_spell", controller: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			scout := engine.PutOntoBattlefield(g, tc.controller, "Gladecover Scout")
			id := engine.PutInHand(g, 0, "Swords to Plowshares")[0]
			engine.AddMana(g, 0, model.ColorWhite)

			if err := g.CastSpell(0, id, engine.CastChoices{Targets: oneEach(model.TargetObject(scout))}); !errors.Is(err, tc.wantErr) {
				t.Errorf("CastSpell(0, Swords to Plowshares, Gladecover Scout of player %d) error = %v, want %v", tc.controller, err, tc.wantErr)
			}
		})
	}
}

// TestRule702_18a_ShroudCantBeTargeted checks 702.18a, 115.1, 601.2c: a permanent with shroud can't be the target of spells or abilities, not even its controller's.
func TestRule702_18a_ShroudCantBeTargeted(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	swallower := engine.PutOntoBattlefield(g, 0, "Simic Sky Swallower")
	id := engine.PutInHand(g, 0, "Swords to Plowshares")[0]
	engine.AddMana(g, 0, model.ColorWhite)

	if err := g.CastSpell(0, id, engine.CastChoices{Targets: oneEach(model.TargetObject(swallower))}); !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("CastSpell(0, Swords to Plowshares, its own Simic Sky Swallower) error = %v, want %v", err, engine.ErrIllegalTarget)
	}
}

// TestRule702_12b_IndestructibleIsntDestroyedByDamage checks 702.12b, 704.5g, 704.5h: a permanent with indestructible isn't destroyed by lethal damage,
// nor by damage from a source with deathtouch, so Darksteel Myr (0/1) survives blocking Grizzly Bears or Typhoid Rats.
func TestRule702_12b_IndestructibleIsntDestroyedByDamage(t *testing.T) {
	t.Parallel()

	for _, attacker := range []string{"Grizzly Bears", "Typhoid Rats"} {
		t.Run(attacker, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			id := engine.PutOntoBattlefield(g, 0, attacker)
			myr := engine.PutOntoBattlefield(g, 1, "Darksteel Myr")
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: id, Defender: 1})
			passAll(t, g)
			mustDeclareBlockers(t, g, 1, model.Block{Blocker: myr, Attacker: id})

			passAll(t, g) // combat damage

			if !controls(g, 1, myr) {
				t.Errorf("Permanents(1) names after %s dealt damage to Darksteel Myr = %q, want Darksteel Myr", attacker, permanentNames(g, 1))
			}
		})
	}
}

// TestRule702_12b_IndestructibleIsntDestroyedByAnEffect checks 702.12b, 701.8a: a permanent with indestructible isn't destroyed by an effect that destroys it,
// so Assassin's Trophy leaves Darksteel Myr on the battlefield, its controller still searching for a basic land.
func TestRule702_12b_IndestructibleIsntDestroyedByAnEffect(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	myr := engine.PutOntoBattlefield(g, 1, "Darksteel Myr")

	mustCastWith(t, g, 0, "Assassin's Trophy", engine.CastChoices{Targets: oneEach(model.TargetObject(myr))}, model.ColorBlack, model.ColorGreen)
	passAll(t, g)

	if got, want := permanentNames(g, 1), []string{"Darksteel Myr", "Island"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(1) names = %q, want %q", got, want)
	}
}

// TestRule510_4_TriggersBetweenTheTwoCombatDamageSteps checks 510.4, 603.3: an ability triggered by combat damage in the first combat damage step goes on the stack
// as players receive priority in that step, before the second one, so it resolves before the creatures without first strike deal their damage.
func TestRule510_4_TriggersBetweenTheTwoCombatDamageSteps(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	striker := mustCastDef(t, g, model.Permanent(model.CopiableValues{
		Name: "Test Striker", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}}, Types: model.NewTypeSet(model.CardTypeCreature),
		Keywords: model.NewKeywordSet(model.KeywordFirstStrike, model.KeywordHaste), Power: 1, Toughness: 1,
		Abilities: []model.Ability{
			model.Whenever(model.DealCombatDamage(model.This(), model.APlayer()), model.Do(func(ctx model.Ctx) { ctx.LoseLife(1, ctx.Opponents()...) })),
		},
	}), model.ColorGreen)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: striker, Defender: 1}, model.Attack{Attacker: bears, Defender: 1})
	mustPassUntil(t, g, 1, model.StepCombatDamage)

	if got, want := names(g, g.Stack()), []string{"Test Striker"}; !slices.Equal(got, want) {
		t.Fatalf("Stack() in the first combat damage step = %q, want %q", got, want)
	}
	passAll(t, g) // the ability resolves
	if got := g.Life(1); got != 38 {
		t.Errorf("Life(1) before the second combat damage step = %d, want 38", got)
	}
}

// TestRule704_5h_DeathtouchDamageCountsOnlyAtTheNextCheck checks 704.5h, 702.12b: player 0's Darksteel Myr, 1/2 under their Glorious Anthem, takes 1 damage from a Typhoid Rats
// and is indestructible as state-based actions are checked. Turn to Frog then takes indestructible from it; no deathtouch damage was dealt to it since, and 1 damage isn't
// lethal for a 2/2, so it stays.
func TestRule704_5h_DeathtouchDamageCountsOnlyAtTheNextCheck(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Glorious Anthem")
	myr := engine.PutOntoBattlefield(g, 0, "Darksteel Myr")
	rats := engine.PutOntoBattlefield(g, 1, "Typhoid Rats")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: myr, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: rats, Attacker: myr})
	mustDealCombatDamage(t, g)

	mustCastWith(t, g, 0, "Turn to Frog", engine.CastChoices{Targets: oneEach(model.TargetObject(myr))}, model.ColorBlue, model.ColorColorless)
	mustResolveStack(t, g)

	if !controls(g, 0, myr) {
		t.Errorf("Permanents(0) = %q, want the Darksteel Myr: its deathtouch damage was checked before it lost indestructible", permanentNames(g, 0))
	}
}
