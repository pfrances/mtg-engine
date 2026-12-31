package engine_test

// Prevention shields: "Prevent the next 3 damage that would be dealt to any target this turn" (615.7).

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

const shieldText = "Prevent the next 3 damage that would be dealt to it this turn."

// castShieldmatesBlessing has player 0 cast Shieldmate's Blessing at the target and lets it resolve.
func castShieldmatesBlessing(t *testing.T, g *engine.Game, target model.Target) {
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
	castShieldmatesBlessing(t, g, model.TargetObject(giant))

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
	tombs := [2]model.ObjectID{engine.PutOntoBattlefield(g, 0, "Ancient Tomb"), engine.PutOntoBattlefield(g, 1, "Ancient Tomb")}
	castShieldmatesBlessing(t, g, model.TargetPlayer(0))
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
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetPlayer(0))
	life := g.Life(0)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 0}, model.Attack{Attacker: giant, Defender: 0})
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

	if got, want := g.Life(0), life-2; got != want {
		t.Errorf("Life(0) = %d, want %d: 3 of the 5 damage prevented", got, want)
	}
}

// preventingDamage returns a chooser that records the choices of which damage a shield prevents, and has each prevent, from the damage of the option of each index,
// the amount of the same index among amounts; with no amounts, it makes the default choice.
func preventingDamage(asked *[]choices.Choice, amounts ...int) engine.Chooser {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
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
func shieldedGiantBlockedByRatsAndAGiant(t *testing.T, chooser engine.Chooser) (*engine.Game, model.ObjectID) {
	t.Helper()

	g := newThreePlayerGame(t, chooser)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	rats := engine.PutOntoBattlefield(g, 1, "Typhoid Rats")
	blocker := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	castShieldmatesBlessing(t, g, model.TargetObject(giant))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: giant, Defender: 1})
	passAll(g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: rats, Attacker: giant}, model.Block{Blocker: blocker, Attacker: giant})
	mustPassUntil(t, g, 1, model.StepEndOfCombat)
	return g, giant
}

// shieldedPlayerAttackedByBears has player 0 cast Shieldmate's Blessing at themselves on player 1's turn, and player 1 attack them with Grizzly Bears (2)
// and the other creature (2 or less), declared in that order. It returns the game once combat damage is dealt.
func shieldedPlayerAttackedByBears(t *testing.T, chooser engine.Chooser, other string) *engine.Game {
	t.Helper()

	g := newThreePlayerGame(t, chooser)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	second := engine.PutOntoBattlefield(g, 1, other)
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetPlayer(0))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 0}, model.Attack{Attacker: second, Defender: 0})
	mustPassUntil(t, g, 2, model.StepEndOfCombat)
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

			var asked []choices.Choice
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

			var asked []choices.Choice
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

	var asked []choices.Choice
	g := shieldedPlayerAttackedByBears(t, preventingDamage(&asked), "Typhoid Rats")

	if got := g.Life(0); len(asked) != 0 || got != 40 {
		t.Errorf("choices asked = %+v, Life(0) = %d, want none and 40: the shield prevents the 3 damage", asked, got)
	}
}

// TestRule615_7_NoChoiceIsAskedForTheDamageOfOneSource checks 615.7: the damage of one source dealt at once, exceeding the shield, leaves nothing to choose between:
// player 1's Twinflame Tyrant deals player 0 6 damage, of which the shield prevents 3.
func TestRule615_7_NoChoiceIsAskedForTheDamageOfOneSource(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	g := newThreePlayerGame(t, preventingDamage(&asked))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	tyrant := engine.PutOntoBattlefield(g, 1, "Twinflame Tyrant")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetPlayer(0))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: tyrant, Defender: 0})
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

	if got := g.Life(0); len(asked) != 0 || got != 37 {
		t.Errorf("choices asked = %+v, Life(0) = %d, want none and 37", asked, got)
	}
}

// TestRule101_4_TheShieldedPlayersChooseWhichDamageTheirShieldsPreventInAPNAPOrder checks 101.4, 615.7: on player 1's turn, player 0 casts Shieldmate's Blessing at
// themselves, then at player 2, and player 1 attacks each with two creatures that deal 4 at once. The players choose in APNAP order, player 2 before player 0,
// whatever the order of the shields.
func TestRule101_4_TheShieldedPlayersChooseWhichDamageTheirShieldsPreventInAPNAPOrder(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	g := newThreePlayerGame(t, preventingDamage(&asked))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	nighthawk := engine.PutOntoBattlefield(g, 1, "Vampire Nighthawk")
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	rats := engine.PutOntoBattlefield(g, 1, "Typhoid Rats")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetPlayer(0))
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetPlayer(2))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 0}, model.Attack{Attacker: nighthawk, Defender: 0},
		model.Attack{Attacker: giant, Defender: 2}, model.Attack{Attacker: rats, Defender: 2})
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

	var got []model.PlayerID
	for _, c := range asked {
		got = append(got, c.Player)
	}
	if want := []model.PlayerID{2, 0}; !slices.Equal(got, want) {
		t.Errorf("players asked which damage the shield prevents = %v, want %v", got, want)
	}
}

// TestRule101_4_TheActivePlayerChoosesFirstWhatTheirShieldPrevents checks 101.4, 615.7: on player 1's turn, player 0 casts Shieldmate's Blessing at themselves, then at player 1's
// Hill Giant, which attacks them and is blocked by two Grizzly Bears as two more creatures deal damage to player 0. Player 1, the active player, chooses first,
// though their shield is the newer one.
func TestRule101_4_TheActivePlayerChoosesFirstWhatTheirShieldPrevents(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	g := newThreePlayerGame(t, preventingDamage(&asked))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	left := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	right := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	nighthawk := engine.PutOntoBattlefield(g, 1, "Vampire Nighthawk")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustPassUntil(t, g, 5, model.StepPrecombatMain) // no longer summoning sick
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetPlayer(0))
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetObject(giant))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: giant, Defender: 0}, model.Attack{Attacker: nighthawk, Defender: 0}, model.Attack{Attacker: bears, Defender: 0})
	passAll(g)
	mustDeclareBlockers(t, g, 0, model.Block{Blocker: left, Attacker: giant}, model.Block{Blocker: right, Attacker: giant})
	mustPassUntil(t, g, 5, model.StepEndOfCombat)

	var got []model.PlayerID
	for _, c := range asked {
		got = append(got, c.Player)
	}
	if want := []model.PlayerID{1, 0}; !slices.Equal(got, want) {
		t.Errorf("players asked which damage the shield prevents = %v, want %v", got, want)
	}
}

// TestRule615_7_AnAnswerPreventingMoreThanADamageFallsBackToTheDefault checks 615.7: the Rats' 1 damage can't be prevented 3 times, so the answer is illegal and
// the default one is made, the Rats' 1 and 2 of the Giant's: the Giant is dealt 1 damage and survives.
func TestRule615_7_AnAnswerPreventingMoreThanADamageFallsBackToTheDefault(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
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

			var asked []model.PlayerID
			var offered [][]string
			g := newThreePlayerGame(t, replacementChoices(&asked, &offered, func(texts []string) int { return slices.Index(texts, tt.first) }))
			mustPassUntil(t, g, 1, model.StepPrecombatMain)
			tyrant := engine.PutOntoBattlefield(g, 1, "Twinflame Tyrant")
			mustPassUntil(t, g, 2, model.StepPrecombatMain)
			mustPassToPlayer(t, g, 0)
			castShieldmatesBlessing(t, g, model.TargetPlayer(0))
			life := g.Life(0)
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: tyrant, Defender: 0})
			mustPassUntil(t, g, 2, model.StepEndOfCombat)

			if want := []model.PlayerID{0}; !slices.Equal(asked, want) {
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

	var asked []model.PlayerID
	var offered [][]string
	g := newThreePlayerGame(t, replacementChoices(&asked, &offered, func(texts []string) int { return slices.Index(texts, shieldText) }))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	tyrant := engine.PutOntoBattlefield(g, 1, "Twinflame Tyrant")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetPlayer(0))
	life := g.Life(0)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: giant, Defender: 0}, model.Attack{Attacker: tyrant, Defender: 0})
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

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

			var asked []choices.Choice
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

	var asked []choices.Choice
	g := newThreePlayerGame(t, orderingThenPreventing(&asked, doubleText, nil, []int{1, 2, 0}))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	var attacks []model.Attack
	var sources []model.ObjectID
	for _, name := range []string{"Typhoid Rats", "Grizzly Bears", "Vampire Nighthawk"} {
		attacks = append(attacks, model.Attack{Attacker: engine.PutOntoBattlefield(g, 1, name), Defender: 0})
	}
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetPlayer(0))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, attacks...)
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

	for _, a := range attacks {
		sources = append(sources, a.Attacker)
	}
	if len(asked) > 0 {
		var offered []model.ObjectID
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

	var asked []choices.Choice
	g := newThreePlayerGame(t, preventingDamage(&asked, 0, 3))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetPlayer(0))
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetPlayer(0))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 0}, model.Attack{Attacker: giant, Defender: 0})
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

	if got := g.Life(0); len(asked) != 1 || got != 40 {
		t.Errorf("choices asked = %d, Life(0) = %d, want 1 and 40: the two shields prevent all 5 damage", len(asked), got)
	}
}

// TestRule615_7_NoShieldIsKeptByOrderingAnotherFirst checks 615.7, 616.1: player 0, shielded twice for 3, is attacked by Grizzly Bears (2) and Hill Giant (3), and
// applies the first shield first to the Bears' damage and the second first to the Giant's. The second shield can prevent all of the Giant's damage, so the first one
// must give the Bears' damage its 2: there is one way left to split it, which player 0 isn't asked about, though they would give all of it to the Giant's.
func TestRule615_7_NoShieldIsKeptByOrderingAnotherFirst(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	var ordered int
	prevent := preventingDamage(&asked, 0, 3)
	g := newThreePlayerGame(t, picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionApplyReplacement {
			ordered++
			return []int{min(ordered-1, len(c.Options)-1)}
		}
		chosen, _ := prevent.Choose(v, c)
		return chosen
	}})

	shieldedTwiceAndAttacked(t, g, "Grizzly Bears", "Hill Giant")

	if got := g.Life(0); len(asked) != 0 || got != 40 {
		t.Errorf("choices asked = %d, Life(0) = %d, want none and 40: each shield prevents the damage it was ordered first on", len(asked), got)
	}
}

// TestRule615_7_TheDamageNoOtherShieldCanTakeGetsAllOfTheShield checks 615.7, 616.1: player 0, shielded twice for 3, is attacked by Typhoid Rats (1), Hill Giant (3) and
// two Grizzly Bears (2 each), and applies the second shield first to the Giant's damage, the first one first to the others'. The second shield can prevent all of the
// Giant's, so the first must give all of its 3 to the Rats and the Bears: a split that gives the Giant's some is refused, and [engine.DefaultChooser] splits instead.
// The second shield's split of what is left isn't bound.
func TestRule615_7_TheDamageNoOtherShieldCanTakeGetsAllOfTheShield(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	g := newThreePlayerGame(t, orderingTheSecondShieldFirstOn(&asked, []int{1}, []int{0, 3}))

	shieldedTwiceAndAttacked(t, g, "Typhoid Rats", "Hill Giant", "Grizzly Bears", "Grizzly Bears")

	if got, want := offeredAmounts(asked), [][]int{{1, 3, 2, 2}, {3, 2}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("amounts offered to the shields = %v, want %v", got, want)
	}
	if got, want := asked[0].Among, []int{0, 2, 3}; !slices.Equal(got, want) || asked[0].LeastAmong != 3 {
		t.Errorf("the first split is of at least %d among %v, want at least 3 among %v", asked[0].LeastAmong, got, want)
	}
	if got := asked[1].LeastAmong; got != 0 {
		t.Errorf("the second split is bound to %d, want no bound", got)
	}
	if got := g.Life(0); got != 38 {
		t.Errorf("Life(0) = %d, want 38: 6 of the 8 damage prevented", got)
	}
}

// TestRule615_7_AShieldKeepsNothingForDamageAnotherPreventionEffectMayTake checks 615.7, 615.6, 616.1: player 0, shielded twice for 3 and under Eerie Interference, is
// attacked by Grizzly Bears (2) and two Hill Giants (3 each), and applies the first shield first to the Bears' damage and the second first to the Giants'. Eerie
// Interference may still take all of each Giant's, so the first shield must give the Bears' damage its 2: a split that gives a Giant's all 3 is refused. Were it
// allowed, applying Eerie Interference to both Giants' damage afterwards would keep that shield while the Bears' damage is dealt.
func TestRule615_7_AShieldKeepsNothingForDamageAnotherPreventionEffectMayTake(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	g := newThreePlayerGame(t, orderingTheSecondShieldFirstOn(&asked, []int{1, 2}, []int{0, 3, 0}))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	var attacks []model.Attack
	for _, name := range []string{"Grizzly Bears", "Hill Giant", "Hill Giant"} {
		attacks = append(attacks, model.Attack{Attacker: engine.PutOntoBattlefield(g, 1, name), Defender: 0})
	}
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetPlayer(0))
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetPlayer(0))
	mustPassToPlayer(t, g, 0)
	castEerieInterference(t, g, 0)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, attacks...)
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

	if len(asked) == 0 {
		t.Fatal("no shield's split was asked about, want one")
	}
	if got := asked[0]; !slices.Equal(got.Among, []int{0}) || got.LeastAmong != 2 {
		t.Errorf("the first split is of at least %d among %v, want at least 2 among [0]", got.LeastAmong, got.Among)
	}
	if got := g.Life(0); got != 40 {
		t.Errorf("Life(0) = %d, want 40", got)
	}
}

// TestRule615_7_AShieldMayKeepWhatTheOtherCantTakeOfTheDamageWaitingForIt checks 615.7, 616.1: player 0, shielded twice for 3, is attacked by Grizzly Bears (2) and
// two Hill Giants (3 each), and applies the first shield first to the Bears' damage and the second first to the Giants'. The second can't prevent all 6 damage of the
// Giants, so the first may be given any 3, a Giant's included. Doubling the damage, which prevents nothing, changes nothing to that.
func TestRule615_7_AShieldMayKeepWhatTheOtherCantTakeOfTheDamageWaitingForIt(t *testing.T) {
	t.Parallel()

	for _, tyrant := range []bool{false, true} {
		var asked []choices.Choice
		g := newThreePlayerGame(t, orderingTheSecondShieldFirstOn(&asked, []int{1, 2}, []int{0, 3, 0}), damageDoubler())
		if tyrant {
			mustPassUntil(t, g, 1, model.StepPrecombatMain)
			engine.PutOntoBattlefield(g, 1, "Damage Doubler")
		}

		shieldedTwiceAndAttacked(t, g, "Grizzly Bears", "Hill Giant", "Hill Giant")

		if len(asked) == 0 {
			t.Fatalf("doubled %t: no shield's split was asked about, want one", tyrant)
		}
		if got := asked[0].LeastAmong; got != 0 {
			t.Errorf("doubled %t: the first split is bound to %d, want no bound", tyrant, got)
		}
	}
}

// TestRule615_10_AShieldMayKeepWhatAnEffectThatPreventsAPartLeaves checks 615.7, 615.10, 616.1: player 0, shielded twice for 3 and under Heart-Shaped Herb, is attacked by
// Grizzly Bears (2) and Hill Giants (3 each), and applies the first shield first to the Bears' damage and the second first to the Giants'. The Herb prevents 1 of each
// Giant's damage and no more. Of three Giants, it and the second shield leave 3 at least to the first, which may be given a Giant's whole. Of two, they leave 1 only:
// the first shield must give the Bears' damage its 2.
func TestRule615_10_AShieldMayKeepWhatAnEffectThatPreventsAPartLeaves(t *testing.T) {
	t.Parallel()

	for giants, least := range map[int]int{2: 2, 3: 0} {
		var asked []choices.Choice
		g := newThreePlayerGame(t, orderingTheSecondShieldFirstOn(&asked, []int{1, 2, 3}[:giants], []int{0, 3}), damageHerb())
		mustPassUntil(t, g, 1, model.StepPrecombatMain)
		engine.PutOntoBattlefield(g, 0, "Damage Herb")

		shieldedTwiceAndAttacked(t, g, append([]string{"Grizzly Bears"}, slices.Repeat([]string{"Hill Giant"}, giants)...)...)

		if len(asked) == 0 {
			t.Fatalf("%d Giants: no shield's split was asked about, want one", giants)
		}
		if got := asked[0].LeastAmong; got != least {
			t.Errorf("%d Giants: the first split is bound to %d, want %d", giants, got, least)
		}
	}
}

// damageHerb is Heart-Shaped Herb's replacement effect alone, on an artifact of no cost: 1 of each damage dealt to its controller is prevented.
func damageHerb() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Damage Herb", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedDamage]{
			Text:    "If a source would deal damage to you, prevent 1 of that damage.",
			Kind:    model.ReplacementKindPrevention,
			Applies: func(v model.View, d model.ProposedDamage) bool { return d.To.Is(v.You()) },
			Modify: func(_ model.Replacing, d model.ProposedDamage) model.ProposedDamage {
				d.Amount--
				return d
			},
		}}}}}},
	})
}

// TestRule615_7_AShieldMayBeKeptForADamageStillToBeDoubled checks 615.7, 616.1: player 0, shielded twice for 3, is attacked by Grizzly Bears (2) and a creature of 4
// power under an effect that doubles their damage, and applies the first shield first to the Bears' damage and the second first to the other. The second leaves 1 of
// that damage, which may be doubled before the first shield applies to it: the first may keep 2 of its 3 for it, and give the Bears' damage 1. Both then happen:
// the second shield takes 3 of the other damage, the 1 left is doubled, and the first takes the 2 of it.
func TestRule615_7_AShieldMayBeKeptForADamageStillToBeDoubled(t *testing.T) {
	t.Parallel()

	large := model.Permanent(model.CopiableValues{Name: "Large Beast", Types: model.NewTypeSet(model.CardTypeCreature), Power: 4, Toughness: 4})
	var asked []choices.Choice
	ordering := orderingTheSecondShieldFirstOn(&asked, []int{1}, []int{1, 2})
	g := newThreePlayerGame(t, picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		chosen, _ := ordering.Choose(v, c)
		if c.Purpose.Action == model.ActionPreventDamage && len(asked) == 2 {
			return []int{1, 1, 1} // the second shield's: all of it to the other damage
		}
		return chosen
	}}, damageDoubler(), large)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 1, "Damage Doubler")

	shieldedTwiceAndAttacked(t, g, "Grizzly Bears", "Large Beast")

	if len(asked) == 0 {
		t.Fatal("no shield's split was asked about, want one")
	}
	if got := asked[0].LeastAmong; got != 0 {
		t.Errorf("the first split is bound to %d, want no bound", got)
	}
	if got := g.Life(0); got != 38 {
		t.Errorf("Life(0) = %d, want 38: the Bears deal 2, the 1 left of their damage doubled, and the other nothing", got)
	}
}

// TestRule615_7_AShieldIsNotBoundByShieldsThatApplyToSomeOfTheDamageOnly checks 615.7, 616.1: player 0, shielded for 3 against any damage, against that of creatures
// of power 3 and against that of creatures of power 2, is attacked by two Grizzly Bears and two Hill Giants, and applies the first shield first to the first Bears'
// damage and the one that can prevent the other damage first to it. The Giants' shield can't prevent 3 of their 6 damage, so the first may keep all of its 3.
func TestRule615_7_AShieldIsNotBoundByShieldsThatApplyToSomeOfTheDamageOnly(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	var ordered int
	prevent := preventingDamage(&asked, 0, 0, 3)
	g := newThreePlayerGame(t, picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionApplyReplacement {
			chosen, _ := prevent.Choose(v, c)
			return chosen
		}
		ordered++
		first := slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Text == shieldText })
		if ordered == 1 {
			return []int{first}
		}
		return []int{1 - first}
	}}, wardAgainstPower(3), wardAgainstPower(2))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	var attacks []model.Attack
	for _, name := range []string{"Grizzly Bears", "Grizzly Bears", "Hill Giant", "Hill Giant"} {
		attacks = append(attacks, model.Attack{Attacker: engine.PutOntoBattlefield(g, 1, name), Defender: 0})
	}
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetPlayer(0))
	for _, name := range []string{"Ward against 3", "Ward against 2"} {
		mustPassToPlayer(t, g, 0)
		mustCastWith(t, g, 0, name, engine.CastChoices{Targets: oneEach(model.TargetPlayer(0))}, W)
		resolveStack(t, g)
	}
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, attacks...)
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

	if len(asked) == 0 {
		t.Fatal("no shield's split was asked about, want one")
	}
	if got := asked[0].LeastAmong; got != 0 {
		t.Errorf("the first split is bound to %d, want no bound", got)
	}
}

// wardAgainstPower is an instant that shields a target for 3 against the damage of creatures of that power only.
func wardAgainstPower(power int) *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: fmt.Sprintf("Ward against %d", power), ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}}, Types: model.NewTypeSet(model.CardTypeInstant),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) {
			for _, t := range targets {
				shield := model.PreventTheNext("", 3, t)
				prevent := model.PreventDamage(fmt.Sprintf("Prevent the next 3 damage that creatures of power %d would deal to it this turn.", power),
					func(v model.View, d model.ProposedDamage) bool { return v.Object(d.Source).Power == power })
				shield.Replacements[0].Effect = prevent
				ctx.Create(model.UntilEndOfTurn, shield)
			}
		})}},
	})
}

// damageDoubler is Twinflame Tyrant's replacement effect alone, on an enchantment of no cost: what its controller's sources deal is doubled.
func damageDoubler() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Damage Doubler", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedDamage]{
			Text:    "If a source you control would deal damage, it deals double that damage instead.",
			Applies: func(v model.View, d model.ProposedDamage) bool { return v.Object(d.Source).Controller == v.You() },
			Modify: func(_ model.Replacing, d model.ProposedDamage) model.ProposedDamage {
				d.Amount *= 2
				return d
			},
		}}}}}},
	})
}

// orderingTheSecondShieldFirstOn returns a chooser that applies the second of two shields first to the damage whose orderings, by the order asked, are listed, and the
// first one first to the other damage, one more than those listed; after those, it applies what isn't a shield first. It answers the first shield's choice with
// the amounts, and records each such choice.
func orderingTheSecondShieldFirstOn(asked *[]choices.Choice, second []int, amounts []int) engine.Chooser {
	var ordered int
	prevent := preventingDamage(asked, amounts...)
	return picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionApplyReplacement {
			if len(*asked) > 0 {
				*asked = append(*asked, c)
				return nil
			}
			chosen, _ := prevent.Choose(v, c)
			return chosen
		}
		ordered++
		var shields []int
		for i, o := range c.Options {
			if o.Text == shieldText {
				shields = append(shields, i)
			} else if ordered > len(second)+1 {
				return []int{i}
			}
		}
		if slices.Contains(second, ordered-1) {
			return []int{shields[1]}
		}
		return []int{shields[0]}
	}}
}

// shieldedTwiceAndAttacked has player 0 cast two Shieldmate's Blessings at themselves on player 1's turn and player 1 attack them with the creatures, declared in that
// order, and passes until combat damage is dealt.
func shieldedTwiceAndAttacked(t *testing.T, g *engine.Game, creatures ...string) {
	t.Helper()

	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	var attacks []model.Attack
	for _, name := range creatures {
		attacks = append(attacks, model.Attack{Attacker: engine.PutOntoBattlefield(g, 1, name), Defender: 0})
	}
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetPlayer(0))
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetPlayer(0))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, attacks...)
	mustPassUntil(t, g, 2, model.StepEndOfCombat)
}

// TestRule615_6_DamageAlreadyPreventedIsNotOfferedToTheShield checks 615.6, 615.7: player 0, shielded for 3 and under Eerie Interference, is attacked by Grizzly Bears (2),
// Hill Giant (3) and Vampire Nighthawk (2), and applies Eerie Interference first to the Giant's damage, which then never happens: the shield's choice is of the two left.
func TestRule615_6_DamageAlreadyPreventedIsNotOfferedToTheShield(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	g := newThreePlayerGame(t, orderingThenPreventing(&asked, eerieText, []int{0, 2}))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	var attacks []model.Attack
	for _, name := range []string{"Grizzly Bears", "Hill Giant", "Vampire Nighthawk"} {
		attacks = append(attacks, model.Attack{Attacker: engine.PutOntoBattlefield(g, 1, name), Defender: 0})
	}
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetPlayer(0))
	mustPassToPlayer(t, g, 0)
	castEerieInterference(t, g, 0)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, attacks...)
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

	if got, want := offeredAmounts(asked), [][]int{{2, 2}}; !reflect.DeepEqual(got, want) {
		t.Errorf("amounts offered to the shield = %v, want %v", got, want)
	}
}

// TestRule101_4_TheActivePlayersShieldAppliesBeforeAnotherPlayerOrdersEffects checks 101.4, 615.7, 616.1: on player 1's turn, player 1's Hill Giant, shielded, attacks
// player 0, shielded too, with two more creatures under Twinflame Tyrant, and is blocked by two Grizzly Bears. Player 1, the active player, chooses which damage their shield
// prevents before player 0 orders the effects on their own damage and chooses for theirs.
func TestRule101_4_TheActivePlayersShieldAppliesBeforeAnotherPlayerOrdersEffects(t *testing.T) {
	t.Parallel()

	var asked []model.PlayerID
	var purposes []model.Action
	g := newThreePlayerGame(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if a := c.Purpose.Action; a == model.ActionPreventDamage || a == model.ActionApplyReplacement {
			asked, purposes = append(asked, c.Player), append(purposes, a)
		}
		return nil
	}})
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	left := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	right := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 1, "Twinflame Tyrant")
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	nighthawk := engine.PutOntoBattlefield(g, 1, "Vampire Nighthawk")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustPassUntil(t, g, 5, model.StepPrecombatMain) // no longer summoning sick
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetPlayer(0))
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetObject(giant))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: giant, Defender: 0}, model.Attack{Attacker: nighthawk, Defender: 0}, model.Attack{Attacker: bears, Defender: 0})
	passAll(g)
	mustDeclareBlockers(t, g, 0, model.Block{Blocker: left, Attacker: giant}, model.Block{Blocker: right, Attacker: giant})
	mustPassUntil(t, g, 5, model.StepEndOfCombat)

	if want := []model.PlayerID{1, 0, 0, 0}; !slices.Equal(asked, want) {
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

	var asked []choices.Choice
	g := newThreePlayerGame(t, preventingDamage(&asked))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetPlayer(0))
	mustPassToPlayer(t, g, 0)
	mustCastWith(t, g, 0, "Bonecrusher Giant", engine.CastChoices{Way: spellcast.Way{Form: model.FormAdventure}, Targets: oneEach(model.TargetPlayer(1))},
		model.ColorColorless, R)
	resolveStack(t, g)
	life := g.Life(0)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 0}, model.Attack{Attacker: giant, Defender: 0})
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

	if got := g.Life(0); len(asked) != 0 || got != life-5 {
		t.Errorf("choices asked = %+v, Life(0) = %d, want none and %d", asked, got, life-5)
	}
}

// TestRule615_9_DamageTheShieldDoesntApplyToIsNotOfferedToIt checks 615.9, 615.7: player 0 has a shield of 3 against the damage of sources other than player 1's Grizzly Bears,
// which attack them with two Vampire Nighthawks: the shield's choice is of the Nighthawks' damage alone. No card of the catalog limits a shield to some sources, so it is created directly.
func TestRule615_9_DamageTheShieldDoesntApplyToIsNotOfferedToIt(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	g := newThreePlayerGame(t, preventingDamage(&asked))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	var attacks []model.Attack
	for _, name := range []string{"Grizzly Bears", "Vampire Nighthawk", "Vampire Nighthawk"} {
		attacks = append(attacks, model.Attack{Attacker: engine.PutOntoBattlefield(g, 1, name), Defender: 0})
	}
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	bears := attacks[0].Attacker
	shield := model.PreventTheNext(shieldText, 3, model.RecipientPlayer(0))
	shield.Replacements[0].Effect = model.PreventDamage(shieldText, func(_ model.View, d model.ProposedDamage) bool { return d.Source != bears })
	engine.Create(g, bears, 0, model.UntilEndOfTurn, shield)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, attacks...)
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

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
	castShieldmatesBlessing(t, g, model.TargetObject(giant))

	mustCastWith(t, g, 0, "Bonecrusher Giant", engine.CastChoices{Way: spellcast.Way{Form: model.FormAdventure}, Targets: oneEach(model.TargetObject(giant))},
		model.ColorColorless, R)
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

	var asked []model.PlayerID
	var offered [][]string
	g := newThreePlayerGame(t, replacementChoices(&asked, &offered, func(texts []string) int { return max(slices.Index(texts, eerieText), 0) }))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	tyrant := engine.PutOntoBattlefield(g, 1, "Twinflame Tyrant")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetPlayer(0))
	mustPassToPlayer(t, g, 0)
	castEerieInterference(t, g, 0)
	life := g.Life(0)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: tyrant, Defender: 0})
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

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
		c    func(giant model.ObjectID) model.Continuous
	}{
		{"two shields", func(giant model.ObjectID) model.Continuous {
			c := model.PreventTheNext(shieldText, 3, model.RecipientObject(giant))
			c.Replacements = append(c.Replacements, c.Replacements[0])
			return c
		}},
		{"a shield and a modification", func(giant model.ObjectID) model.Continuous {
			c := model.PreventTheNext(shieldText, 3, model.RecipientObject(giant))
			c.Objects = model.TheseObjects{giant}
			c.Mods = []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Toughness: 3})}}
			return c
		}},
		{"a shield and a rule", func(giant model.ObjectID) model.Continuous {
			c := model.PreventTheNext(shieldText, 3, model.RecipientObject(giant))
			c.Rules = []model.ScopedRulesMod{{Mod: model.CostLess(1, func(v model.View, c model.AnnouncedCasting) bool { return c.Player == v.You() })}}
			return c
		}},
		{"a negative shield", func(giant model.ObjectID) model.Continuous {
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
func orderingThenPreventing(asked *[]choices.Choice, other string, shieldFirst []int, answers ...[]int) engine.Chooser {
	var ordered int
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionApplyReplacement {
			first := other
			if slices.Contains(shieldFirst, ordered) {
				first = shieldText
			}
			ordered++
			return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Text == first })}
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
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 1, "Twinflame Tyrant")
	attacks := make([]model.Attack, len(creatures))
	for i, name := range creatures {
		attacks[i] = model.Attack{Attacker: engine.PutOntoBattlefield(g, 1, name), Defender: 0}
	}
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetPlayer(0))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, attacks...)
	mustPassUntil(t, g, 2, model.StepEndOfCombat)
	return g
}

// offeredAmounts returns the amounts of the options of each choice.
func offeredAmounts(asked []choices.Choice) [][]int {
	amounts := make([][]int, len(asked))
	for i, c := range asked {
		for _, o := range c.Options {
			amounts[i] = append(amounts[i], o.Number)
		}
	}
	return amounts
}
