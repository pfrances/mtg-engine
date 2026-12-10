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
// and player 1 attacks them with Hill Giant, then Twinflame Tyrant (3 power each). The two effects apply to each damage. Player 0 orders them for the Giant's, the shield first,
// which prevents its 3 damage and is used up; then only the doubling applies to the Tyrant's, which player 0 isn't asked to order, and which is dealt as 6.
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

	if want := [][]string{{doubleText, shieldText}}; !reflect.DeepEqual(offered, want) {
		t.Errorf("effects offered to order = %q, want %q: once used up, the shield is no longer one", offered, want)
	}
	if got, want := g.Life(0), life-6; got != want {
		t.Errorf("Life(0) = %d, want %d: the Giant's damage prevented, the Tyrant's doubled", got, want)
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
