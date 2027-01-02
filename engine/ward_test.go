package engine_test

// Ward (702.21a): "Whenever this permanent becomes the target of a spell or ability an opponent controls, counter that spell or ability unless that player pays [cost]."
// Phyrexian Fleshgorger: "Ward—Pay life equal to this creature's power." Harmonious Grovestrider: "Ward {2}".

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// TestRule702_21a_FleshgorgersWardCountersASpellWhoseControllerCantPayTheLife checks 702.21a, 119.4: Swords to Plowshares targets player 0's 7/5 Phyrexian Fleshgorger,
// whose ward triggers; player 1, at 5 life, can't pay 7 life, so Swords to Plowshares is countered and Fleshgorger stays.
func TestRule702_21a_FleshgorgersWardCountersASpellWhoseControllerCantPayTheLife(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	fleshgorger := engine.PutOntoBattlefield(g, 0, "Phyrexian Fleshgorger")
	engine.SetLife(g, 1, 5)
	mustPass(t, g, 0) // player 1 receives priority
	mustSwordsAt(t, g, 1, fleshgorger)

	if got, want := names(g, g.Stack()), []string{"Swords to Plowshares", "Phyrexian Fleshgorger"}; !slices.Equal(got, want) {
		t.Fatalf("Stack() = %q, want %q: the ward ability above the spell", got, want)
	}
	resolveStack(t, g)
	if !controls(g, 0, fleshgorger) {
		t.Errorf("Permanents(0) = %q, want Phyrexian Fleshgorger", permanentNames(g, 0))
	}
	if got, want := names(g, g.Graveyard(1)), []string{"Swords to Plowshares"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q: countered", got, want)
	}
	if got := g.Life(1); got != 5 {
		t.Errorf("Life(1) = %d, want 5", got)
	}
}

// TestRule702_21a_FleshgorgersWardIsPaidWithLifeEqualToItsPower checks 702.21a, 119.4: player 1, at 20 life, pays the 7 life Phyrexian Fleshgorger's ward asks for,
// so Swords to Plowshares resolves: Fleshgorger is exiled and player 0 gains 7 life.
func TestRule702_21a_FleshgorgersWardIsPaidWithLifeEqualToItsPower(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	fleshgorger := engine.PutOntoBattlefield(g, 0, "Phyrexian Fleshgorger")
	engine.SetLife(g, 1, 20)
	life := g.Life(0)
	mustPass(t, g, 0)
	mustSwordsAt(t, g, 1, fleshgorger)
	resolveStack(t, g)

	if got := g.Life(1); got != 13 {
		t.Errorf("Life(1) = %d, want 13: 7 life paid for ward", got)
	}
	if got, want := names(g, g.Exile()), []string{"Phyrexian Fleshgorger"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
	if got, want := g.Life(0), life+7; got != want {
		t.Errorf("Life(0) = %d, want %d", got, want)
	}
}

// TestRule602_2b_ATargetOfAnActivatedAbilityBecomesItsTarget checks 602.2b, 601.2c, 702.21a: player 0 activates the ability of Drana, Kalastria Bloodchief,
// "Target creature gets -0/-X until end of turn and Drana gets +X/+0 until end of turn", targeting player 1's Phyrexian Fleshgorger, whose ward triggers;
// at 5 life they can't pay 7, so the ability is countered.
func TestRule602_2b_ATargetOfAnActivatedAbilityBecomesItsTarget(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	fleshgorger := engine.PutOntoBattlefield(g, 1, "Phyrexian Fleshgorger")
	drana := engine.PutOntoBattlefield(g, 0, dranaBloodchief)
	engine.SetLife(g, 0, 5)
	addManaToPlayer0(g, B, B, B)
	if err := g.ActivateAbility(0, drana, dranasAbility, engine.CastChoices{X: 1, Targets: oneEach(model.TargetObject(fleshgorger))}); err != nil {
		t.Fatalf("ActivateAbility(0, Drana, X=1) returned unexpected error: %v", err)
	}

	if got, want := names(g, g.Stack()), []string{dranaBloodchief, "Phyrexian Fleshgorger"}; !slices.Equal(got, want) {
		t.Fatalf("Stack() = %q, want %q: the ward ability above Drana's", got, want)
	}
	resolveStack(t, g)
	if o, _ := g.Object(drana); o.Power != 4 {
		t.Errorf("Drana's power = %d, want 4: the ability was countered", o.Power)
	}
}

// TestRule608_2h_PrototypedFleshgorgersWardAsksForItsPowerAsItResolves checks 702.21a, 608.2h, 719.3b and the ruling of 2022-10-14 on Phyrexian Fleshgorger:
// the life its ward asks for is its power as the ability resolves, 3 for a prototyped Fleshgorger.
func TestRule608_2h_PrototypedFleshgorgersWardAsksForItsPowerAsItResolves(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	card := engine.PutInHand(g, 0, "Phyrexian Fleshgorger")[0]
	mustCastID(t, g, 0, card, engine.CastChoices{Way: spellcast.Way{Form: model.FormPrototyped}}, B, B, B)
	resolveStack(t, g)
	fleshgorger := lastIn(g.Permanents(0))
	engine.SetLife(g, 1, 20)
	mustPass(t, g, 0)
	mustSwordsAt(t, g, 1, fleshgorger)
	resolveStack(t, g)

	if got := g.Life(1); got != 17 {
		t.Errorf("Life(1) = %d, want 17: 3 life paid for the ward of a 3/3", got)
	}
	if got, want := names(g, g.Exile()), []string{"Phyrexian Fleshgorger"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
}

// TestRule702_21a_WardDoesntTriggerOnItsControllersOwnSpell checks 702.21a: player 0 targets their own Phyrexian Fleshgorger with Swords to Plowshares;
// ward triggers only on a spell or ability an opponent controls, so nothing goes on the stack above the spell.
func TestRule702_21a_WardDoesntTriggerOnItsControllersOwnSpell(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	fleshgorger := engine.PutOntoBattlefield(g, 0, "Phyrexian Fleshgorger")
	mustSwordsAt(t, g, 0, fleshgorger)

	if got, want := names(g, g.Stack()), []string{"Swords to Plowshares"}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %q, want %q", got, want)
	}
}

// TestRule702_21a_GrovestridersWardCountersASpellWhoseControllerCantPayTheMana checks 702.21a, 604.3: Harmonious Grovestrider has ward {2}.
// Player 1 casts Swords to Plowshares at it with {W} only, so they can't pay {2}, and Swords to Plowshares is countered.
func TestRule702_21a_GrovestridersWardCountersASpellWhoseControllerCantPayTheMana(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	for range 3 {
		engine.PutOntoBattlefield(g, 0, "Forest")
	}
	grovestrider := engine.PutOntoBattlefield(g, 0, "Harmonious Grovestrider")
	wantPower(t, g, grovestrider, 3, 3, "Harmonious Grovestrider with three lands")
	if !engine.HasKeyword(g, grovestrider, model.KeywordWard) {
		t.Error("HasKeyword(Harmonious Grovestrider, KeywordWard) = false, want true")
	}
	mustPass(t, g, 0)
	mustSwordsAt(t, g, 1, grovestrider)
	resolveStack(t, g)

	if !controls(g, 0, grovestrider) {
		t.Errorf("Permanents(0) = %q, want Harmonious Grovestrider: player 1 couldn't pay {2}", permanentNames(g, 0))
	}
	if got, want := names(g, g.Graveyard(1)), []string{"Swords to Plowshares"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q: countered", got, want)
	}
}

// TestRule702_21a_GrovestridersWardIsPaidWithMana checks 702.21a, 117.1d: player 1, with two Plains, pays the {2} of Harmonious Grovestrider's ward as it resolves,
// and Swords to Plowshares exiles Grovestrider.
func TestRule702_21a_GrovestridersWardIsPaidWithMana(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Forest")
	grovestrider := engine.PutOntoBattlefield(g, 0, "Harmonious Grovestrider")
	plains := []model.ObjectID{engine.PutOntoBattlefield(g, 1, "Plains"), engine.PutOntoBattlefield(g, 1, "Plains")}
	mustPass(t, g, 0)
	mustSwordsAt(t, g, 1, grovestrider)
	resolveStack(t, g)

	if controls(g, 0, grovestrider) {
		t.Errorf("Permanents(0) = %q, want no Harmonious Grovestrider: player 1 paid {2}", permanentNames(g, 0))
	}
	for _, id := range plains {
		if tapped, _ := g.IsTapped(id); !tapped {
			t.Errorf("IsTapped(Plains %d) = false, want true: tapped for ward's {2}", id)
		}
	}
}

// TestRule702_21a_WardCountersAnAbilityThatTargetsItsPermanent checks 702.21a, 701.6a: player 1 casts Opt, and their Hullbreaker Horror's trigger targets Phyrexian Fleshgorger.
// Player 1, at 5 life, can't pay 7 life, so the trigger is countered and Fleshgorger stays. The Horror's own triggered ability is no ward.
func TestRule702_21a_WardCountersAnAbilityThatTargetsItsPermanent(t *testing.T) {
	t.Parallel()

	var fleshgorger model.ObjectID
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionChooseMode {
			return []int{0} // "Return target nonland permanent to its owner's hand."
		}
		if c.Purpose.Action == model.ActionTarget {
			return indexes(c, fleshgorger)
		}
		return nil
	}})
	fleshgorger = engine.PutOntoBattlefield(g, 0, "Phyrexian Fleshgorger")
	horror := engine.PutOntoBattlefield(g, 1, "Hullbreaker Horror")
	if engine.HasKeyword(g, horror, model.KeywordWard) {
		t.Error("HasKeyword(Hullbreaker Horror, KeywordWard) = true, want false")
	}
	engine.SetLife(g, 1, 5)
	mustPass(t, g, 0)
	mustCastWith(t, g, 1, "Opt", engine.CastChoices{}, model.ColorBlue)
	if got, want := names(g, g.Stack()), []string{"Opt", "Hullbreaker Horror", "Phyrexian Fleshgorger"}; !slices.Equal(got, want) {
		t.Fatalf("Stack() = %q, want %q: the ward ability above the Horror's", got, want)
	}
	resolveStack(t, g)

	if !controls(g, 0, fleshgorger) {
		t.Errorf("Permanents(0) = %q, want Phyrexian Fleshgorger: the Horror's ability was countered", permanentNames(g, 0))
	}
}

// TestRule113_7a_WardOnTheStackCountersAfterItsPermanentLosesWard checks 113.7a, 608.2h: with Phyrexian Fleshgorger's ward ability on the stack, player 0 casts Dress Down,
// and Fleshgorger loses all abilities. The ward ability exists on its own and still resolves: player 1, at 5 life, can't pay 7 life, so Swords to Plowshares is countered.
func TestRule113_7a_WardOnTheStackCountersAfterItsPermanentLosesWard(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	fleshgorger := engine.PutOntoBattlefield(g, 0, "Phyrexian Fleshgorger")
	engine.SetLife(g, 1, 5)
	mustPass(t, g, 0)
	mustSwordsAt(t, g, 1, fleshgorger)
	for range 3 {
		mustPass(t, g, g.WaitsOn().Player) // players 1 to 3 pass, and player 0 receives priority with the ward ability on the stack
	}
	mustCastWith(t, g, 0, "Dress Down", engine.CastChoices{}, model.ColorBlue, model.ColorColorless)
	resolveStack(t, g)

	if !controls(g, 0, fleshgorger) {
		t.Errorf("Permanents(0) = %q, want Phyrexian Fleshgorger", permanentNames(g, 0))
	}
	if got, want := names(g, g.Graveyard(1)), []string{"Swords to Plowshares"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q: countered", got, want)
	}
}

// TestRule613_1f_FleshgorgerWithoutAbilitiesHasNoWard checks 613.1f, 702.21a: under Dress Down, Phyrexian Fleshgorger has no ward, so nothing triggers as Swords to Plowshares targets it.
func TestRule613_1f_FleshgorgerWithoutAbilitiesHasNoWard(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	fleshgorger := engine.PutOntoBattlefield(g, 0, "Phyrexian Fleshgorger")
	engine.PutOntoBattlefield(g, 0, "Dress Down")
	mustPass(t, g, 0)
	mustSwordsAt(t, g, 1, fleshgorger)

	if got, want := names(g, g.Stack()), []string{"Swords to Plowshares"}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %q, want %q", got, want)
	}
	if engine.HasKeyword(g, fleshgorger, model.KeywordWard) {
		t.Error("HasKeyword(Phyrexian Fleshgorger, KeywordWard) = true, want false: under Dress Down")
	}
}

// TestRule613_1f_AGrantedWardTriggers checks 613.1f, 613.4c, 702.21a: Coppercoat Vanguard has Youthful Knight, another Human, be 3/1 with ward {1}.
// Player 1 casts Swords to Plowshares at the Knight with {W} only, can't pay {1}, and Swords to Plowshares is countered.
func TestRule613_1f_AGrantedWardTriggers(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	knight, _ := knightWithVanguards(g, 1)
	wantPower(t, g, knight, 3, 1, "Youthful Knight with Coppercoat Vanguard")
	if !engine.HasKeyword(g, knight, model.KeywordWard) {
		t.Error("HasKeyword(Youthful Knight, KeywordWard) = false, want true")
	}
	mustPass(t, g, 0)
	mustSwordsAt(t, g, 1, knight)
	if got, want := names(g, g.Stack()), []string{"Swords to Plowshares", "Youthful Knight"}; !slices.Equal(got, want) {
		t.Fatalf("Stack() = %q, want %q: the ward ability above the spell", got, want)
	}
	resolveStack(t, g)

	if !controls(g, 0, knight) {
		t.Errorf("Permanents(0) = %q, want Youthful Knight: player 1 couldn't pay {1}", permanentNames(g, 0))
	}
}

// TestRule613_1f_CoppercoatVanguardHasNoWardItself checks 613.1f, 702.21a: Coppercoat Vanguard gives ward to each other Human only,
// so Swords to Plowshares at it triggers nothing and exiles it.
func TestRule613_1f_CoppercoatVanguardHasNoWardItself(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	_, vanguards := knightWithVanguards(g, 1)
	if engine.HasKeyword(g, vanguards[0], model.KeywordWard) {
		t.Error("HasKeyword(Coppercoat Vanguard, KeywordWard) = true, want false")
	}
	mustPass(t, g, 0)
	mustSwordsAt(t, g, 1, vanguards[0])
	if got, want := names(g, g.Stack()), []string{"Swords to Plowshares"}; !slices.Equal(got, want) {
		t.Errorf("Stack() = %q, want %q", got, want)
	}
	resolveStack(t, g)

	if controls(g, 0, vanguards[0]) {
		t.Errorf("Permanents(0) = %q, want no Coppercoat Vanguard", permanentNames(g, 0))
	}
}

// TestRule113_7a_GrantedWardOnTheStackCountersAfterItsGranterLeaves checks 113.7a and the ruling of 2023-05-12 on Coppercoat Vanguard: with the ward ability
// of Youthful Knight on the stack, player 1 exiles Coppercoat Vanguard with another Swords to Plowshares. The ward ability still asks for {1}; player 1 can't pay,
// so the Swords to Plowshares that targets the Knight is countered.
func TestRule113_7a_GrantedWardOnTheStackCountersAfterItsGranterLeaves(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	knight, vanguards := knightWithVanguards(g, 1)
	mustPass(t, g, 0)
	mustSwordsAt(t, g, 1, knight)
	mustSwordsAt(t, g, 1, vanguards[0])
	resolveStack(t, g)

	if controls(g, 0, vanguards[0]) {
		t.Errorf("Permanents(0) = %q, want no Coppercoat Vanguard", permanentNames(g, 0))
	}
	if !controls(g, 0, knight) {
		t.Errorf("Permanents(0) = %q, want Youthful Knight: ward countered the Swords to Plowshares that targets it", permanentNames(g, 0))
	}
}

// TestRule113_2c_EachInstanceOfWardTriggers checks 113.2c, 702.21a: two Coppercoat Vanguards give Youthful Knight two instances of ward {1}, which trigger each.
// With one Plains, player 1 pays one, and the other counters Swords to Plowshares.
func TestRule113_2c_EachInstanceOfWardTriggers(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	knight, _ := knightWithVanguards(g, 2)
	plains := engine.PutOntoBattlefield(g, 1, "Plains")
	mustPass(t, g, 0)
	mustSwordsAt(t, g, 1, knight)
	if got, want := names(g, g.Stack()), []string{"Swords to Plowshares", "Youthful Knight", "Youthful Knight"}; !slices.Equal(got, want) {
		t.Fatalf("Stack() = %q, want %q: two ward abilities", got, want)
	}
	resolveStack(t, g)

	if tapped, _ := g.IsTapped(plains); !tapped {
		t.Error("IsTapped(Plains) = false, want true: tapped for a ward's {1}")
	}
	if !controls(g, 0, knight) {
		t.Errorf("Permanents(0) = %q, want Youthful Knight: the unpaid ward countered Swords to Plowshares", permanentNames(g, 0))
	}
}

// TestRule113_2c_EachInstanceOfWardIsPaid checks 113.2c, 702.21a: with two Plains, player 1 pays both instances of ward {1} that two Coppercoat Vanguards give Youthful Knight,
// and Swords to Plowshares exiles the 4/1 Knight: player 0 gains 4 life.
func TestRule113_2c_EachInstanceOfWardIsPaid(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	knight, _ := knightWithVanguards(g, 2)
	plains := []model.ObjectID{engine.PutOntoBattlefield(g, 1, "Plains"), engine.PutOntoBattlefield(g, 1, "Plains")}
	life := g.Life(0)
	mustPass(t, g, 0)
	mustSwordsAt(t, g, 1, knight)
	resolveStack(t, g)

	for _, id := range plains {
		if tapped, _ := g.IsTapped(id); !tapped {
			t.Errorf("IsTapped(Plains %d) = false, want true: tapped for a ward's {1}", id)
		}
	}
	if controls(g, 0, knight) {
		t.Errorf("Permanents(0) = %q, want no Youthful Knight: player 1 paid both wards", permanentNames(g, 0))
	}
	if got, want := g.Life(0), life+4; got != want {
		t.Errorf("Life(0) = %d, want %d: the Knight's power is 4", got, want)
	}
}

// knightWithVanguards puts Youthful Knight and n Coppercoat Vanguards, "Each other Human you control gets +1/+0 and has ward {1}.",
// onto the battlefield under player 0's control, and returns the Knight and the Vanguards.
func knightWithVanguards(g *engine.Game, n int) (model.ObjectID, []model.ObjectID) {
	knight := engine.PutOntoBattlefield(g, 0, "Youthful Knight")
	var vanguards []model.ObjectID
	for range n {
		vanguards = append(vanguards, engine.PutOntoBattlefield(g, 0, "Coppercoat Vanguard"))
	}
	return knight, vanguards
}

// mustSwordsAt has player p, who has priority, cast Swords to Plowshares at the permanent with {W} they add for it.
func mustSwordsAt(t *testing.T, g *engine.Game, p model.PlayerID, target model.ObjectID) {
	t.Helper()

	mustCastWith(t, g, p, "Swords to Plowshares", engine.CastChoices{Targets: oneEach(model.TargetObject(target))}, W)
}
