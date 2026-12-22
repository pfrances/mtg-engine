package engine_test

// Prevention shields: "Prevent the next 3 damage that would be dealt to any target this turn" (615.7).

import (
	"reflect"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const shieldText = "Prevent the next 3 damage that would be dealt to it this turn."

// castShieldmatesBlessing has player 0 cast Shieldmate's Blessing at the target and lets it resolve.
func castShieldmatesBlessing(t *testing.T, g *engine.Game, target engine.Target) {
	t.Helper()

	mustCastWith(t, g, 0, "Shieldmate's Blessing", engine.CastChoices{Targets: oneEach(target)}, W)
	resolveStack(t, g)
}

// TestRule615_7_TheShieldPreventsTheNextThreeDamageThenIsUsedUp checks 615.7, 615.3: player 0 casts Shieldmate's Blessing at player 1's Hill Giant (3/3),
// then Scorching Dragonfire at it, whose 3 damage the shield prevents, using it up; a second Scorching Dragonfire deals its 3 damage, and the Giant is exiled as it dies.
func TestRule615_7_TheShieldPreventsTheNextThreeDamageThenIsUsedUp(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	castShieldmatesBlessing(t, g, engine.TargetObject(giant))

	scorch(t, g, giant)
	if got := g.Damage(giant); !controls(g, 1, giant) || got != 0 {
		t.Fatalf("Hill Giant on the battlefield = %v with %d damage, want there with none: the shield prevents the 3 damage", controls(g, 1, giant), got)
	}
	scorch(t, g, giant)

	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Hill Giant"}) {
		t.Errorf("Exile() = %q, want the Hill Giant, dealt the second 3 damage once the shield was used up", got)
	}
}

// TestRule615_7_TheShieldPreventsOnlyTheDamageDealtToItsTarget checks 615.7, 611.2c: player 0 casts Shieldmate's Blessing at themselves, then Scorching Dragonfire at their own
// Giant Spider (2/4), which is dealt the 3 damage; player 1 taps Ancient Tomb, and loses 2 life. Then player 0 taps theirs: the shield, still whole, prevents the 2 damage.
func TestRule615_7_TheShieldPreventsOnlyTheDamageDealtToItsTarget(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	spider := engine.PutOntoBattlefield(g, 0, "Giant Spider")
	tombs := [2]engine.ObjectID{engine.PutOntoBattlefield(g, 0, "Ancient Tomb"), engine.PutOntoBattlefield(g, 1, "Ancient Tomb")}
	castShieldmatesBlessing(t, g, engine.TargetPlayer(0))
	lives := [2]int{g.Life(0), g.Life(1)}

	scorch(t, g, spider)
	mustPassToPlayer(t, g, 1)
	if err := g.TapForMana(1, tombs[1], engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(1, Ancient Tomb) returned unexpected error: %v", err)
	}
	mustPassToPlayer(t, g, 0)
	if err := g.TapForMana(0, tombs[0], engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(0, Ancient Tomb) returned unexpected error: %v", err)
	}

	if got := g.Damage(spider); got != 3 {
		t.Errorf("Damage(Giant Spider) = %d, want 3: the shield is around player 0, not their creatures", got)
	}
	if got, want := [2]int{g.Life(0), g.Life(1)}, [2]int{lives[0], lives[1] - 2}; got != want {
		t.Errorf("Life(0), Life(1) = %v, want %v: player 1's damage dealt, player 0's prevented", got, want)
	}
}

// TestRule615_7_TheShieldCountsOnlyTheDamageDealtAtOnce checks 615.7, 510.2: on player 1's turn, player 0 casts Shieldmate's Blessing at themselves; player 1 then
// attacks them with Grizzly Bears (2) and Hill Giant (3), whose damage is dealt at once. The shield prevents 3 of the 5, whatever the number of sources: player 0 loses 2 life.
func TestRule615_7_TheShieldCountsOnlyTheDamageDealtAtOnce(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, engine.TargetPlayer(0))
	life := g.Life(0)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 0}, engine.Attack{Attacker: giant, Defender: 0})
	mustPassUntil(t, g, 2, engine.StepEndOfCombat)

	if got, want := g.Life(0), life-2; got != want {
		t.Errorf("Life(0) = %d, want %d: 3 of the 5 damage prevented", got, want)
	}
}

// preventingDamage returns a chooser that records the choices of which damage a shield prevents, and has each prevent, from the damage of the option of each index,
// the amount of the same index among amounts; with no amounts, it makes the default choice.
func preventingDamage(asked *[]engine.Choice, amounts ...int) engine.Chooser {
	return picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action != model.ActionPreventDamage {
			return nil
		}
		*asked = append(*asked, c)
		var chosen []int
		for i, n := range amounts {
			chosen = append(chosen, slices.Repeat([]int{i}, n)...)
		}
		return chosen
	}}
}

// shieldedGiantBlockedByRatsAndAGiant has player 0 cast Shieldmate's Blessing at their Hill Giant, which attacks player 1, who blocks it with Typhoid Rats (1, deathtouch)
// and a Hill Giant (3), and returns the game once combat damage is dealt, with the Giant of player 0: it is dealt 4 at once, more than the shield prevents.
func shieldedGiantBlockedByRatsAndAGiant(t *testing.T, chooser engine.Chooser) (*engine.Game, engine.ObjectID) {
	t.Helper()

	g := newThreePlayerGame(t, chooser)
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	rats := engine.PutOntoBattlefield(g, 1, "Typhoid Rats")
	blocker := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	castShieldmatesBlessing(t, g, engine.TargetObject(giant))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: giant, Defender: 1})
	passAll(g)
	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: rats, Attacker: giant}, engine.Block{Blocker: blocker, Attacker: giant})
	mustPassUntil(t, g, 1, engine.StepEndOfCombat)
	return g, giant
}

// shieldedPlayerAttackedByBears has player 0 cast Shieldmate's Blessing at themselves on player 1's turn, and player 1 attack them with Grizzly Bears (2)
// and the other creature (2 or less), declared in that order. It returns the game once combat damage is dealt.
func shieldedPlayerAttackedByBears(t *testing.T, chooser engine.Chooser, other string) *engine.Game {
	t.Helper()

	g := newThreePlayerGame(t, chooser)
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	second := engine.PutOntoBattlefield(g, 1, other)
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, engine.TargetPlayer(0))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 0}, engine.Attack{Attacker: second, Defender: 0})
	mustPassUntil(t, g, 2, engine.StepEndOfCombat)
	return g
}

// TestRule615_7_TheShieldedControllerChoosesWhichDamageTheShieldPrevents checks 615.7, 616.1, 702.2b: player 0's Hill Giant, shielded for 3, is blocked by Typhoid Rats
// (1 damage, deathtouch) and a Hill Giant (3 damage), which would deal it 4 at once. Player 0 chooses which damage the shield prevents: the Rats' 1 and 2 of the Giant's
// leaves 1 damage, which the Giant survives; the Giant's 3 leaves the Rats' deathtouch damage, which destroys it.
func TestRule615_7_TheShieldedControllerChoosesWhichDamageTheShieldPrevents(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		amounts []int // the Rats', then the Giant's
		lives   bool
	}{
		{name: "the_rats_and_part_of_the_giants", amounts: []int{1, 2}, lives: true},
		{name: "all_the_giants", amounts: []int{0, 3}, lives: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var asked []engine.Choice
			g, giant := shieldedGiantBlockedByRatsAndAGiant(t, preventingDamage(&asked, tt.amounts...))

			if len(asked) != 1 || asked[0].Player != 0 || asked[0].Object != giant || asked[0].Least != 3 || asked[0].Most != 3 || !asked[0].MoreThanOnce {
				t.Fatalf("choices asked = %+v, want one for player 0 about their Giant, of 3 damage, an option chosen more than once", asked)
			}
			if got := []int{asked[0].Options[0].Number, asked[0].Options[1].Number}; !slices.Equal(got, []int{1, 3}) {
				t.Errorf("amounts of the options = %v, want [1 3]: the Rats' damage, the Giant's", got)
			}
			if got := controls(g, 0, giant); got != tt.lives {
				t.Errorf("Hill Giant on the battlefield = %v, want %v", got, tt.lives)
			}
			if got := g.Damage(giant); tt.lives && got != 1 {
				t.Errorf("Damage(Hill Giant) = %d, want 1", got)
			}
		})
	}
}

// TestRule615_7_TheShieldedPlayerChoosesWhichDamageTheShieldPrevents checks 615.7, 702.15b: player 0, shielded for 3, is attacked by Grizzly Bears (2) and Vampire Nighthawk
// (2, lifelink), which would deal 4 at once. Without a choice, the shield prevents the Bears' damage and 1 of the Nighthawk's, which gains player 1 1 life; player 0
// choosing to prevent the Nighthawk's damage and 1 of the Bears' denies it.
func TestRule615_7_TheShieldedPlayerChoosesWhichDamageTheShieldPrevents(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		amounts []int // the Bears', then the Nighthawk's
		gained  int
	}{
		{name: "default", gained: 1},
		{name: "the_nighthawks", amounts: []int{1, 2}, gained: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var asked []engine.Choice
			g := shieldedPlayerAttackedByBears(t, preventingDamage(&asked, tt.amounts...), "Vampire Nighthawk")

			if len(asked) != 1 || asked[0].Player != 0 || asked[0].Object != 0 {
				t.Fatalf("choices asked = %+v, want one for player 0 about themself", asked)
			}
			if got, want := [2]int{g.Life(0), g.Life(1)}, [2]int{40 - 1, 40 + tt.gained}; got != want {
				t.Errorf("Life(0), Life(1) = %v, want %v", got, want)
			}
		})
	}
}

// TestRule615_7_NoChoiceIsAskedWhenTheShieldCoversTheDamage checks 615.7: a shield of 3 asks nothing for 2 damage and 1 dealt at once, which it prevents whole.
func TestRule615_7_NoChoiceIsAskedWhenTheShieldCoversTheDamage(t *testing.T) {
	t.Parallel()

	var asked []engine.Choice
	g := shieldedPlayerAttackedByBears(t, preventingDamage(&asked), "Typhoid Rats")

	if got := g.Life(0); len(asked) != 0 || got != 40 {
		t.Errorf("choices asked = %+v, Life(0) = %d, want none and 40: the shield prevents the 3 damage", asked, got)
	}
}

// TestRule615_7_NoChoiceIsAskedForTheDamageOfOneSource checks 615.7: the damage of one source dealt at once, exceeding the shield, leaves nothing to choose between:
// player 1's Twinflame Tyrant deals player 0 6 damage, of which the shield prevents 3.
func TestRule615_7_NoChoiceIsAskedForTheDamageOfOneSource(t *testing.T) {
	t.Parallel()

	var asked []engine.Choice
	g := newThreePlayerGame(t, preventingDamage(&asked))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	tyrant := engine.PutOntoBattlefield(g, 1, "Twinflame Tyrant")
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, engine.TargetPlayer(0))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: tyrant, Defender: 0})
	mustPassUntil(t, g, 2, engine.StepEndOfCombat)

	if got := g.Life(0); len(asked) != 0 || got != 37 {
		t.Errorf("choices asked = %+v, Life(0) = %d, want none and 37", asked, got)
	}
}

// TestRule101_4_TheShieldedPlayersChooseWhichDamageTheirShieldsPreventInAPNAPOrder checks 101.4, 615.7: on player 1's turn, player 0 casts Shieldmate's Blessing at
// themselves, then at player 2, and player 1 attacks each with two creatures that deal 4 at once. The players choose in APNAP order, player 2 before player 0,
// whatever the order of the shields.
func TestRule101_4_TheShieldedPlayersChooseWhichDamageTheirShieldsPreventInAPNAPOrder(t *testing.T) {
	t.Parallel()

	var asked []engine.Choice
	g := newThreePlayerGame(t, preventingDamage(&asked))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	nighthawk := engine.PutOntoBattlefield(g, 1, "Vampire Nighthawk")
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	rats := engine.PutOntoBattlefield(g, 1, "Typhoid Rats")
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, engine.TargetPlayer(0))
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, engine.TargetPlayer(2))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 0}, engine.Attack{Attacker: nighthawk, Defender: 0},
		engine.Attack{Attacker: giant, Defender: 2}, engine.Attack{Attacker: rats, Defender: 2})
	mustPassUntil(t, g, 2, engine.StepEndOfCombat)

	var got []engine.PlayerID
	for _, c := range asked {
		got = append(got, c.Player)
	}
	if want := []engine.PlayerID{2, 0}; !slices.Equal(got, want) {
		t.Errorf("players asked which damage the shield prevents = %v, want %v", got, want)
	}
}

// TestRule101_4_TheActivePlayerChoosesFirstWhatTheirShieldPrevents checks 101.4, 615.7: on player 1's turn, player 0 casts Shieldmate's Blessing at themselves, then at player 1's
// Hill Giant, which attacks them and is blocked by two Grizzly Bears as two more creatures deal damage to player 0. Player 1, the active player, chooses first,
// though their shield is the newer one.
func TestRule101_4_TheActivePlayerChoosesFirstWhatTheirShieldPrevents(t *testing.T) {
	t.Parallel()

	var asked []engine.Choice
	g := newThreePlayerGame(t, preventingDamage(&asked))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	left := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	right := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	nighthawk := engine.PutOntoBattlefield(g, 1, "Vampire Nighthawk")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustPassUntil(t, g, 5, engine.StepPrecombatMain) // no longer summoning sick
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, engine.TargetPlayer(0))
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, engine.TargetObject(giant))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: giant, Defender: 0}, engine.Attack{Attacker: nighthawk, Defender: 0}, engine.Attack{Attacker: bears, Defender: 0})
	passAll(g)
	mustDeclareBlockers(t, g, 0, engine.Block{Blocker: left, Attacker: giant}, engine.Block{Blocker: right, Attacker: giant})
	mustPassUntil(t, g, 5, engine.StepEndOfCombat)

	var got []engine.PlayerID
	for _, c := range asked {
		got = append(got, c.Player)
	}
	if want := []engine.PlayerID{1, 0}; !slices.Equal(got, want) {
		t.Errorf("players asked which damage the shield prevents = %v, want %v", got, want)
	}
}

// TestRule615_7_AnAnswerPreventingMoreThanADamageFallsBackToTheDefault checks 615.7: the Rats' 1 damage can't be prevented 3 times, so the answer is illegal and
// the default one is made, the Rats' 1 and 2 of the Giant's: the Giant is dealt 1 damage and survives.
func TestRule615_7_AnAnswerPreventingMoreThanADamageFallsBackToTheDefault(t *testing.T) {
	t.Parallel()

	var asked []engine.Choice
	g, giant := shieldedGiantBlockedByRatsAndAGiant(t, preventingDamage(&asked, 3))

	if got := g.Damage(giant); !controls(g, 0, giant) || got != 1 {
		t.Errorf("Hill Giant on the battlefield = %v with %d damage, want there with 1", controls(g, 0, giant), got)
	}
}

// TestRule616_1e_ThePlayerOrdersTheShieldAndTheDoubling checks 616.1, 616.1e, 615.7, 616.1f: on player 1's turn, player 0 casts Shieldmate's Blessing at themselves,
// and player 1's Twinflame Tyrant (3/5) attacks them. Player 0 chooses the order of the two effects: the shield first prevents the 3 damage, and there is nothing to double;
// the doubling first makes it 6, of which the shield prevents 3.
func TestRule616_1e_ThePlayerOrdersTheShieldAndTheDoubling(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		first string
		lost  int
	}{
		{name: "shield_first", first: shieldText, lost: 0},
		{name: "doubling_first", first: doubleText, lost: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var asked []engine.PlayerID
			var offered [][]string
			g := newThreePlayerGame(t, replacementChoices(&asked, &offered, func(texts []string) int { return slices.Index(texts, tt.first) }))
			mustPassUntil(t, g, 1, engine.StepPrecombatMain)
			tyrant := engine.PutOntoBattlefield(g, 1, "Twinflame Tyrant")
			mustPassUntil(t, g, 2, engine.StepPrecombatMain)
			mustPassToPlayer(t, g, 0)
			castShieldmatesBlessing(t, g, engine.TargetPlayer(0))
			life := g.Life(0)
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, engine.Attack{Attacker: tyrant, Defender: 0})
			mustPassUntil(t, g, 2, engine.StepEndOfCombat)

			if want := []engine.PlayerID{0}; !slices.Equal(asked, want) {
				t.Errorf("players asked which effect applies first = %v, want %v", asked, want)
			}
			if got, want := g.Life(0), life-tt.lost; got != want {
				t.Errorf("Life(0) = %d, want %d", got, want)
			}
		})
	}
}

// TestRule615_3_AShieldUsedUpByDamageDealtAtOnceNoLongerApplies checks 615.3, 615.7, 616.1: on player 1's turn, player 0 casts Shieldmate's Blessing at themselves,
// and player 1 attacks them with Hill Giant, then Twinflame Tyrant (3 power each). The two effects apply to each damage. Player 0 orders them for both, the shield first,
// before the shield applies. It then prevents the Giant's 3 damage, as the choice defaults, and is used up: only the doubling applies to the Tyrant's, which is dealt as 6.
func TestRule615_3_AShieldUsedUpByDamageDealtAtOnceNoLongerApplies(t *testing.T) {
	t.Parallel()

	var asked []engine.PlayerID
	var offered [][]string
	g := newThreePlayerGame(t, replacementChoices(&asked, &offered, func(texts []string) int { return slices.Index(texts, shieldText) }))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	tyrant := engine.PutOntoBattlefield(g, 1, "Twinflame Tyrant")
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, engine.TargetPlayer(0))
	life := g.Life(0)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: giant, Defender: 0}, engine.Attack{Attacker: tyrant, Defender: 0})
	mustPassUntil(t, g, 2, engine.StepEndOfCombat)

	if want := [][]string{{doubleText, shieldText}, {doubleText, shieldText}}; !reflect.DeepEqual(offered, want) {
		t.Errorf("effects offered to order = %q, want %q: one choice for each damage, the shield not yet used", offered, want)
	}
	if got, want := g.Life(0), life-6; got != want {
		t.Errorf("Life(0) = %d, want %d: the Giant's damage prevented, the Tyrant's doubled", got, want)
	}
}

// TestRule615_7_TheShieldPreventsOfEachDamageWhatItIsAsTheShieldApplies checks 615.7, 616.1, 616.1f: player 0, shielded for 3, is attacked by Grizzly Bears (2) and Vampire
// Nighthawk (2, lifelink) under Twinflame Tyrant, and orders the two effects for each damage. Which damage the shield prevents is chosen once they have, of the damage as it is
// as the shield applies to it: doubled where the doubling was ordered first, so that all 3 can be of the Nighthawk's 4, and as proposed where the shield was.
func TestRule615_7_TheShieldPreventsOfEachDamageWhatItIsAsTheShieldApplies(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		shieldFirst  []int // the orderings, by the order asked, that put the shield first
		amounts      []int // the Bears', then the Nighthawk's
		offered      []int
		lost, gained int
	}{
		{name: "both_doubled_first", amounts: []int{0, 3}, offered: []int{4, 4}, lost: 5, gained: 1},
		{name: "the_shield_first_on_the_bears", shieldFirst: []int{0}, amounts: []int{0, 3}, offered: []int{2, 4}, lost: 5, gained: 1},
		{name: "default", offered: []int{4, 4}, lost: 5, gained: 4},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var asked []engine.Choice
			g := shieldedPlayerAttackedUnderATyrant(t, orderingThenPreventing(&asked, doubleText, tc.shieldFirst, tc.amounts), "Grizzly Bears", "Vampire Nighthawk")

			if got, want := offeredAmounts(asked), [][]int{tc.offered}; !reflect.DeepEqual(got, want) {
				t.Errorf("amounts offered to the shield = %v, want %v", got, want)
			}
			if got, want := [2]int{g.Life(0), g.Life(1)}, [2]int{40 - tc.lost, 40 + tc.gained}; got != want {
				t.Errorf("Life(0), Life(1) = %v, want %v", got, want)
			}
		})
	}
}

// TestRule615_7_TheShieldIsSplitOnceAmongAllTheDamageWaitingForIt checks 615.7: player 0, shielded for 3, is attacked by Typhoid Rats (1), Grizzly Bears (2) and
// Vampire Nighthawk (2), and has the shield prevent the Rats' 1 and the Bears' 2, none of the Nighthawk's: they are asked once, and that is what it prevents of each.
func TestRule615_7_TheShieldIsSplitOnceAmongAllTheDamageWaitingForIt(t *testing.T) {
	t.Parallel()

	var asked []engine.Choice
	g := newThreePlayerGame(t, orderingThenPreventing(&asked, doubleText, nil, []int{1, 2, 0}))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	var attacks []engine.Attack
	var sources []engine.ObjectID
	for _, name := range []string{"Typhoid Rats", "Grizzly Bears", "Vampire Nighthawk"} {
		attacks = append(attacks, engine.Attack{Attacker: engine.PutOntoBattlefield(g, 1, name), Defender: 0})
	}
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, engine.TargetPlayer(0))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, attacks...)
	mustPassUntil(t, g, 2, engine.StepEndOfCombat)

	for _, a := range attacks {
		sources = append(sources, a.Attacker)
	}
	if len(asked) > 0 {
		var offered []engine.ObjectID
		for _, o := range asked[0].Options {
			offered = append(offered, o.Object)
		}
		if !slices.Equal(offered, sources) {
			t.Errorf("sources offered to the shield = %v, want %v", offered, sources)
		}
	}
	if got, want := offeredAmounts(asked), [][]int{{1, 2, 2}}; !reflect.DeepEqual(got, want) {
		t.Errorf("amounts offered to the shield = %v, want %v", got, want)
	}
	if got, want := [2]int{g.Life(0), g.Life(1)}, [2]int{40 - 2, 42}; got != want {
		t.Errorf("Life(0), Life(1) = %v, want %v: the Nighthawk's damage dealt, the others' prevented", got, want)
	}
}

// TestRule615_7_TheSplitBindsSoASecondShieldIsNotKept checks 615.7: player 0, shielded twice for 3, is attacked by Grizzly Bears (2) and Hill Giant (3),
// and has the first shield prevent the Giant's 3. That binds, so the second shield has only the Bears' damage to apply to, and prevents it: player 0 is asked once.
func TestRule615_7_TheSplitBindsSoASecondShieldIsNotKept(t *testing.T) {
	t.Parallel()

	var asked []engine.Choice
	g := newThreePlayerGame(t, preventingDamage(&asked, 0, 3))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, engine.TargetPlayer(0))
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, engine.TargetPlayer(0))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 0}, engine.Attack{Attacker: giant, Defender: 0})
	mustPassUntil(t, g, 2, engine.StepEndOfCombat)

	if got := g.Life(0); len(asked) != 1 || got != 40 {
		t.Errorf("choices asked = %d, Life(0) = %d, want 1 and 40: the two shields prevent all 5 damage", len(asked), got)
	}
}

// TestRule615_7_TheSplitOfAShieldLeavesTheDamageWaitingForAnotherShield checks 615.7, 616.1: player 0, shielded twice for 3, is attacked by Grizzly Bears (2) and Hill
// Giant (3), and applies the first shield first to the Bears' damage and the second first to the Giant's. The first shield's split, 2 and 1, is of the Bears' damage and
// of the Giant's, which waits for the second shield: that one then prevents all 3 of the Giant's.
func TestRule615_7_TheSplitOfAShieldLeavesTheDamageWaitingForAnotherShield(t *testing.T) {
	t.Parallel()

	var asked []engine.Choice
	var ordered int
	prevent := preventingDamage(&asked, 2, 1)
	g := newThreePlayerGame(t, picker{pick: func(g *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action == model.ActionApplyReplacement {
			ordered++
			return []int{min(ordered-1, len(c.Options)-1)}
		}
		chosen, _ := prevent.Choose(g, c)
		return chosen
	}})
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, engine.TargetPlayer(0))
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, engine.TargetPlayer(0))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 0}, engine.Attack{Attacker: giant, Defender: 0})
	mustPassUntil(t, g, 2, engine.StepEndOfCombat)

	if got, want := offeredAmounts(asked), [][]int{{2, 3}}; !reflect.DeepEqual(got, want) {
		t.Errorf("amounts offered to the shields = %v, want %v", got, want)
	}
	if got := g.Life(0); got != 40 {
		t.Errorf("Life(0) = %d, want 40", got)
	}
}

// TestRule615_6_DamageAlreadyPreventedIsNotOfferedToTheShield checks 615.6, 615.7: player 0, shielded for 3 and under Eerie Interference, is attacked by Grizzly Bears (2),
// Hill Giant (3) and Vampire Nighthawk (2), and applies Eerie Interference first to the Giant's damage, which then never happens: the shield's choice is of the two left.
func TestRule615_6_DamageAlreadyPreventedIsNotOfferedToTheShield(t *testing.T) {
	t.Parallel()

	var asked []engine.Choice
	g := newThreePlayerGame(t, orderingThenPreventing(&asked, eerieText, []int{0, 2}))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	var attacks []engine.Attack
	for _, name := range []string{"Grizzly Bears", "Hill Giant", "Vampire Nighthawk"} {
		attacks = append(attacks, engine.Attack{Attacker: engine.PutOntoBattlefield(g, 1, name), Defender: 0})
	}
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, engine.TargetPlayer(0))
	mustPassToPlayer(t, g, 0)
	castEerieInterference(t, g, 0)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, attacks...)
	mustPassUntil(t, g, 2, engine.StepEndOfCombat)

	if got, want := offeredAmounts(asked), [][]int{{2, 2}}; !reflect.DeepEqual(got, want) {
		t.Errorf("amounts offered to the shield = %v, want %v", got, want)
	}
}

// TestRule101_4_TheActivePlayersShieldAppliesBeforeAnotherPlayerOrdersEffects checks 101.4, 615.7, 616.1: on player 1's turn, player 1's Hill Giant, shielded, attacks
// player 0, shielded too, with two more creatures under Twinflame Tyrant, and is blocked by two Grizzly Bears. Player 1, the active player, chooses which damage their shield
// prevents before player 0 orders the effects on their own damage and chooses for theirs.
func TestRule101_4_TheActivePlayersShieldAppliesBeforeAnotherPlayerOrdersEffects(t *testing.T) {
	t.Parallel()

	var asked []engine.PlayerID
	var purposes []model.Action
	g := newThreePlayerGame(t, picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		if a := c.Purpose.Action; a == model.ActionPreventDamage || a == model.ActionApplyReplacement {
			asked, purposes = append(asked, c.Player), append(purposes, a)
		}
		return nil
	}})
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	left := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	right := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 1, "Twinflame Tyrant")
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	nighthawk := engine.PutOntoBattlefield(g, 1, "Vampire Nighthawk")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustPassUntil(t, g, 5, engine.StepPrecombatMain) // no longer summoning sick
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, engine.TargetPlayer(0))
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, engine.TargetObject(giant))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: giant, Defender: 0}, engine.Attack{Attacker: nighthawk, Defender: 0}, engine.Attack{Attacker: bears, Defender: 0})
	passAll(g)
	mustDeclareBlockers(t, g, 0, engine.Block{Blocker: left, Attacker: giant}, engine.Block{Blocker: right, Attacker: giant})
	mustPassUntil(t, g, 5, engine.StepEndOfCombat)

	if want := []engine.PlayerID{1, 0, 0, 0}; !slices.Equal(asked, want) {
		t.Errorf("players asked = %v, want %v", asked, want)
	}
	order, prevent := model.ActionApplyReplacement, model.ActionPreventDamage
	if want := []model.Action{prevent, order, order, prevent}; !slices.Equal(purposes, want) {
		t.Errorf("choices asked = %v, want %v", purposes, want)
	}
}

// TestRule615_12_NoDamageIsChosenForAShieldWhenItCantBePrevented checks 615.12, 615.7: on player 1's turn, player 0, shielded for 3, casts Stomp, after which damage can't be
// prevented this turn, and is attacked by Grizzly Bears (2) and Hill Giant (3): the shield prevents none of it, and nothing is chosen.
func TestRule615_12_NoDamageIsChosenForAShieldWhenItCantBePrevented(t *testing.T) {
	t.Parallel()

	var asked []engine.Choice
	g := newThreePlayerGame(t, preventingDamage(&asked))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, engine.TargetPlayer(0))
	mustPassToPlayer(t, g, 0)
	mustCastWith(t, g, 0, "Bonecrusher Giant", engine.CastChoices{Way: engine.CastWay{Form: model.FormAdventure}, Targets: oneEach(engine.TargetPlayer(1))},
		engine.ColorColorless, R)
	resolveStack(t, g)
	life := g.Life(0)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 0}, engine.Attack{Attacker: giant, Defender: 0})
	mustPassUntil(t, g, 2, engine.StepEndOfCombat)

	if got := g.Life(0); len(asked) != 0 || got != life-5 {
		t.Errorf("choices asked = %+v, Life(0) = %d, want none and %d", asked, got, life-5)
	}
}

// TestRule615_9_DamageTheShieldDoesntApplyToIsNotOfferedToIt checks 615.9, 615.7: player 0 has a shield of 3 against the damage of sources other than player 1's Grizzly Bears,
// which attack them with two Vampire Nighthawks: the shield's choice is of the Nighthawks' damage alone. No card of the catalog limits a shield to some sources, so it is created directly.
func TestRule615_9_DamageTheShieldDoesntApplyToIsNotOfferedToIt(t *testing.T) {
	t.Parallel()

	var asked []engine.Choice
	g := newThreePlayerGame(t, preventingDamage(&asked))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	var attacks []engine.Attack
	for _, name := range []string{"Grizzly Bears", "Vampire Nighthawk", "Vampire Nighthawk"} {
		attacks = append(attacks, engine.Attack{Attacker: engine.PutOntoBattlefield(g, 1, name), Defender: 0})
	}
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	bears := attacks[0].Attacker
	shield := model.PreventTheNext(shieldText, 3, model.RecipientPlayer(0))
	shield.Replacements[0].Effect = model.PreventDamage(shieldText, func(_ model.View, d model.ProposedDamage) bool { return d.Source != bears })
	engine.Create(g, bears, 0, model.UntilEndOfTurn, shield)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, attacks...)
	mustPassUntil(t, g, 2, engine.StepEndOfCombat)

	if got, want := offeredAmounts(asked), [][]int{{2, 2}}; !reflect.DeepEqual(got, want) {
		t.Errorf("amounts offered to the shield = %v, want %v", got, want)
	}
}

// TestRule615_12_UnpreventableDamageGoesThroughTheShield checks 615.12: player 0 casts Shieldmate's Blessing at their Hill Giant, then Stomp at it:
// its damage can't be prevented, so the Giant is dealt the 2 damage.
func TestRule615_12_UnpreventableDamageGoesThroughTheShield(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	castShieldmatesBlessing(t, g, engine.TargetObject(giant))

	mustCastWith(t, g, 0, "Bonecrusher Giant", engine.CastChoices{Way: engine.CastWay{Form: model.FormAdventure}, Targets: oneEach(engine.TargetObject(giant))},
		engine.ColorColorless, R)
	resolveStack(t, g)

	if got := g.Damage(giant); got != 2 {
		t.Errorf("Damage(Hill Giant) = %d, want 2: Stomp's damage can't be prevented", got)
	}
}

// TestRule615_6_TheShieldIsNotOfferedOnceAllTheDamageIsPrevented checks 615.6, 616.1f, 120.8: on player 1's turn, player 0 casts Shieldmate's Blessing at themselves,
// then Eerie Interference, and player 1's Twinflame Tyrant attacks player 0. Player 0 orders the three effects and applies Eerie Interference first: all the damage is
// prevented, so it never happens, and neither the doubling nor the shield is left to apply to it. Player 0 is asked once.
func TestRule615_6_TheShieldIsNotOfferedOnceAllTheDamageIsPrevented(t *testing.T) {
	t.Parallel()

	var asked []engine.PlayerID
	var offered [][]string
	g := newThreePlayerGame(t, replacementChoices(&asked, &offered, func(texts []string) int { return max(slices.Index(texts, eerieText), 0) }))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	tyrant := engine.PutOntoBattlefield(g, 1, "Twinflame Tyrant")
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, engine.TargetPlayer(0))
	mustPassToPlayer(t, g, 0)
	castEerieInterference(t, g, 0)
	life := g.Life(0)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: tyrant, Defender: 0})
	mustPassUntil(t, g, 2, engine.StepEndOfCombat)

	if len(offered) != 1 || g.Life(0) != life {
		t.Errorf("effects offered to order = %q, Life(0) = %d, want one choice and %d: once all the damage is prevented, there is no event left to replace", offered, g.Life(0), life)
	}
}

// TestCreateRefusesAShieldThatIsNotTheWholeOfItsEffect checks 615.3, 615.7, 616.1: a shield lasts until it is used up, and its effect with it, so anything beside it
// in the effect would end with the shield: "Target creature gets +0/+3 until end of turn. Prevent the next 3 damage that would be dealt to it this turn." written as one
// effect would lose the +0/+3 once 3 damage is prevented, and a cost effect beside it would end the shield with the first spell it reduces. Two shields in one effect
// would be one sum, and a negative shield would add damage. Each is a bug in the card, which Create panics at: a card needing a shield and something else creates each
// as its own effect, applied and ordered on its own. PreventTheNext builds a shield alone, so only a direct call reaches it.
func TestCreateRefusesAShieldThatIsNotTheWholeOfItsEffect(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		c    func(giant engine.ObjectID) model.Continuous
	}{
		{"two shields", func(giant engine.ObjectID) model.Continuous {
			c := model.PreventTheNext(shieldText, 3, model.RecipientObject(giant))
			c.Replacements = append(c.Replacements, c.Replacements[0])
			return c
		}},
		{"a shield and a modification", func(giant engine.ObjectID) model.Continuous {
			c := model.PreventTheNext(shieldText, 3, model.RecipientObject(giant))
			c.Objects = model.TheseObjects{giant}
			c.Mods = []model.Mod{model.ModifyPT{PT: model.PT{Toughness: 3}}}
			return c
		}},
		{"a shield and a rule", func(giant engine.ObjectID) model.Continuous {
			c := model.PreventTheNext(shieldText, 3, model.RecipientObject(giant))
			c.Rules = []model.ScopedRulesMod{{Mod: model.CostLess(1, func(v model.View, c model.Casting) bool { return c.Player == v.You() })}}
			return c
		}},
		{"a negative shield", func(giant engine.ObjectID) model.Continuous {
			c := model.PreventTheNext(shieldText, 3, model.RecipientObject(giant))
			c.Replacements[0].Shield = -3
			return c
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")

			defer func() {
				if recover() == nil {
					t.Errorf("Create with %s didn't panic, want a panic", tt.name)
				}
			}()
			engine.Create(g, giant, 0, model.UntilEndOfTurn, tt.c(giant))
		})
	}
}

// orderingThenPreventing returns a chooser that orders the other effect first on every damage but those of shieldFirst, by the order they are asked, where it orders the shield first,
// and records the choices of which damage a shield prevents, each answered with the amounts of the same index among answers: with none left, the default choice.
func orderingThenPreventing(asked *[]engine.Choice, other string, shieldFirst []int, answers ...[]int) engine.Chooser {
	var ordered int
	return picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		if c.Purpose.Action == model.ActionApplyReplacement {
			first := other
			if slices.Contains(shieldFirst, ordered) {
				first = shieldText
			}
			ordered++
			return []int{slices.IndexFunc(c.Options, func(o engine.Option) bool { return o.Text == first })}
		}
		if c.Purpose.Action != model.ActionPreventDamage {
			return nil
		}
		*asked = append(*asked, c)
		if len(*asked) > len(answers) {
			return nil
		}
		var chosen []int
		for i, n := range answers[len(*asked)-1] {
			chosen = append(chosen, slices.Repeat([]int{i}, n)...)
		}
		return chosen
	}}
}

// shieldedPlayerAttackedUnderATyrant has player 0 cast Shieldmate's Blessing at themselves on player 1's turn, with player 1's Twinflame Tyrant on the battlefield, which doubles
// the damage of player 1's sources to them, and player 1 attack them with the creatures, declared in that order. It returns the game once combat damage is dealt.
func shieldedPlayerAttackedUnderATyrant(t *testing.T, chooser engine.Chooser, creatures ...string) *engine.Game {
	t.Helper()

	g := newThreePlayerGame(t, chooser)
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 1, "Twinflame Tyrant")
	attacks := make([]engine.Attack, len(creatures))
	for i, name := range creatures {
		attacks[i] = engine.Attack{Attacker: engine.PutOntoBattlefield(g, 1, name), Defender: 0}
	}
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, engine.TargetPlayer(0))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, attacks...)
	mustPassUntil(t, g, 2, engine.StepEndOfCombat)
	return g
}

// offeredAmounts returns the amounts of the options of each choice.
func offeredAmounts(asked []engine.Choice) [][]int {
	amounts := make([][]int, len(asked))
	for i, c := range asked {
		for _, o := range c.Options {
			amounts[i] = append(amounts[i], o.Number)
		}
	}
	return amounts
}
