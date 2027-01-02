package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// windcragGame casts Windcrag Siege with the word, with Grave Titan first among player 0's permanents.
func windcragGame(t *testing.T, word string, others ...engine.Permanent) *engine.Game {
	t.Helper()

	s := siegeStart("Windcrag Siege", "Grave Titan")
	s.Battlefield = append(append(s.Battlefield[len(s.Battlefield)-1:], s.Battlefield[:len(s.Battlefield)-1]...), others...)
	g := mustGameChoosingAt(t, choosingText{action: model.ActionChooseAnchorWord, text: word}, s)
	mustCastFromHandAndResolve(t, g)
	return g
}

// TestWindcragSiegeMardusAttackTriggersTriggerAnAdditionalTime checks "Mardu — If a creature attacking causes a triggered ability of a permanent you control to trigger,
// that ability triggers an additional time.": Grave Titan's attack makes four Zombies, and no Goblin comes at your upkeep.
func TestWindcragSiegeMardusAttackTriggersTriggerAnAdditionalTime(t *testing.T) {
	t.Parallel()

	g := windcragGame(t, "Mardu")

	mustAttackWithFirstAndResolve(t, g)

	if got := countNamed(g, 0, "Zombie Token"); got != 4 {
		t.Errorf("Zombies after Grave Titan attacks = %d, want 4", got)
	}
	mustPassTo(t, g, g.Turn()+2, model.StepPrecombatMain)
	if got := countNamed(g, 0, "Goblin Token"); got != 0 {
		t.Errorf("Goblins after your upkeep = %d, want 0", got)
	}
}

// TestWindcragSiegeMardusDoesntDoubleAnEntersTrigger checks "a creature attacking causes": Grave Titan's entering makes two Zombies.
func TestWindcragSiegeMardusDoesntDoubleAnEntersTrigger(t *testing.T) {
	t.Parallel()

	s := siegeStart("Windcrag Siege", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp")
	s.Players[0].Hand = append(s.Players[0].Hand, "Grave Titan")
	g := mustGameChoosingAt(t, choosingText{action: model.ActionChooseAnchorWord, text: "Mardu"}, s)
	mustCastFromHandAndResolve(t, g)

	mustCast(t, g, "Grave Titan")
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Zombie Token"); got != 2 {
		t.Errorf("Zombies after Grave Titan enters = %d, want 2", got)
	}
}

// TestWindcragSiegeMardusDoesntDoubleABecomesTappedTrigger checks that only a trigger condition about attacking is counted again (603.2d):
// Lieutenant Hikaru Sulu's "becomes tapped" ability triggers once as he attacks.
func TestWindcragSiegeMardusDoesntDoubleABecomesTappedTrigger(t *testing.T) {
	t.Parallel()

	s := siegeStart("Windcrag Siege", "Lieutenant Hikaru Sulu")
	g := mustGameChoosingAt(t, choosingText{action: model.ActionChooseAnchorWord, text: "Mardu"}, s)
	mustCastFromHandAndResolve(t, g)
	mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)

	mustDeclareAttackers(t, g, model.Attack{Attacker: mustPermanentNamed(t, g, 0, "Lieutenant Hikaru Sulu").ID, Defender: 1})

	if got := len(g.Stack()); got != 1 {
		t.Errorf("len(Stack()) = %d, want 1", got)
	}
}

// TestWindcragSiegeMardusDoesntDoubleAnOpponentsAttackTrigger checks "a permanent you control".
func TestWindcragSiegeMardusDoesntDoubleAnOpponentsAttackTrigger(t *testing.T) {
	t.Parallel()

	g := windcragGame(t, "Mardu", opponents("Grave Titan")...)
	mustPassTo(t, g, g.Turn()+1, model.StepDeclareAttackers)
	attacker := mustPermanentNamed(t, g, 1, "Grave Titan").ID

	if err := g.DeclareAttackers(1, []model.Attack{{Attacker: attacker, Defender: 0}}); err != nil {
		t.Fatalf("DeclareAttackers(1, Grave Titan) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := countNamed(g, 1, "Zombie Token"); got != 2 {
		t.Errorf("Zombies after an opponent's Grave Titan attacks = %d, want 2", got)
	}
}

// TestWindcragSiegeJeskaiCreatesAHastyLifelinkGoblinAtYourUpkeep checks "Jeskai — At the beginning of your upkeep, create a 1/1 red Goblin creature token.
// It gains lifelink and haste until end of turn.", and that attack triggers aren't doubled.
func TestWindcragSiegeJeskaiCreatesAHastyLifelinkGoblinAtYourUpkeep(t *testing.T) {
	t.Parallel()

	g := windcragGame(t, "Jeskai")
	mustAttackWithFirstAndResolve(t, g)
	if got := countNamed(g, 0, "Zombie Token"); got != 2 {
		t.Errorf("Zombies after Grave Titan attacks = %d, want 2", got)
	}
	mustPassTo(t, g, g.Turn()+2, model.StepUpkeep)
	mustResolveStack(t, g)

	goblin := mustPermanentNamed(t, g, 0, "Goblin Token")

	if goblin.Power != 1 || goblin.Toughness != 1 || goblin.Colors != model.NewColors(model.ColorRed) {
		t.Errorf("Goblin = %d/%d %v, want a red 1/1", goblin.Power, goblin.Toughness, goblin.Colors)
	}
	if !goblin.Keywords.Has(model.KeywordLifelink) || !goblin.Keywords.Has(model.KeywordHaste) {
		t.Errorf("Goblin's keywords = %v, want lifelink and haste", goblin.Keywords)
	}
	mustPassTo(t, g, g.Turn()+1, model.StepUpkeep)
	if got := mustPermanentNamed(t, g, 0, "Goblin Token").Keywords; got.Has(model.KeywordLifelink) || got.Has(model.KeywordHaste) {
		t.Errorf("Goblin's keywords on the next turn = %v, want neither lifelink nor haste", got)
	}
}
