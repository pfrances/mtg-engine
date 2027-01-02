package engine_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// attackJace puts Grizzly Bears under player 1's control and Jace Beleren, with the loyalty, under player 0's, and has player 1 reach the declare attackers step of their turn.
func attackJace(t *testing.T, loyalty int) (g *engine.Game, bears, walker model.ObjectID) {
	t.Helper()

	g = newPlayerGame(t, 1, nil, jaceBeleren(), lightningStrikeCard())
	bears, walker = engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), putWalker(g, 0, jace, loyalty)
	mustReachDeclareAttackers(t, g)
	return g, bears, walker
}

// TestRule510_1b_AnUnblockedAttackerDamagesThePlaneswalkerItAttacks checks 506.3, 508.1b, 510.1b, 120.3c: player 1's Grizzly Bears attacks the Jace Beleren player 0 controls, which
// player 0 doesn't block for: the bears' 2 combat damage removes two of Jace's five loyalty counters, and player 0 loses no life.
func TestRule510_1b_AnUnblockedAttackerDamagesThePlaneswalkerItAttacks(t *testing.T) {
	t.Parallel()

	g, bears, walker := attackJace(t, 5)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 0, Planeswalker: walker})
	passAll(t, g) // declare attackers
	passAll(t, g) // declare blockers: player 0 has no creature

	if got := g.Counters(walker, model.CounterKindLoyalty); got != 3 {
		t.Errorf("loyalty counters on Jace Beleren = %d, want 3", got)
	}
	for p, want := range []int{40, 40, 40, 40} {
		if got := g.Life(model.PlayerID(p)); got != want {
			t.Errorf("Life(%d) = %d, want %d", p, got, want)
		}
	}
}

// TestRule508_1b_OnlyAPlaneswalkerOfTheDefendingPlayerCanBeAttacked checks 506.3, 508.1b, 802.2: player 1 can't declare an attack on a planeswalker whose controller isn't the defending
// player named, on one they control themselves, or on a permanent that isn't a planeswalker; the declaration is undone.
func TestRule508_1b_OnlyAPlaneswalkerOfTheDefendingPlayerCanBeAttacked(t *testing.T) {
	t.Parallel()

	g, bears, walker := attackJace(t, 5)
	mine := putWalker(g, 1, vraska, vraskaLoyalty)
	island := engine.PutOntoBattlefield(g, 0, "Island")
	tests := map[string]model.Attack{
		"another player's planeswalker": {Attacker: bears, Defender: 2, Planeswalker: walker},
		"the attacker's own":            {Attacker: bears, Defender: 1, Planeswalker: mine},
		"a land":                        {Attacker: bears, Defender: 0, Planeswalker: island},
		"no permanent":                  {Attacker: bears, Defender: 0, Planeswalker: 9999},
	}
	for name, attack := range tests {
		if err := g.DeclareAttackers(1, []model.Attack{attack}); !errors.Is(err, engine.ErrNotDefending) {
			t.Errorf("DeclareAttackers(1, bears attacking %s) = %v, want %v", name, err, engine.ErrNotDefending)
		}
	}
	if p, ok := engine.DeclaringPlayer(g); !ok || p != 1 {
		t.Errorf("DeclaringPlayer() = %d, %t, want player 1 still to declare", p, ok)
	}
}

// TestRule509_1a_OnlyTheControllerOfAPlaneswalkerAttackedBlocksItsAttackers checks 508.5, 509.1a, 802.4a: the controller of the planeswalker attacked is the defending player, so
// they declare blockers, and another player can't block its attacker; a Grizzly Bears of player 0 blocking it takes the 2 combat damage in place of Jace Beleren.
func TestRule509_1a_OnlyTheControllerOfAPlaneswalkerAttackedBlocksItsAttackers(t *testing.T) {
	t.Parallel()

	g, bears, walker := attackJace(t, 5)
	blocker, bystander := engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 0, Planeswalker: walker})
	passAll(t, g) // declare attackers
	if p, ok := engine.DeclaringPlayer(g); !ok || p != 0 {
		t.Fatalf("DeclaringPlayer() = %d, %t, want player 0, the planeswalker's controller, alone", p, ok)
	}

	if err := g.DeclareBlockers(2, []model.Block{{Blocker: bystander, Attacker: bears}}); !errors.Is(err, engine.ErrCantDeclareNow) {
		t.Errorf("DeclareBlockers(2, their creature blocking an attacker of player 0's planeswalker) = %v, want %v", err, engine.ErrCantDeclareNow)
	}
	mustDeclareBlockers(t, g, 0, model.Block{Blocker: blocker, Attacker: bears})
	passAll(t, g) // combat damage

	if got := g.Counters(walker, model.CounterKindLoyalty); got != 5 {
		t.Errorf("loyalty counters on Jace Beleren = %d, want 5: its attacker was blocked", got)
	}
	if got := g.Damage(blocker); got != 2 {
		t.Errorf("damage on the blocking Grizzly Bears = %d, want 2", got)
	}
}

// TestRule506_4c_AnAttackerOfAPlaneswalkerThatLeftTheBattlefieldDealsNoCombatDamage checks 506.4c, 510.1b: player 1 attacks Jace Beleren, which leaves the battlefield before combat damage,
// killed by Lightning Strike; the Grizzly Bears keeps attacking, unblocked, and deals its damage to nothing: not to player 0, whose planeswalker it attacked.
func TestRule506_4c_AnAttackerOfAPlaneswalkerThatLeftTheBattlefieldDealsNoCombatDamage(t *testing.T) {
	t.Parallel()

	g, bears, walker := attackJace(t, 3)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 0, Planeswalker: walker})
	mustCastWith(t, g, 1, lightningStrike, engine.CastChoices{Targets: oneEach(model.TargetObject(walker))}, model.ColorColorless, model.ColorRed)
	resolveStack(t, g)
	if got := permanentNames(g, 0); len(got) != 0 {
		t.Fatalf("Permanents(0) = %q, want Jace Beleren dead with no loyalty", got)
	}
	passAll(t, g) // declare attackers
	passAll(t, g) // declare blockers

	if got := g.Step(); got != model.StepCombatDamage {
		t.Fatalf("Step() = %v, want %v", got, model.StepCombatDamage)
	}
	if got := g.Life(0); got != 40 {
		t.Errorf("Life(0) = %d, want 40: the attacker of a planeswalker that left deals no combat damage", got)
	}
}

// TestRule702_19b_TrampleAssignsTheExcessToThePlaneswalkerItAttacks checks 702.19b, 510.1c: Colossal Dreadmaw, a 6/6 with trample, attacks the Jace Beleren player 0 controls and is blocked by
// a Grizzly Bears: it assigns 2 lethal damage to it, and may assign the other 4 to the planeswalker, which loses 4 loyalty counters, but not before the bears is assigned lethal damage.
func TestRule702_19b_TrampleAssignsTheExcessToThePlaneswalkerItAttacks(t *testing.T) {
	t.Parallel()

	assigned := []int{0, 0, 1, 1, 1, 1} // the options are the Grizzly Bears, then the planeswalker
	g := newPlayerGame(t, 1, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionAssignDamage {
			return nil
		}
		return assigned
	}}, jaceBeleren())
	dreadmaw, blocker := engine.PutOntoBattlefield(g, 1, "Colossal Dreadmaw"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	walker := putWalker(g, 0, jace, 6)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: dreadmaw, Defender: 0, Planeswalker: walker})
	passAll(t, g) // declare attackers
	mustDeclareBlockers(t, g, 0, model.Block{Blocker: blocker, Attacker: dreadmaw})
	passAll(t, g) // combat damage

	if got := g.Counters(walker, model.CounterKindLoyalty); got != 2 {
		t.Errorf("loyalty counters on Jace Beleren = %d, want 2", got)
	}
	if got := g.Damage(blocker); got != 2 {
		t.Errorf("damage on the blocking Grizzly Bears = %d, want 2", got)
	}
	if got := g.Life(0); got != 40 {
		t.Errorf("Life(0) = %d, want 40", got)
	}
}

// TestRule510_1c_APlaneswalkerThatBlocksItsAttackerIsAssignedDamageAsABlocker checks 510.1c, 702.19b: Jace Beleren, a 3/3 creature with Opalescence and Enchanted Evening,
// is attacked and blocks its attacker, a Hill Giant that is then a 4/4 or a Colossal Dreadmaw, beside a Grizzly Bears. The attacker's damage is divided among the two blockers as its controller chooses, with trample or not:
// what Jace is assigned as a blocker asks for no lethal damage to the Bears, and it isn't offered a second time as what is attacked.
func TestRule510_1c_APlaneswalkerThatBlocksItsAttackerIsAssignedDamageAsABlocker(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name, attacker string
		chosen         []int // the options are Jace Beleren, then the Grizzly Bears
		bears          int   // the damage on the Grizzly Bears
	}{
		{"without trample, less than lethal damage to the Bears", "Hill Giant", []int{0, 0, 0, 1}, 1},
		{"with trample, all of it to the planeswalker", "Colossal Dreadmaw", []int{0, 0, 0, 0, 0, 0}, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			g := newPlayerGame(t, 1, engine.Declining{}, jaceBeleren())
			attacker := engine.PutOntoBattlefield(g, 1, tt.attacker)
			walker, bears := putWalker(g, 0, jace, 7), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			engine.PutOntoBattlefield(g, 0, "Opalescence")
			engine.PutCardOntoBattlefield(g, 0, enchantedEvening())
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 0, Planeswalker: walker})
			passAll(t, g) // declare attackers
			mustDeclareBlockers(t, g, 0, model.Block{Blocker: walker, Attacker: attacker}, model.Block{Blocker: bears, Attacker: attacker})
			passAll(t, g) // combat damage
			c, ok := engine.Waiting(g)
			if want := []choices.Option{{Kind: choices.OptionKindObject, Object: walker, Number: 3}, {Kind: choices.OptionKindObject, Object: bears, Number: 2}}; !ok || !slices.Equal(c.Options, want) {
				t.Fatalf("Waiting() = %+v, %t, want the division of combat damage among %+v", c, ok, want)
			}
			mustChoose(t, g, tt.chosen...)

			if got, want := names(g, g.Graveyard(0)), []string{jace}; !slices.Equal(got, want) {
				t.Errorf("Graveyard(0) = %q, want %q, assigned lethal damage", got, want)
			}
			if got := g.Damage(bears); got != tt.bears {
				t.Errorf("damage on the Grizzly Bears = %d, want %d", got, tt.bears)
			}
		})
	}
}

// cumberStone is Cumber Stone, which no card of the catalog is yet:
//
//	Creatures your opponents control get -1/-0.
func cumberStone() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Cumber Stone", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}, Generic: 3}, Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.AnOpponent()}},
			Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: -1})}},
		}}},
	})
}

// mustBlockTramplerWithAttackedJace has player 1 attack player 0 with a Colossal Dreadmaw, a 6/6 with trample, then Jace Beleren, a 3/3 creature with Opalescence and Enchanted Evening,
// with the named creature, whose power and toughness are then its mana value. The Dreadmaw is given the keywords, and player 0 controls the card too, if it isn't nil. Jace blocks the Dreadmaw,
// and each of the other creatures of player 0 named in blockers blocks the other attacker. The combat damage step has begun.
func mustBlockTramplerWithAttackedJace(t *testing.T, chooser engine.Chooser, other string, given model.KeywordSet, card *model.OracleCard, blockers ...string) (g *engine.Game, walker model.ObjectID) {
	t.Helper()

	g = newPlayerGame(t, 1, chooser, jaceBeleren())
	dreadmaw, second := engine.PutOntoBattlefield(g, 1, "Colossal Dreadmaw"), engine.PutOntoBattlefield(g, 1, other)
	walker = putWalker(g, 0, jace, 20)
	engine.GiveUntilEndOfTurn(g, dreadmaw, given)
	if card != nil {
		engine.PutCardOntoBattlefield(g, 0, card)
	}
	blocks := []model.Block{{Blocker: walker, Attacker: dreadmaw}}
	for _, name := range blockers {
		blocks = append(blocks, model.Block{Blocker: engine.PutOntoBattlefield(g, 0, name), Attacker: second})
	}
	engine.PutOntoBattlefield(g, 0, "Opalescence")
	engine.PutCardOntoBattlefield(g, 0, enchantedEvening())
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: dreadmaw, Defender: 0}, model.Attack{Attacker: second, Defender: 0, Planeswalker: walker})
	passAll(t, g) // declare attackers
	mustDeclareBlockers(t, g, 0, blocks...)
	passAll(t, g) // combat damage
	return g, walker
}

// TestRule702_19b_DamageFromAnotherAttackerCountsTowardLethalDamage checks 702.19b, 702.2c: Jace Beleren, a 3/3 creature, blocks a Colossal Dreadmaw and is attacked by another creature, unblocked.
// What that one assigns to Jace in the same step counts toward the damage lethal to him, so the Dreadmaw may assign player 0 all its damage but what is left of it.
func TestRule702_19b_DamageFromAnotherAttackerCountsTowardLethalDamage(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name, other string
		dreadmaw    model.KeywordSet  // what the Dreadmaw is given
		power       int               // the Dreadmaw's
		lethal      int               // what is left for it to assign to Jace
		stone       *model.OracleCard // what player 0 controls beside Jace, if any
	}{
		{name: "more than lethal", other: "Hill Giant", power: 6},
		{name: "less than lethal", other: "Grizzly Bears", power: 6, lethal: 1},
		{name: "from a source with deathtouch", other: "Typhoid Rats", power: 6},
		{name: "none from a source with deathtouch and no power", other: "Typhoid Rats", power: 5, lethal: 3, stone: cumberStone()},
		{name: "lethal before a Dreadmaw with deathtouch", other: "Hill Giant", dreadmaw: model.NewKeywordSet(model.KeywordDeathtouch), power: 6},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			g, walker := mustBlockTramplerWithAttackedJace(t, engine.Declining{}, tt.other, tt.dreadmaw, tt.stone)
			c, ok := engine.Waiting(g)
			if want := []choices.Option{{Kind: choices.OptionKindObject, Object: walker, Number: tt.lethal}, {Kind: choices.OptionKindPlayer, Player: 0}}; !ok || !slices.Equal(c.Options, want) {
				t.Fatalf("Waiting() = %+v, %t, want the division of combat damage among %+v", c, ok, want)
			}
			mustChoose(t, g, append(slices.Repeat([]int{0}, tt.lethal), slices.Repeat([]int{1}, tt.power-tt.lethal)...)...)

			if got, want := g.Life(0), 40-tt.power+tt.lethal; got != want {
				t.Errorf("Life(0) = %d, want %d", got, want)
			}
		})
	}
}

// TestRule510_1e_DamageAnotherAttackerDividesCountsWhateverTheOrderOfTheAttacks checks 510.1e, 702.19b: the attacks' damage is assigned as a whole, so the Colossal Dreadmaw that Jace Beleren blocks,
// though declared first, counts what a second one, that attacks Jace and a Grizzly Bears blocks, assigns to him past the lethal damage to the Bears: by DefaultChooser's divisions, the second
// assigns 2 to the Bears and 4 to Jace, and the first all 6 to player 0.
func TestRule510_1e_DamageAnotherAttackerDividesCountsWhateverTheOrderOfTheAttacks(t *testing.T) {
	t.Parallel()

	g, _ := mustBlockTramplerWithAttackedJace(t, engine.DefaultChooser{}, "Colossal Dreadmaw", 0, nil, "Grizzly Bears")

	if got := g.Life(0); got != 34 {
		t.Errorf("Life(0) = %d, want 34: all 6 of the first Dreadmaw's damage", got)
	}
}

// creatureWalker is a planeswalker creature of the test's own, of mana value 3, with the toughness.
func creatureWalker(name string, toughness int) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: name, ManaCost: model.ManaCost{Generic: 3}, Types: model.NewTypeSet(model.CardTypePlaneswalker, model.CardTypeCreature), Toughness: toughness, Loyalty: 3,
	})
}

// putCreatureWalker puts a creatureWalker onto the battlefield under player 0's control with 20 loyalty counters.
func putCreatureWalker(g *engine.Game, name string, toughness int) model.ObjectID {
	id := engine.PutCardOntoBattlefield(g, 0, creatureWalker(name, toughness))
	engine.PutCounters(g, id, model.CounterKindLoyalty, 20-g.Counters(id, model.CounterKindLoyalty))
	return id
}

// TestRule510_1e_DamageToABlockerCountsThoughItsAttackersBlockerStoppedBeingACreature checks 506.4d, 510.1e, 702.19d: two Colossal Dreadmaws attack a planeswalker each, and each planeswalker
// blocks the attacker of the other, but Jace Beleren, a creature by Opalescence, stops being one as it leaves. The Dreadmaw he blocked assigns all 6 to the other planeswalker, which is
// lethal, so the other Dreadmaw assigns all 6 to Jace, still attacked, whichever of the two was declared first.
func TestRule510_1e_DamageToABlockerCountsThoughItsAttackersBlockerStoppedBeingACreature(t *testing.T) {
	t.Parallel()

	for _, order := range [][]int{{0, 1}, {1, 0}} {
		t.Run(fmt.Sprint(order), func(t *testing.T) {
			t.Parallel()

			g := newPlayerGame(t, 1, engine.DefaultChooser{}, jaceBeleren())
			atOther, atJace := engine.PutOntoBattlefield(g, 1, "Colossal Dreadmaw"), engine.PutOntoBattlefield(g, 1, "Colossal Dreadmaw")
			other, walker := putCreatureWalker(g, "Test Walker", 3), putWalker(g, 0, jace, 20)
			opalescence := engine.PutOntoBattlefield(g, 0, "Opalescence")
			engine.PutCardOntoBattlefield(g, 0, enchantedEvening())
			mustReachDeclareAttackers(t, g)
			attacks := []model.Attack{{Attacker: atOther, Defender: 0, Planeswalker: other}, {Attacker: atJace, Defender: 0, Planeswalker: walker}}
			mustDeclareAttackers(t, g, attacks[order[0]], attacks[order[1]])
			passAll(t, g) // declare attackers
			mustDeclareBlockers(t, g, 0, model.Block{Blocker: walker, Attacker: atOther}, model.Block{Blocker: other, Attacker: atJace})
			engine.ExilePermanent(g, opalescence)
			passAll(t, g) // combat damage

			if got := g.Counters(walker, model.CounterKindLoyalty); got != 14 {
				t.Errorf("loyalty counters on Jace Beleren = %d, want 14: all 6 of the damage", got)
			}
		})
	}
}

// TestRule510_1e_AnAttackerThatCantDamageWhatItAttacksIsNotCountedOn checks 510.1c, 510.1e: three planeswalker creatures each block the attacker of another, but the Hill Giant, blocked and
// without trample, assigns nothing to the first, so the divisions don't depend on each other in a loop. A Dreadmaw assigns the first its lethal 3 and the second 3, also lethal, and the other
// Dreadmaw, that the second blocks, all 6 to the third, whichever of the two was declared first. The third loses 3 more to the Giant.
func TestRule510_1e_AnAttackerThatCantDamageWhatItAttacksIsNotCountedOn(t *testing.T) {
	t.Parallel()

	for _, order := range [][]int{{0, 1}, {1, 0}} {
		t.Run(fmt.Sprint(order), func(t *testing.T) {
			t.Parallel()

			g := newPlayerGame(t, 1, engine.DefaultChooser{})
			atSecond, atThird := engine.PutOntoBattlefield(g, 1, "Colossal Dreadmaw"), engine.PutOntoBattlefield(g, 1, "Colossal Dreadmaw")
			giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
			first, second, third := putCreatureWalker(g, "Test First", 3), putCreatureWalker(g, "Test Second", 3), putCreatureWalker(g, "Test Third", 30)
			mustReachDeclareAttackers(t, g)
			attacks := []model.Attack{{Attacker: atSecond, Defender: 0, Planeswalker: second}, {Attacker: atThird, Defender: 0, Planeswalker: third}}
			mustDeclareAttackers(t, g, attacks[order[0]], attacks[order[1]], model.Attack{Attacker: giant, Defender: 0, Planeswalker: first})
			passAll(t, g) // declare attackers
			mustDeclareBlockers(t, g, 0, model.Block{Blocker: first, Attacker: atSecond}, model.Block{Blocker: second, Attacker: atThird}, model.Block{Blocker: third, Attacker: giant})
			passAll(t, g) // combat damage

			if got := g.Counters(third, model.CounterKindLoyalty); got != 11 {
				t.Errorf("loyalty counters on the third planeswalker = %d, want 11: 6 from the Dreadmaw and 3 from the Giant", got)
			}
		})
	}
}

const (
	grist       = "Grist, Voracious Larva"
	oathOfKaya  = "Oath of Kaya"
	gristWalker = "Grist, the Plague Swarm"
)

// gristCard is Grist, Voracious Larva, whose back face, Grist, the Plague Swarm, is a planeswalker that has the mana value 1 of the front (712.6b, 202.3b), which Archmage's Charm can take.
//
// Left out: the abilities of both faces.
func gristCard() *model.OracleCard {
	front := model.Permanent(model.CopiableValues{
		Name: grist, ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}},
		Oracle:     "Deathtouch\nWhenever Grist or another creature you control enters, if it entered from your graveyard or you cast it from your graveyard, you may pay {G}. If you do, exile Grist, then return it to the battlefield transformed under its owner's control.",
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Insect"),
		Keywords: model.NewKeywordSet(model.KeywordDeathtouch), Power: 1, Toughness: 2,
	})
	back := model.Permanent(model.CopiableValues{
		Name:       gristWalker,
		Oracle:     "+1: Create a 1/1 black and green Insect creature token, then mill two cards. Put a deathtouch counter on the token if a black card was milled this way.\n−2: Destroy target artifact or enchantment.\n−6: For each creature card in your graveyard, create a token that's a copy of it, except it's a 1/1 black and green Insect.",
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypePlaneswalker), Subtypes: model.ListOf("Grist"), Loyalty: 3,
	})
	return model.NonmodalDoubleFaced(front, back)
}

// oathOfKayaCard is Oath of Kaya.
//
// Left out: the enters trigger.
func oathOfKayaCard() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: oathOfKaya, ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorWhite: 1, model.ColorBlack: 1}},
		Oracle: "When Oath of Kaya enters, it deals 3 damage to any target and you gain 3 life.\n" +
			"Whenever an opponent attacks a planeswalker you control with one or more creatures, Oath of Kaya deals 2 damage to that player and you gain 2 life.",
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.WheneverThat(
				model.PlayerAttacks(model.AnOpponent(), model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypePlaneswalker), Controller: model.You()})),
				model.DoThat(func(ctx model.Ctx, attacks model.List[model.AttackerDeclared]) {
					a, _ := attacks.First()
					ctx.Damage(ctx.Source(), 2, model.RecipientPlayer(a.Player))
					ctx.GainLife(2, ctx.You())
				})).Paragraph(2),
		},
	})
}

// TestRule508_1m_AnAttackerIsDeclaredAsAttackingThePlaneswalker checks 508.1m, 508.1b: the creature player 1 declares as an attacker of the Jace Beleren player 0 controls is declared as
// attacking that planeswalker and not player 0, so the Oath of Kaya player 0 controls, which triggers on an opponent attacking a planeswalker they control, deals 2 damage to player 1 and has player 0 gain 2 life; it doesn't for an attack on a player.
func TestRule508_1m_AnAttackerIsDeclaredAsAttackingThePlaneswalker(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		attackWalker   bool
		wantLifeOfZero int
		wantLifeOfOne  int
	}{
		{name: "a_planeswalker", attackWalker: true, wantLifeOfZero: 42, wantLifeOfOne: 38},
		{name: "a_player", attackWalker: false, wantLifeOfZero: 40, wantLifeOfOne: 40},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := newPlayerGame(t, 1, nil, jaceBeleren(), oathOfKayaCard())
			engine.PutOntoBattlefield(g, 0, oathOfKaya)
			bears, walker := engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), putWalker(g, 0, jace, 5)
			mustReachDeclareAttackers(t, g)
			attack := model.Attack{Attacker: bears, Defender: 0}
			if tc.attackWalker {
				attack.Planeswalker = walker
			}

			mustDeclareAttackers(t, g, attack)
			resolveStack(t, g)

			if got := g.Life(1); got != tc.wantLifeOfOne {
				t.Errorf("Life(1) after attacking %s = %d, want %d", tc.name, got, tc.wantLifeOfOne)
			}
			if got := g.Life(0); got != tc.wantLifeOfZero {
				t.Errorf("Life(0) after player 1 attacked %s = %d, want %d", tc.name, got, tc.wantLifeOfZero)
			}
		})
	}
}

// TestRule506_4c_AnAttackerOfAPlaneswalkerThatChangedControllersDealsNoCombatDamage checks 506.4c, 510.1b, 613.1b: player 1 attacks the Grist, the Plague Swarm player 0 controls; player 2 casts
// Archmage's Charm and gains control of it, so it is no longer a planeswalker the defending player controls, and the Grizzly Bears deals its combat damage to neither it nor player 0.
func TestRule506_4c_AnAttackerOfAPlaneswalkerThatChangedControllersDealsNoCombatDamage(t *testing.T) {
	t.Parallel()

	g := newPlayerGame(t, 1, nil, gristCard())
	bears, walker := engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), putTransformedWalker(g, 0, grist, 3)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 0, Planeswalker: walker})
	mustPass(t, g, 1) // player 1, who attacked, passes priority to player 2
	gainControlWithCharm(t, g, 2, walker)
	resolveStack(t, g)
	if !controls(g, 2, walker) {
		t.Fatalf("Permanents(2) = %q, want Grist, the Plague Swarm stolen", permanentNames(g, 2))
	}
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

	if got := g.Counters(walker, model.CounterKindLoyalty); got != 3 {
		t.Errorf("loyalty counters on Grist, the Plague Swarm = %d, want 3: it changed controllers, so its attacker deals it no damage", got)
	}
	if got := g.Life(0); got != 40 {
		t.Errorf("Life(0) = %d, want 40: the attacker of a planeswalker that changed controllers deals no combat damage", got)
	}
}

// putTransformedWalker puts the double-faced card onto the battlefield under the player's control with the loyalty counters, and transforms it into its planeswalker back face.
func putTransformedWalker(g *engine.Game, p model.PlayerID, name string, loyalty int) model.ObjectID {
	id := engine.PutOntoBattlefield(g, p, name)
	engine.PutCounters(g, id, model.CounterKindLoyalty, loyalty) // before it becomes a planeswalker with none (704.5i)
	engine.TransformPermanent(g, id)
	return id
}
