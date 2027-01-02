package engine_test

// Lightning Greaves: "Equipped creature has haste and shroud. Equip {0}"
// Swiftfoot Boots: "Equipped creature has hexproof and haste. Equip {1}"

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// equipAbility is the index of the equip ability of Lightning Greaves and Swiftfoot Boots, after the static ability printed before it.
const equipAbility = 1

// equip has player 0 activate the equip ability of the Equipment, targeting the creature, and returns the error of the activation. The mana pays for the ability.
func equip(g *engine.Game, equipment, creature model.ObjectID, mana ...model.Color) error {
	for _, c := range mana {
		engine.AddMana(g, 0, c)
	}
	return g.ActivateAbility(0, equipment, equipAbility, engine.CastChoices{Targets: oneEach(model.TargetObject(creature))})
}

// mustEquip has player 0 equip the Equipment to the creature and the ability resolve.
func mustEquip(t *testing.T, g *engine.Game, equipment, creature model.ObjectID, mana ...model.Color) {
	t.Helper()

	if err := equip(g, equipment, creature, mana...); err != nil {
		t.Fatalf("ActivateAbility(0, %s, equip %s) returned unexpected error: %v", g.Name(equipment), g.Name(creature), err)
	}
	passAll(t, g)
}

// mustCastBears has player 0 cast Grizzly Bears and the spell resolve, and returns the creature, which came under their control this turn.
func mustCastBears(t *testing.T, g *engine.Game) model.ObjectID {
	t.Helper()

	mustCastWith(t, g, 0, "Grizzly Bears", engine.CastChoices{}, model.ColorGreen, model.ColorColorless)
	mustResolveStack(t, g)
	ps := g.Permanents(0)
	return ps[len(ps)-1]
}

// TestRule702_6a_EquipAttachesTheEquipmentToTheCreatureItTargets checks 702.6a, 301.5a, 701.3a: Equip {1} attaches Swiftfoot Boots to the target creature, and Equip {0} costs nothing.
func TestRule702_6a_EquipAttachesTheEquipmentToTheCreatureItTargets(t *testing.T) {
	t.Parallel()

	tests := []struct {
		equipment string
		mana      []model.Color
	}{
		{equipment: "Swiftfoot Boots", mana: []model.Color{model.ColorColorless}},
		{equipment: "Lightning Greaves"},
	}
	for _, tc := range tests {
		t.Run(tc.equipment, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			gear := engine.PutOntoBattlefield(g, 0, tc.equipment)

			mustEquip(t, g, gear, bears, tc.mana...)

			if got := g.AttachedTo(gear); got != bears {
				t.Errorf("AttachedTo(%s) after equipping Grizzly Bears = %d, want %d", tc.equipment, got, bears)
			}
			if !controls(g, 0, gear) {
				t.Errorf("Permanents(0) = %q, want %s still on the battlefield", permanentNames(g, 0), tc.equipment)
			}
		})
	}
}

// TestRule702_6a_EquipIsActivatedOnlyAsASorcery checks 702.6a, 602.5d: the equip ability can't be activated with a spell on the stack, nor outside a main phase.
func TestRule702_6a_EquipIsActivatedOnlyAsASorcery(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	other := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	gear := engine.PutOntoBattlefield(g, 0, "Lightning Greaves")

	if err := equip(g, gear, bears); err != nil {
		t.Fatalf("ActivateAbility(0, Lightning Greaves) in the main phase returned unexpected error: %v", err)
	}
	if err := equip(g, gear, other); !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility(0, Lightning Greaves) with the stack not empty error = %v, want %v", err, engine.ErrCantActivateNow)
	}
	passAll(t, g) // the ability resolves
	passAll(t, g) // the main phase ends
	if err := equip(g, gear, other); !errors.Is(err, engine.ErrCantActivateNow) {
		t.Errorf("ActivateAbility(0, Lightning Greaves) in the beginning of combat step error = %v, want %v", err, engine.ErrCantActivateNow)
	}
}

// TestRule702_6a_EquipTargetsACreatureYouControl checks 702.6a, 115.1, 601.2c: the target of the equip ability is a creature its controller controls,
// not an opponent's creature nor a permanent that isn't a creature.
func TestRule702_6a_EquipTargetsACreatureYouControl(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		target func(g *engine.Game) model.ObjectID
	}{
		{name: "opponents_creature", target: func(g *engine.Game) model.ObjectID { return engine.PutOntoBattlefield(g, 1, "Grizzly Bears") }},
		{name: "land", target: func(g *engine.Game) model.ObjectID { return engine.PutOntoBattlefield(g, 0, "Island") }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			gear := engine.PutOntoBattlefield(g, 0, "Lightning Greaves")
			target := tc.target(g)

			if err := equip(g, gear, target); !errors.Is(err, engine.ErrIllegalTarget) {
				t.Errorf("ActivateAbility(0, Lightning Greaves, equip %s) error = %v, want %v", g.Name(target), err, engine.ErrIllegalTarget)
			}
		})
	}
}

// TestRule701_3c_EquippingAnotherCreatureMovesTheEquipment checks 701.3c, 301.5c: an Equipment equips one creature at a time: equipped to another creature,
// it leaves the first, which loses what it granted. Its new timestamp (613.7e) is TestRule613_7e_AnEquipmentAttachedAfterAnEffectThatRemovesAbilitiesGrantsItsAbilities/moved_after_it.
func TestRule701_3c_EquippingAnotherCreatureMovesTheEquipment(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	first := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	second := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	gear := engine.PutOntoBattlefield(g, 0, "Swiftfoot Boots")
	mustEquip(t, g, gear, first, model.ColorColorless)

	mustEquip(t, g, gear, second, model.ColorColorless)

	if got := g.AttachedTo(gear); got != second {
		t.Errorf("AttachedTo(Swiftfoot Boots) after equipping the second Grizzly Bears = %d, want %d", got, second)
	}
	if engine.HasKeyword(g, first, model.KeywordHaste) {
		t.Errorf("the first Grizzly Bears has haste once Swiftfoot Boots equip the second one, want none")
	}
	if !engine.HasKeyword(g, second, model.KeywordHaste) {
		t.Errorf("the second Grizzly Bears has no haste while equipped with Swiftfoot Boots, want haste")
	}
}

// TestRule701_3b_EquippingTheEquippedCreatureDoesNothing checks 701.3b, 613.7e: an equip ability that attaches the Equipment to the creature it equips already does nothing:
// the Equipment keeps its timestamp, earlier than Dress Down's, and the Grizzly Bears it equips still lose the abilities it grants.
func TestRule701_3b_EquippingTheEquippedCreatureDoesNothing(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	gear := engine.PutOntoBattlefield(g, 0, "Swiftfoot Boots")
	mustEquip(t, g, gear, bears, model.ColorColorless)
	engine.PutOntoBattlefield(g, 1, "Dress Down")

	mustEquip(t, g, gear, bears, model.ColorColorless)

	if got := g.AttachedTo(gear); got != bears {
		t.Errorf("AttachedTo(Swiftfoot Boots) = %d, want Grizzly Bears (%d)", got, bears)
	}
	if engine.HasKeyword(g, bears, model.KeywordHexproof) || engine.HasKeyword(g, bears, model.KeywordHaste) {
		t.Errorf("Grizzly Bears equipped again with Swiftfoot Boots under Dress Down has hexproof or haste, want none")
	}
}

// TestRule301_5c_AnEquipmentStaysUnattachedWhenItsCreatureLeaves checks 301.5c, 701.3d, 704.5n: an Equipment attached to a creature that dies remains on the battlefield, unattached.
func TestRule301_5c_AnEquipmentStaysUnattachedWhenItsCreatureLeaves(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	own := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	boots := engine.PutOntoBattlefield(g, 0, "Swiftfoot Boots")
	mustEquip(t, g, boots, own, model.ColorColorless)

	engine.ExilePermanent(g, own)

	if got := g.AttachedTo(boots); got != 0 {
		t.Errorf("AttachedTo(Swiftfoot Boots) after its creature left the battlefield = %d, want 0", got)
	}
	if !controls(g, 0, boots) {
		t.Errorf("Permanents(0) = %q, want Swiftfoot Boots on the battlefield", permanentNames(g, 0))
	}
}

// TestRule701_3d_WhatIsAttachedToEachCreatureLeavingTogetherBecomesUnattached checks 701.3d, 603.10a: of two equipped creatures that leave the battlefield in one event,
// each Equipment becomes unattached as the event ends, before state-based actions are checked.
func TestRule701_3d_WhatIsAttachedToEachCreatureLeavingTogetherBecomesUnattached(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	creatures := []model.ObjectID{engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Hill Giant")}
	equipment := []model.ObjectID{engine.PutOntoBattlefield(g, 0, "Swiftfoot Boots"), engine.PutOntoBattlefield(g, 0, "Lightning Greaves")}
	for i, e := range equipment {
		mustAttach(t, g, e, creatures[i])
	}

	engine.Simultaneously(g, func() {
		for _, id := range creatures {
			engine.ExilePermanent(g, id)
		}
	})

	for _, e := range equipment {
		if got := g.AttachedTo(e); got != 0 {
			t.Errorf("AttachedTo(%s) once both equipped creatures left the battlefield = %d, want 0", g.Name(e), got)
		}
	}
}

// TestRule301_5d_ChangingControlOfTheCreatureDoesntUnattachTheEquipment checks 301.5b, 301.5d, 611.2a: control of the creature matters only as the equip ability is activated and resolves:
// player 0 equips the creature they gained control of with Act of Treason, and the Equipment stays attached, under their control, as the creature returns to its owner.
func TestRule301_5d_ChangingControlOfTheCreatureDoesntUnattachTheEquipment(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	gear := engine.PutOntoBattlefield(g, 0, "Lightning Greaves")
	castActOfTreason(t, g, 0, bears)
	passAll(t, g)
	mustEquip(t, g, gear, bears)

	mustPassUntil(t, g, 2, model.StepPrecombatMain)

	if !controls(g, 1, bears) || !controls(g, 0, gear) {
		t.Fatalf("Permanents(0) = %q, Permanents(1) = %q, want Lightning Greaves under player 0 and Grizzly Bears back under player 1", permanentNames(g, 0), permanentNames(g, 1))
	}
	if got := g.AttachedTo(gear); got != bears {
		t.Errorf("AttachedTo(Lightning Greaves) after the creature returned to its owner = %d, want Grizzly Bears (%d)", got, bears)
	}
	if !engine.HasKeyword(g, bears, model.KeywordShroud) {
		t.Errorf("Grizzly Bears has no shroud while equipped with Lightning Greaves under another player's control, want shroud")
	}
}

// TestRule702_10b_AnEquippedCreatureWithHasteAttacksAsItEntered checks 702.10b, 302.6, 613.1f: Lightning Greaves and Swiftfoot Boots give haste to the creature they equip,
// which can attack the turn it came under its controller's control, and not before.
func TestRule702_10b_AnEquippedCreatureWithHasteAttacksAsItEntered(t *testing.T) {
	t.Parallel()

	tests := []struct {
		equipment string
		mana      []model.Color
	}{
		{equipment: "Swiftfoot Boots", mana: []model.Color{model.ColorColorless}},
		{equipment: "Lightning Greaves"},
	}
	for _, tc := range tests {
		t.Run(tc.equipment, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			gear := engine.PutOntoBattlefield(g, 0, tc.equipment)
			bears := mustCastBears(t, g)
			mustEquip(t, g, gear, bears, tc.mana...)

			mustReachDeclareAttackers(t, g)
			if err := g.DeclareAttackers(0, []model.Attack{{Attacker: bears, Defender: 1}}); err != nil {
				t.Errorf("DeclareAttackers(0, Grizzly Bears equipped with %s) on the turn it entered returned unexpected error: %v", tc.equipment, err)
			}
		})
	}
}

// TestRule702_10b_AnUnequippedSummoningSickCreatureCantAttack checks 302.6: without the Equipment's haste, the creature that entered this turn can't attack.
func TestRule702_10b_AnUnequippedSummoningSickCreatureCantAttack(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Lightning Greaves")
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears") // another creature that can attack, so that the game has a declare attackers step
	bears := mustCastBears(t, g)

	mustReachDeclareAttackers(t, g)
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: bears, Defender: 1}}); !errors.Is(err, engine.ErrCantAttack) {
		t.Errorf("DeclareAttackers(0, Grizzly Bears that entered this turn) error = %v, want %v", err, engine.ErrCantAttack)
	}
}

// TestRule702_18a_AnEquippedCreatureCanBeTargetedAsTheEquipmentSays checks 702.18a, 702.11b, 115.1, 601.2c: the creature equipped with Lightning Greaves has shroud, so no player
// can target it; the one equipped with Swiftfoot Boots has hexproof, so only its controller can.
func TestRule702_18a_AnEquippedCreatureCanBeTargetedAsTheEquipmentSays(t *testing.T) {
	t.Parallel()

	tests := []struct {
		equipment    string
		mana         []model.Color
		wantOwner    bool
		wantOpponent bool
	}{
		{equipment: "Lightning Greaves"},
		{equipment: "Swiftfoot Boots", mana: []model.Color{model.ColorColorless}, wantOwner: true},
	}
	for _, tc := range tests {
		t.Run(tc.equipment, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			gear := engine.PutOntoBattlefield(g, 0, tc.equipment)
			if !canTarget(g, 1, "Swords to Plowshares", bears) || !canTarget(g, 0, "Swords to Plowshares", bears) {
				t.Fatalf("a player can't target an unequipped Grizzly Bears with Swords to Plowshares, want both can")
			}
			mustEquip(t, g, gear, bears, tc.mana...)

			if got := canTarget(g, 0, "Swords to Plowshares", bears); got != tc.wantOwner {
				t.Errorf("player 0 can target Grizzly Bears equipped with %s = %v, want %v", tc.equipment, got, tc.wantOwner)
			}
			if got := canTarget(g, 1, "Swords to Plowshares", bears); got != tc.wantOpponent {
				t.Errorf("player 1 can target Grizzly Bears equipped with %s = %v, want %v", tc.equipment, got, tc.wantOpponent)
			}
		})
	}
}

// TestRule613_7e_AnEquipmentAttachedAfterAnEffectThatRemovesAbilitiesGrantsItsAbilities checks 613.7e, 613.1f, 613.7: Dress Down, which makes creatures lose all abilities,
// applies before the abilities of an Equipment that became attached later, whose timestamp is that time, and after those of one that became attached earlier.
func TestRule613_7e_AnEquipmentAttachedAfterAnEffectThatRemovesAbilitiesGrantsItsAbilities(t *testing.T) {
	t.Parallel()

	t.Run("attached_before_it", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		boots := engine.PutOntoBattlefield(g, 0, "Swiftfoot Boots")
		mustEquip(t, g, boots, bears, model.ColorColorless)
		engine.PutOntoBattlefield(g, 1, "Dress Down")

		if engine.HasKeyword(g, bears, model.KeywordHexproof) || engine.HasKeyword(g, bears, model.KeywordHaste) {
			t.Errorf("Grizzly Bears equipped before Dress Down entered has hexproof or haste, want none")
		}
	})
	t.Run("attached_after_it", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		boots := engine.PutOntoBattlefield(g, 0, "Swiftfoot Boots")
		engine.PutOntoBattlefield(g, 1, "Dress Down")
		mustEquip(t, g, boots, bears, model.ColorColorless)

		if !engine.HasKeyword(g, bears, model.KeywordHexproof) || !engine.HasKeyword(g, bears, model.KeywordHaste) {
			t.Errorf("Grizzly Bears equipped after Dress Down entered has no hexproof or haste, want both")
		}
	})
	t.Run("moved_after_it", func(t *testing.T) {
		t.Parallel()

		g := mustNewGameInMainPhase(t)
		first := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		second := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
		boots := engine.PutOntoBattlefield(g, 0, "Swiftfoot Boots")
		mustEquip(t, g, boots, first, model.ColorColorless)
		engine.PutOntoBattlefield(g, 1, "Dress Down")
		mustEquip(t, g, boots, second, model.ColorColorless)

		if !engine.HasKeyword(g, second, model.KeywordHexproof) {
			t.Errorf("Grizzly Bears that Swiftfoot Boots moved to after Dress Down entered has no hexproof, want hexproof")
		}
	})
}

// TestRule704_5n_AnEquipmentThatBecomesACreatureIsUnattached checks 704.5n, 301.5c, 613.1d: Lightning Greaves, an artifact with mana value 2, becomes a 2/2 creature under March of the Machines:
// it is unattached as a state-based action, and the creature it equipped loses haste and shroud.
func TestRule704_5n_AnEquipmentThatBecomesACreatureIsUnattached(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, marchOfTheMachines())
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	gear := engine.PutOntoBattlefield(g, 0, "Lightning Greaves")
	mustEquip(t, g, gear, bears)
	if !engine.HasKeyword(g, bears, model.KeywordShroud) {
		t.Fatalf("Grizzly Bears has no shroud while equipped with Lightning Greaves, want shroud")
	}

	engine.PutOntoBattlefield(g, 1, "March of the Machines")
	engine.PerformStateBasedActions(g)

	if got := g.AttachedTo(gear); got != 0 {
		t.Errorf("AttachedTo(Lightning Greaves) as a creature = %d, want 0", got)
	}
	if engine.HasKeyword(g, bears, model.KeywordHaste) || engine.HasKeyword(g, bears, model.KeywordShroud) {
		t.Errorf("Grizzly Bears has haste or shroud once Lightning Greaves is a creature, want none")
	}
}

// TestRule702_6a_EquipDoesNothingWhenItsTargetLeavesBeforeItResolves checks 608.2b, 701.3b: the equip ability whose target is gone when it would resolve doesn't resolve,
// and the Equipment stays attached to the creature it equipped.
func TestRule702_6a_EquipDoesNothingWhenItsTargetLeavesBeforeItResolves(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	first := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	second := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	gear := engine.PutOntoBattlefield(g, 0, "Lightning Greaves")
	mustEquip(t, g, gear, first)
	engine.PutOntoBattlefield(g, 1, "Dress Down")
	if err := equip(g, gear, second); err != nil {
		t.Fatalf("ActivateAbility(0, Lightning Greaves, equip the second Grizzly Bears) returned unexpected error: %v", err)
	}
	mustPass(t, g, 0) // player 0 passes priority, and player 1 responds

	mustCastWith(t, g, 1, "Swords to Plowshares", engine.CastChoices{Targets: oneEach(model.TargetObject(second))}, model.ColorWhite)
	mustResolveStack(t, g)

	if got := g.AttachedTo(gear); got != first {
		t.Errorf("AttachedTo(Lightning Greaves) after its equip target was exiled = %d, want the first Grizzly Bears (%d)", got, first)
	}
	if engine.HasKeyword(g, first, model.KeywordHaste) || engine.HasKeyword(g, first, model.KeywordShroud) {
		t.Errorf("the first Grizzly Bears has haste or shroud under Dress Down, want none: Lightning Greaves keeps its timestamp, earlier than Dress Down's (613.7e)")
	}
}

// TestRule301_5c_AnEquipmentThatsACreatureCantBeEquippedByItsOwnAbility checks 702.6a, 301.5c, 701.3b: under March of the Machines Lightning Greaves is a creature,
// so its equip ability, which resolves, attaches it to nothing.
func TestRule301_5c_AnEquipmentThatsACreatureCantBeEquippedByItsOwnAbility(t *testing.T) {
	t.Parallel()

	g := mustNewTestGameInMainPhase(t, marchOfTheMachines())
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	gear := engine.PutOntoBattlefield(g, 0, "Lightning Greaves")
	engine.PutOntoBattlefield(g, 1, "March of the Machines")

	if err := equip(g, gear, bears); err == nil {
		passAll(t, g)
	}

	if got := g.AttachedTo(gear); got != 0 {
		t.Errorf("AttachedTo(Lightning Greaves) as a creature after its equip ability = %d, want 0", got)
	}
	if engine.HasKeyword(g, bears, model.KeywordShroud) {
		t.Errorf("Grizzly Bears has shroud from Lightning Greaves that is a creature, want none")
	}
}

// Unstable Molecule Suit: "Equipped creature gets +2/+2 and has indestructible. Equip commander {2} Equip {4}"

// TestRule702_6c_EquipWithAQualityRestrictsTheTargetNotTheAttachment checks 702.6c, 702.6d: "Equip commander {2}" can't target a creature that isn't a commander,
// which the Suit can be attached to all the same, as its other equip ability does.
func TestRule702_6c_EquipWithAQualityRestrictsTheTargetNotTheAttachment(t *testing.T) {
	t.Parallel()

	const (
		equipCommander = 1
		equipAnything  = 2
	)
	g := mustStartAt(t, engine.Config{}, startInMainPhase(engine.Permanent{Card: "Unstable Molecule Suit"}, engine.Permanent{Card: "Grizzly Bears"}))
	suit, bears := g.Permanents(0)[0], g.Permanents(0)[1]
	for range 4 {
		engine.AddMana(g, 0, model.ColorColorless)
	}
	choices := engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}
	if err := g.ActivateAbility(0, suit, equipCommander, choices); !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("ActivateAbility(0, equip commander, Grizzly Bears) error = %v, want %v", err, engine.ErrIllegalTarget)
	}

	if err := g.ActivateAbility(0, suit, equipAnything, choices); err != nil {
		t.Fatalf("ActivateAbility(0, equip {4}, Grizzly Bears) returned unexpected error: %v", err)
	}
	passAll(t, g)

	if got := g.AttachedTo(suit); got != bears {
		t.Errorf("AttachedTo(Unstable Molecule Suit) = %d, want Grizzly Bears %d", got, bears)
	}
}
