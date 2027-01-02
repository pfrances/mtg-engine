package engine_test

// Damage that would be dealt, as the replacement and prevention effects that apply to it modify it (120.4b, 614.2, 615, 616.1).

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

const (
	doubleText = "If a source you control would deal damage to an opponent or a permanent an opponent controls, it deals double that damage instead."
	eerieText  = "Prevent all damage that would be dealt to you and creatures you control this turn by creatures."
)

// replacementChoices returns a chooser that records the players asked which replacement or prevention effect applies next, with the texts of the effects offered,
// and has each choose the one pick returns, by index.
func replacementChoices(asked *[]model.PlayerID, offered *[][]string, pick func(texts []string) int) engine.Chooser {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionApplyReplacement {
			return nil
		}
		texts := make([]string, len(c.Options))
		for i, o := range c.Options {
			texts[i] = o.Text
		}
		*asked, *offered = append(*asked, c.Player), append(*offered, texts)
		return []int{pick(texts)}
	}}
}

// castEerieInterference has player p cast Eerie Interference and lets it resolve.
func castEerieInterference(t *testing.T, g *engine.Game, p model.PlayerID) {
	t.Helper()

	mustCastWith(t, g, p, "Eerie Interference", engine.CastChoices{}, model.ColorColorless, model.ColorColorless, W)
	resolveStack(t, g)
}

// TestRule615_1_EerieInterferencePreventsTheDamageCreaturesWouldDealToItsCastersCreatures checks 615.1, 510.2, 120.3e: player 0 casts Eerie Interference,
// then attacks with Grizzly Bears (2/2), which player 1's Hill Giant (3/3) blocks. The Giant's damage to the Bears, a creature player 0 controls, is prevented,
// and the Bears' damage to the Giant, a creature player 0 doesn't control, isn't.
func TestRule615_1_EerieInterferencePreventsTheDamageCreaturesWouldDealToItsCastersCreatures(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	castEerieInterference(t, g, 0)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
	passAll(g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: giant, Attacker: bears})
	mustPassUntil(t, g, 1, model.StepEndOfCombat)

	if !controls(g, 0, bears) || g.Damage(bears) != 0 {
		t.Errorf("Grizzly Bears on the battlefield = %v with %d damage, want there with none: the Giant's damage is prevented", controls(g, 0, bears), g.Damage(bears))
	}
	if got := g.Damage(giant); got != 2 {
		t.Errorf("Damage(Hill Giant) = %d, want 2: damage dealt to player 1's creature isn't prevented", got)
	}
}

// TestRule611_2c_EerieInterferenceCoversTheCreaturesItsCasterControlsAsDamageWouldBeDealt checks 611.2c, 615.1, 616.1: Eerie Interference changes no object's
// characteristics, so the creatures it covers are those its caster controls as the damage would be dealt, not as it resolved. On player 1's turn, player 1 casts
// Act of Treason on player 0's Grizzly Bears, then player 0 casts Eerie Interference, and the Bears attack player 0, whose Hill Giant blocks them. The Giant's damage
// to the Bears, which player 1 controls, isn't prevented, and they die; theirs to the Giant is.
func TestRule611_2c_EerieInterferenceCoversTheCreaturesItsCasterControlsAsDamageWouldBeDealt(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustCastWith(t, g, 1, "Act of Treason", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, model.ColorColorless, model.ColorColorless, R)
	resolveStack(t, g)
	mustPassToPlayer(t, g, 0)
	castEerieInterference(t, g, 0)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 0})
	passAll(g)
	mustDeclareBlockers(t, g, 0, model.Block{Blocker: giant, Attacker: bears})
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

	if got := names(g, g.Graveyard(0)); !slices.Contains(got, "Grizzly Bears") {
		t.Errorf("Graveyard(0) = %q, want the Grizzly Bears, dealt 3 damage under player 1's control", got)
	}
	if got := g.Damage(giant); got != 0 {
		t.Errorf("Damage(Hill Giant) = %d, want 0: player 0 controls it", got)
	}
}

// TestRule615_6_PreventedDamageHasNoResults checks 615.6, 120.3, 702.15b, 702.90b, 702.164c: on player 1's turn, player 0 casts Eerie Interference; player 1 then attacks
// player 0 with Vampire Nighthawk (lifelink), Glistener Elf (infect) and Pestilent Syphoner (toxic 1). Their damage to player 0 is prevented, so it never happens:
// player 0 loses no life and gets no poison counter, and player 1 gains no life.
func TestRule615_6_PreventedDamageHasNoResults(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	nighthawk := engine.PutOntoBattlefield(g, 1, "Vampire Nighthawk")
	elf := engine.PutOntoBattlefield(g, 1, "Glistener Elf")
	syphoner := engine.PutOntoBattlefield(g, 1, "Pestilent Syphoner")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castEerieInterference(t, g, 0)
	lives := [2]int{g.Life(0), g.Life(1)}
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: nighthawk, Defender: 0}, model.Attack{Attacker: elf, Defender: 0}, model.Attack{Attacker: syphoner, Defender: 0})
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

	if got := [2]int{g.Life(0), g.Life(1)}; got != lives {
		t.Errorf("Life(0), Life(1) = %v, want %v: no damage dealt, no life lost or gained", got, lives)
	}
	if got := g.PoisonCounters(0); got != 0 {
		t.Errorf("PoisonCounters(0) = %d, want 0", got)
	}
}

// TestRule609_7b_EerieInterferencePreventsOnlyTheDamageOfCreatures checks 609.7b, 615.1: player 0 casts Eerie Interference, then player 1 casts Scorching Dragonfire
// at player 0's Giant Spider (2/4). Its source, an instant, isn't a creature, so its 3 damage is dealt.
func TestRule609_7b_EerieInterferencePreventsOnlyTheDamageOfCreatures(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	spider := engine.PutOntoBattlefield(g, 0, "Giant Spider")
	castEerieInterference(t, g, 0)
	mustPassToPlayer(t, g, 1)
	mustCastWith(t, g, 1, "Scorching Dragonfire", engine.CastChoices{Targets: oneEach(model.TargetObject(spider))}, model.ColorColorless, R)
	resolveStack(t, g)

	if got := g.Damage(spider); got != 3 {
		t.Errorf("Damage(Giant Spider) = %d, want 3: damage from an instant isn't prevented", got)
	}
}

// TestRule614_2_TwinflameTyrantDoublesOnlyItsControllersDamageToOpponents checks 614.2, 109.5: player 0 controls Twinflame Tyrant. Their Ancient Tomb deals them 2 damage,
// which isn't doubled. Scorching Dragonfire deals 3 damage to each of three Giant Spiders (2/4): player 0's at their own, which isn't doubled, player 1's at player 2's,
// whose source player 0 doesn't control, which isn't either, and player 0's at player 1's, which is doubled to 6, which kills it (exiled by the Dragonfire's own effect).
func TestRule614_2_TwinflameTyrantDoublesOnlyItsControllersDamageToOpponents(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Twinflame Tyrant")
	own := engine.PutOntoBattlefield(g, 0, "Giant Spider")
	ones := engine.PutOntoBattlefield(g, 1, "Giant Spider")
	twos := engine.PutOntoBattlefield(g, 2, "Giant Spider")
	tomb := engine.PutOntoBattlefield(g, 0, "Ancient Tomb")
	life := g.Life(0)
	if err := g.TapForMana(0, tomb, engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(0, Ancient Tomb) returned unexpected error: %v", err)
	}
	if got, want := g.Life(0), life-2; got != want {
		t.Errorf("Life(0) = %d, want %d: Ancient Tomb's damage to its controller isn't doubled", got, want)
	}
	scorch(t, g, own)
	mustPassToPlayer(t, g, 1)
	mustCastWith(t, g, 1, "Scorching Dragonfire", engine.CastChoices{Targets: oneEach(model.TargetObject(twos))}, model.ColorColorless, R)
	resolveStack(t, g)
	scorch(t, g, ones)

	if got := [2]int{g.Damage(own), g.Damage(twos)}; got != [2]int{3, 3} {
		t.Errorf("Damage of player 0's and player 2's Giant Spiders = %v, want [3 3]: neither doubled", got)
	}
	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Giant Spider"}) || controls(g, 1, ones) {
		t.Errorf("Exile() = %q, want player 1's Giant Spider, dealt 6 damage", got)
	}
}

// TestRule614_2_TwinflameTyrantDoublesTheDamageAndItsResults checks 614.2, 120.3, 702.15b, 702.90b: player 0 controls Twinflame Tyrant and attacks player 1
// with Vampire Nighthawk (2/3 lifelink) and Glistener Elf (1/1 infect). The damage each would deal player 1, an opponent, is doubled, and its results follow the damage dealt:
// player 1 loses 4 life and gets 2 poison counters, and player 0 gains 4 life.
func TestRule614_2_TwinflameTyrantDoublesTheDamageAndItsResults(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Twinflame Tyrant")
	nighthawk := engine.PutOntoBattlefield(g, 0, "Vampire Nighthawk")
	elf := engine.PutOntoBattlefield(g, 0, "Glistener Elf")
	lives := [2]int{g.Life(0), g.Life(1)}
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: nighthawk, Defender: 1}, model.Attack{Attacker: elf, Defender: 1})
	mustPassUntil(t, g, 1, model.StepEndOfCombat)

	if got, want := [2]int{g.Life(0), g.Life(1)}, [2]int{lives[0] + 4, lives[1] - 4}; got != want {
		t.Errorf("Life(0), Life(1) = %v, want %v: 4 damage dealt by a source with lifelink", got, want)
	}
	if got := g.PoisonCounters(1); got != 2 {
		t.Errorf("PoisonCounters(1) = %d, want 2: 2 damage dealt by a source with infect", got)
	}
}

// TestRule616_1e_TheAffectedPlayerOrdersPreventionWithTheOtherReplacementEffects checks 616.1, 616.1e, 615.1: on player 1's turn, player 0 casts Eerie Interference,
// and player 1 attacks player 0 with Twinflame Tyrant. Both Twinflame Tyrant's effect and Eerie Interference's apply to its damage, so player 0, the affected player,
// chooses which applies first, among the two; either way none is dealt.
func TestRule616_1e_TheAffectedPlayerOrdersPreventionWithTheOtherReplacementEffects(t *testing.T) {
	t.Parallel()

	var asked []model.PlayerID
	var offered [][]string
	g := newThreePlayerGame(t, replacementChoices(&asked, &offered, func([]string) int { return 0 }))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	tyrant := engine.PutOntoBattlefield(g, 1, "Twinflame Tyrant")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castEerieInterference(t, g, 0)
	life := g.Life(0)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: tyrant, Defender: 0})
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

	if want := []model.PlayerID{0}; !slices.Equal(asked, want) {
		t.Errorf("players asked which effect applies first = %v, want %v", asked, want)
	}
	if want := [][]string{{doubleText, eerieText}}; !reflect.DeepEqual(offered, want) {
		t.Errorf("effects offered = %q, want %q", offered, want)
	}
	if got := g.Life(0); got != life {
		t.Errorf("Life(0) = %d, want %d: the damage is prevented", got, life)
	}
}

// TestRule616_1_TheDefendingPlayersOrderTheEffectsOnTheirCombatDamageInAPNAPOrder checks 616.1, 101.4, 510.2: in player 0's turn, players 1 and 2 each cast
// Eerie Interference, and player 0, who controls Twinflame Tyrant, attacks player 2 with Grizzly Bears, then player 1 with Hill Giant. Each defending player orders
// the two effects on the damage dealt to them, all of it at once, player 1 before player 2, whatever the order of the attacks.
func TestRule616_1_TheDefendingPlayersOrderTheEffectsOnTheirCombatDamageInAPNAPOrder(t *testing.T) {
	t.Parallel()

	var asked []model.PlayerID
	var offered [][]string
	g := newThreePlayerGame(t, replacementChoices(&asked, &offered, func([]string) int { return 0 }))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, "Twinflame Tyrant")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	for _, p := range []model.PlayerID{1, 2} {
		mustPassToPlayer(t, g, p)
		castEerieInterference(t, g, p)
	}
	lives := [2]int{g.Life(1), g.Life(2)}
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 2}, model.Attack{Attacker: giant, Defender: 1})
	mustPassUntil(t, g, 1, model.StepEndOfCombat)

	if want := []model.PlayerID{1, 2}; !slices.Equal(asked, want) {
		t.Errorf("players asked which effect applies first = %v, want %v", asked, want)
	}
	if got := [2]int{g.Life(1), g.Life(2)}; got != lives {
		t.Errorf("Life(1), Life(2) = %v, want %v: the damage is prevented", got, lives)
	}
}

// TestRule707_2_ACopyOfTwinflameTyrantDoublesTheDamage checks 707.2, 614.2: player 0's Chameleon, Master of Disguise enters as a copy of their Twinflame Tyrant,
// which is then exiled by Swords to Plowshares. The copy has the Tyrant's ability: Scorching Dragonfire's 3 damage to player 1's Giant Spider (2/4) is doubled, which kills it.
func TestRule707_2_ACopyOfTwinflameTyrantDoublesTheDamage(t *testing.T) {
	t.Parallel()

	var of model.ObjectID
	g := mustNewGameInMainPhaseWith(t, copyChooser(&of))
	of = engine.PutOntoBattlefield(g, 0, "Twinflame Tyrant")
	mustEnterChameleon(t, g)
	mustCastWith(t, g, 0, "Swords to Plowshares", engine.CastChoices{Targets: oneEach(model.TargetObject(of))}, W)
	resolveStack(t, g)
	spider := engine.PutOntoBattlefield(g, 1, "Giant Spider")

	scorch(t, g, spider)

	if controls(g, 1, spider) {
		t.Errorf("Giant Spider on the battlefield with %d damage, want it dealt 6 and exiled", g.Damage(spider))
	}
}

// TestRule120_8_ZeroDamageIsNoEventToReplace checks 120.8, 616.1: player 0's Liliana, the Last Hope gives player 1's Grizzly Bears -2/-1. On player 1's turn,
// player 1 controls Twinflame Tyrant, player 0 casts Eerie Interference, and the Bears (0/1) attack player 0: they would deal no damage, so there is no event the two effects
// apply to, and player 0 isn't asked to order them.
func TestRule120_8_ZeroDamageIsNoEventToReplace(t *testing.T) {
	t.Parallel()

	var asked []model.PlayerID
	var offered [][]string
	g := newThreePlayerGame(t, replacementChoices(&asked, &offered, func([]string) int { return 0 }))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	liliana := putWalker(g, 0, "Liliana, the Last Hope", 3)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 1, "Twinflame Tyrant")
	if err := g.ActivateAbility(0, liliana, 0, engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}); err != nil {
		t.Fatalf("ActivateAbility(0, Liliana, 0) returned unexpected error: %v", err)
	}
	resolveStack(t, g)
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castEerieInterference(t, g, 0)
	life := g.Life(0)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 0})
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

	if len(asked) != 0 || g.Life(0) != life {
		t.Errorf("players asked to order effects = %v, Life(0) = %d, want none asked and %d", asked, g.Life(0), life)
	}
}

// TestRule615_12_StompMakesDamageUnpreventableForTheTurn checks 615.12, 614.17: on player 1's turn, player 0 casts Eerie Interference; player 1 then casts Stomp,
// Bonecrusher Giant's Adventure, at player 0: "Damage can't be prevented this turn. Stomp deals 2 damage to any target." Player 1's Grizzly Bears then attack player 0:
// Eerie Interference applies to their damage, but prevents none of it. Player 0 loses 4 life in all.
func TestRule615_12_StompMakesDamageUnpreventableForTheTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castEerieInterference(t, g, 0)
	life := g.Life(0)
	mustCastWith(t, g, 1, "Bonecrusher Giant", engine.CastChoices{Way: spellcast.Way{Form: model.FormAdventure}, Targets: oneEach(model.TargetPlayer(0))},
		model.ColorColorless, R)
	resolveStack(t, g)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 0})
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

	if got, want := g.Life(0), life-4; got != want {
		t.Errorf("Life(0) = %d, want %d: Stomp's 2 damage and the Bears' 2, which can't be prevented", got, want)
	}
}

// TestRule615_6_NoEffectIsLeftToApplyOnceAllTheDamageIsPrevented checks 615.6, 616.1f, 120.8: on player 1's turn, player 1 controls two Twinflame Tyrants, player 0 casts
// Eerie Interference, and one Tyrant attacks player 0. Player 0 orders the three effects and applies Eerie Interference first: all the damage is prevented, so it never happens,
// and no effect is left to apply to it. Player 0 is asked once, and loses no life.
func TestRule615_6_NoEffectIsLeftToApplyOnceAllTheDamageIsPrevented(t *testing.T) {
	t.Parallel()

	var asked []model.PlayerID
	var offered [][]string
	g := newThreePlayerGame(t, replacementChoices(&asked, &offered, func(texts []string) int { return max(slices.Index(texts, eerieText), 0) }))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	tyrant := engine.PutOntoBattlefield(g, 1, "Twinflame Tyrant")
	engine.PutOntoBattlefield(g, 1, "Twinflame Tyrant")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castEerieInterference(t, g, 0)
	life := g.Life(0)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: tyrant, Defender: 0})
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

	if want := [][]string{{doubleText, doubleText, eerieText}}; !reflect.DeepEqual(offered, want) {
		t.Errorf("effects offered to order = %q, want %q: once all the damage is prevented, there is no event left to replace", offered, want)
	}
	if got := g.Life(0); got != life {
		t.Errorf("Life(0) = %d, want %d", got, life)
	}
}

// TestRule614_2_TwinflameTyrantDoublesTheDamageOfWhatItsControllerControls checks 614.2, 109.5: Twinflame Tyrant reads who controls the source and the Tyrant as the damage
// would be dealt. Player 0 casts Act of Treason on player 1's creature and attacks player 1 with it: their 3 damage is doubled to 6.
func TestRule614_2_TwinflameTyrantDoublesTheDamageOfWhatItsControllerControls(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		// taken is player 1's creature player 0 gains control of and attacks with, beside player 0's own Twinflame Tyrant if tyrant.
		taken  string
		tyrant bool
	}{
		{name: "source_under_control_gained", taken: "Hill Giant", tyrant: true},
		{name: "tyrant_under_control_gained", taken: "Twinflame Tyrant"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameOfThreePlayersInMainPhase(t)
			if tt.tyrant {
				engine.PutOntoBattlefield(g, 0, "Twinflame Tyrant")
			}
			taken := engine.PutOntoBattlefield(g, 1, tt.taken)
			castActOfTreason(t, g, 0, taken)
			resolveStack(t, g)
			life := g.Life(1)
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: taken, Defender: 1})
			mustPassUntil(t, g, 1, model.StepEndOfCombat)

			if got, want := g.Life(1), life-6; got != want {
				t.Errorf("Life(1) = %d, want %d: the stolen creature's 3 damage doubled for player 0", got, want)
			}
		})
	}
}

// TestRule614_2_TwinflameTyrantReadsWhoControlsThePermanentDealtDamage checks 614.2, 109.5: player 0 controls Twinflame Tyrant, casts Act of Treason on player 1's
// Giant Spider (2/4), then Scorching Dragonfire at it. Player 0 controls it, so it isn't a permanent an opponent controls, whoever owns it: its 3 damage isn't doubled.
func TestRule614_2_TwinflameTyrantReadsWhoControlsThePermanentDealtDamage(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Twinflame Tyrant")
	spider := engine.PutOntoBattlefield(g, 1, "Giant Spider")
	castActOfTreason(t, g, 0, spider)
	resolveStack(t, g)

	scorch(t, g, spider)

	if !controls(g, 0, spider) || g.Damage(spider) != 3 {
		t.Errorf("Giant Spider under player 0's control = %v with %d damage, want there with 3, not doubled", controls(g, 0, spider), g.Damage(spider))
	}
}

// TestCreateRefusesAScopedDamageCantBePrevented checks that the engine reads "damage can't be prevented" (615.12) of all damage only, as decided in #107:
// a rule about some sources would read its scope with the sources off the battlefield a static covers (609.7c), which no catalog card needs. Create panics at a resolution's
// scoped rule, a bug in the card (ADR 0001), as Check rejects a static ability's. No card of the catalog makes it, so only a direct call reaches it.
func TestCreateRefusesAScopedDamageCantBePrevented(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")

	defer func() {
		if recover() == nil {
			t.Error("Create with a DamageCantBePrevented about creatures didn't panic, want a panic")
		}
	}()
	engine.Create(g, giant, 0, model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{
		Scope: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}, Mod: model.DamageCantBePrevented{},
	}}})
}

// TestCreateRefusesAReplacementThatIsNoneOrWatchesItself checks that a resolution's replacement effect is one, about the objects its Affected names (#107): an empty one, and one
// with This, a static ability's own object, are bugs in the card, at which Create panics (ADR 0001). No card of the catalog makes either, so only a direct call reaches them.
func TestCreateRefusesAReplacementThatIsNoneOrWatchesItself(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		replacement model.ScopedReplacement
		want        string
	}{
		"none":           {replacement: model.ScopedReplacement{}, want: "that is none"},
		"watches itself": {replacement: model.ExileInsteadOfGraveyard().Effect.Replacements[0], want: "with This"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")

			defer func() {
				if got := fmt.Sprint(recover()); !strings.Contains(got, tc.want) {
					t.Errorf("Create panicked with %q, want a panic about a replacement %s", got, tc.want)
				}
			}()
			engine.Create(g, giant, 0, model.UntilEndOfTurn, model.Continuous{Replacements: []model.ScopedReplacement{tc.replacement}})
		})
	}
}

// TestRule615_5_TheAdditionalEffectOfAPreventionEffectTakesPlaceAfterTheDamageHasTriggeredAbilities checks 615.5: 1 damage is dealt to two creatures at once,
// that to one of them prevented and replaced with a +1/+1 counter. The other one's ability, which triggers on its damage if there is no such counter, sees none yet.
func TestRule615_5_TheAdditionalEffectOfAPreventionEffectTakesPlaceAfterTheDamageHasTriggeredAbilities(t *testing.T) {
	t.Parallel()

	shielded := model.Permanent(model.CopiableValues{
		Name: "Shielded", Types: model.NewTypeSet(model.CardTypeCreature), Toughness: 2,
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.PreventDamageAndThen(
			"If this creature would be dealt damage, prevent that damage and put a +1/+1 counter on it.",
			func(v model.View, d model.ProposedDamage) bool { return d.To == model.RecipientObject(v.Source()) },
			func(a model.AdditionalEffect, to model.Recipient, prevented int) {
				id, _ := to.Object()
				a.PutCounters(model.CounterKindPlusOnePlusOne, prevented, id)
			},
		)}}}}},
	})
	witness := model.Permanent(model.CopiableValues{
		Name: "Witness", Types: model.NewTypeSet(model.CardTypeCreature), Toughness: 2,
		Abilities: []model.Ability{model.Whenever(
			model.Each(func(v model.View, e model.DamageDealt) bool { return e.To == model.RecipientObject(v.Source()) }).
				If(func(v model.View, _ model.DamageDealt) bool {
					return !slices.ContainsFunc(v.Permanents(model.ObjectFilter{}), func(id model.ObjectID) bool {
						return v.Object(id).Counters.Of(model.CounterKindPlusOnePlusOne) > 0
					})
				}),
			model.Do(func(model.Ctx) {}),
		)},
	})
	spray := instant("Spray", model.Do(func(ctx model.Ctx) {
		ctx.Damage(ctx.Source(), 1, model.RecipientObjects(ctx.Permanents(model.ObjectFilter{})...)...)
	}))
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, shielded, witness, spray)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Spray"}, Library: engine.NewLibrary("Plains")},
			{Life: 20, Library: engine.NewLibrary("Plains")},
		},
		Battlefield: []engine.Permanent{{Card: "Shielded"}, {Card: "Witness"}},
	})
	mustCast(t, g, 0, "Spray")

	passAll(g)

	if got := len(g.Stack()); got != 1 {
		t.Errorf("len(Stack()) = %d, want 1: the Witness's ability has triggered", got)
	}
}

// TestRule615_13_TheAdditionalEffectTakesPlaceForEachRecipientOfDamageDealtAtOnce checks 615.5 and 615.13: 1 damage is dealt to two creatures at once, that to each
// prevented by one effect, which puts on each what was prevented of its own damage.
func TestRule615_13_TheAdditionalEffectTakesPlaceForEachRecipientOfDamageDealtAtOnce(t *testing.T) {
	t.Parallel()

	ward := model.Permanent(model.CopiableValues{
		Name: "Ward", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.PreventDamageAndThen(
			"If a creature would be dealt damage, prevent that damage and put that many +1/+1 counters on it.",
			func(_ model.View, d model.ProposedDamage) bool { _, ok := d.To.Object(); return ok },
			func(a model.AdditionalEffect, to model.Recipient, prevented int) {
				id, _ := to.Object()
				a.PutCounters(model.CounterKindPlusOnePlusOne, prevented, id)
			},
		)}}}}},
	})
	spray := instant("Spray", model.Do(func(ctx model.Ctx) {
		ctx.Damage(ctx.Source(), 1, model.RecipientObjects(ctx.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})...)...)
	}))
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, ward, spray, testCreature("Idle"))}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Spray"}, Library: engine.NewLibrary("Plains")},
			{Life: 20, Library: engine.NewLibrary("Plains")},
		},
		Battlefield: []engine.Permanent{{Card: "Ward"}, {Card: "Idle"}, {Card: "Idle"}},
	})
	mustCast(t, g, 0, "Spray")

	passAll(g)

	var got []int
	for _, id := range g.Permanents(0) {
		if o, _ := g.Object(id); o.Name == "Idle" {
			got = append(got, o.Counters.Of(model.CounterKindPlusOnePlusOne))
		}
	}
	if !slices.Equal(got, []int{1, 1}) {
		t.Errorf("+1/+1 counters on the creatures = %v, want 1 on each", got)
	}
}
