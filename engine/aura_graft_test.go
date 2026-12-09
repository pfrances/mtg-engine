package engine_test

// Aura Graft: "Gain control of target Aura that's attached to a permanent. Attach it to another permanent it can enchant." (701.3, 702.5a, 303.4j, 613.1b, 613.8a)

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// newAuraGraftGame starts a game of three players in which, since the game began, player 2's Grizzly Bears are enchanted by player 1's Control Magic and player 1 controls Archangel Avacyn,
// and plays on to the precombat main phase of the turn.
func newAuraGraftGame(t *testing.T, turn int) (g *engine.Game, bears, avacyn, controlMagic engine.ObjectID) {
	t.Helper()

	cfg := engine.Config{Players: make([]engine.PlayerConfig, 3)}
	for p := range cfg.Players {
		cfg.Players[p].Library = []string{"Island", "Island", "Island", "Island", "Island"}
	}
	g = mustNewGameFrom(t, cfg)
	bears = engine.PutOntoBattlefield(g, 2, "Grizzly Bears")
	avacyn = engine.PutOntoBattlefield(g, 1, "Archangel Avacyn")
	controlMagic = engine.PutOntoBattlefield(g, 1, "Control Magic")
	mustAttach(t, g, controlMagic, bears)
	if !controls(g, 1, bears) {
		t.Fatalf("Permanents(1) = %q, want Grizzly Bears under player 1 once Control Magic enchants them", permanentNames(g, 1))
	}
	mustPassUntil(t, g, turn, engine.StepPrecombatMain)
	return g, bears, avacyn, controlMagic
}

// castAuraGraft has player p cast Aura Graft on the Aura.
func castAuraGraft(t *testing.T, g *engine.Game, p engine.PlayerID, aura engine.ObjectID) {
	t.Helper()

	blue := engine.ColorBlue
	mustCastWith(t, g, p, "Aura Graft", engine.CastChoices{Targets: oneEach(engine.TargetObject(aura))}, blue, blue)
}

// TestRule506_4_ControlMagicMovedByAuraGraftTakesBothCreaturesOutOfCombat checks 506.4, 613.1b, 701.3: player 1 attacks player 0 with player 2's Grizzly Bears, which their Control Magic
// gives them, and with their own Archangel Avacyn. Player 2's Aura Graft gains control of Control Magic and attaches it to Avacyn, the only other creature: player 2 controls
// Avacyn, and the Bears are theirs again, so both creatures leave combat and nothing deals combat damage.
func TestRule506_4_ControlMagicMovedByAuraGraftTakesBothCreaturesOutOfCombat(t *testing.T) {
	t.Parallel()

	g, bears, avacyn, controlMagic := newAuraGraftGame(t, 2)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 0}, engine.Attack{Attacker: avacyn, Defender: 0})
	g.PassPriority() // player 2 receives priority

	castAuraGraft(t, g, 2, controlMagic)
	mustResolveStack(t, g)

	if got := g.AttachedTo(controlMagic); got != avacyn {
		t.Fatalf("AttachedTo(Control Magic) = %d, want Archangel Avacyn (%d)", got, avacyn)
	}
	if !controls(g, 2, controlMagic) || !controls(g, 2, avacyn) || !controls(g, 2, bears) {
		t.Fatalf("Permanents(2) = %q, want Control Magic, Archangel Avacyn and Grizzly Bears", permanentNames(g, 2))
	}
	mustPassUntil(t, g, 2, engine.StepEndOfCombat)
	if got := g.Life(0); got != 40 {
		t.Errorf("Life(0) = %d, want 40: both creatures left combat as player 2 gained control of them, and dealt no combat damage", got)
	}
}

// TestRule302_6_AuraGraftMovesControlMagicAndBothCreaturesAreSickForTheirNewController checks 302.6, 613.1b: in player 2's precombat main phase, their Aura Graft gains control of
// Control Magic and attaches it to Archangel Avacyn. Both creatures come under player 2's control this turn, which they haven't controlled since it began, so neither can attack.
func TestRule302_6_AuraGraftMovesControlMagicAndBothCreaturesAreSickForTheirNewController(t *testing.T) {
	t.Parallel()

	g, bears, avacyn, controlMagic := newAuraGraftGame(t, 3)
	castAuraGraft(t, g, 2, controlMagic)
	mustResolveStack(t, g)
	if !controls(g, 2, avacyn) || !controls(g, 2, bears) {
		t.Fatalf("Permanents(2) = %q, want Archangel Avacyn and Grizzly Bears", permanentNames(g, 2))
	}

	mustReachDeclareAttackers(t, g)

	if p, ok := g.DeclaringPlayer(); ok {
		t.Errorf("DeclaringPlayer() = %d, true, want the game to wait on no declaration: neither creature has been under player 2's control since their turn began", p)
	}
}

// TestRule613_8a_AuraGraftCantMoveControlMagicButItsControlTakesTheCreature checks 613.8a(b), 701.3b, 613.7: player 0's Grizzly Bears are enchanted by player 1's Control Magic and
// there is no other creature. Player 2's Aura Graft gains control of Control Magic and can't attach it to another permanent it can enchant, so it stays on the Bears, with the timestamp
// it had. Control Magic's effect is the earlier of the two, but who "you" is for it depends on the later one, which therefore applies first: player 2 controls the Bears.
func TestRule613_8a_AuraGraftCantMoveControlMagicButItsControlTakesTheCreature(t *testing.T) {
	t.Parallel()

	cfg := engine.Config{Players: make([]engine.PlayerConfig, 3)}
	for p := range cfg.Players {
		cfg.Players[p].Library = []string{"Island", "Island", "Island", "Island", "Island"}
	}
	g := mustNewGameFrom(t, cfg)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	controlMagic := engine.PutOntoBattlefield(g, 1, "Control Magic")
	mustAttach(t, g, controlMagic, bears)
	mustPassUntil(t, g, 3, engine.StepPrecombatMain)

	castAuraGraft(t, g, 2, controlMagic)
	mustResolveStack(t, g)

	if got := g.AttachedTo(controlMagic); got != bears {
		t.Errorf("AttachedTo(Control Magic) = %d, want it still on Grizzly Bears (%d)", got, bears)
	}
	if !controls(g, 2, controlMagic) || !controls(g, 2, bears) {
		t.Errorf("Permanents(2) = %q, Permanents(1) = %q, want Control Magic and Grizzly Bears with player 2, who control the Aura that gives them", permanentNames(g, 2), permanentNames(g, 1))
	}
}

// TestRule611_2b_AuraGraftMovesControlMagicOffKelloggAndTheEffectDoesNotBeginAgain checks 611.2b, 613.1b: player 0's Kellogg gains control of player 1's Grizzly Bears, then
// player 1's Control Magic enchants Kellogg, which ends the effect. Player 0's Aura Graft gains control of Control Magic and attaches it to player 1's Llanowar Elves: Kellogg is player 0's
// again, but the effect that gave them the Bears doesn't begin again, so the Bears stay with player 1.
func TestRule611_2b_AuraGraftMovesControlMagicOffKelloggAndTheEffectDoesNotBeginAgain(t *testing.T) {
	t.Parallel()

	g, elves := newSettleGame(t, "Llanowar Elves") // the first creature of the battlefield, which the default chooser takes
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	kellogg := engine.PutOntoBattlefield(g, 0, kelloggName)
	var treasures []engine.ObjectID
	for range 5 {
		treasures = append(treasures, engine.PutTokenOntoBattlefield(g, 0, treasureName))
	}
	mustStealWithKellogg(t, g, kellogg, treasures, bears)
	controlMagic := engine.PutOntoBattlefield(g, 1, "Control Magic")
	mustAttach(t, g, controlMagic, kellogg)
	if !controls(g, 1, bears) || !controls(g, 1, kellogg) {
		t.Fatalf("Permanents(1) = %q, want Kellogg and Grizzly Bears: Kellogg's effect ended", permanentNames(g, 1))
	}

	castAuraGraft(t, g, 0, controlMagic)
	mustResolveStack(t, g)

	if got := g.AttachedTo(controlMagic); got != elves {
		t.Fatalf("AttachedTo(Control Magic) = %d, want Llanowar Elves (%d)", got, elves)
	}
	if !controls(g, 0, kellogg) || !controls(g, 0, elves) || !controls(g, 1, bears) {
		t.Errorf("Permanents(0) = %q, Permanents(1) = %q, want Kellogg and the Elves with player 0, and the Bears with player 1", permanentNames(g, 0), permanentNames(g, 1))
	}
}

// TestRule702_5a_AuraGraftOnFireWhipAttachesItOnlyToACreatureItsNewControllerControls checks 702.5a, 303.4j, 109.5, 701.3: player 1's Fire Whip, "Enchant creature you control", enchants one of their
// Grizzly Bears, and they control a second one. Player 0, who controls Hill Giant, casts Aura Graft on it: "you" in its enchant ability is now player 0, so the only creature it can enchant
// is the Hill Giant, not player 1's other Bears, which it could as long as player 1 controlled it.
func TestRule702_5a_AuraGraftOnFireWhipAttachesItOnlyToACreatureItsNewControllerControls(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	enchanted := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	other := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	fireWhip := engine.PutOntoBattlefield(g, 1, "Fire Whip")
	mustAttach(t, g, fireWhip, enchanted)

	castAuraGraft(t, g, 0, fireWhip)
	mustResolveStack(t, g)

	if got := g.AttachedTo(fireWhip); got != giant {
		t.Errorf("AttachedTo(Fire Whip) = %d, want Hill Giant (%d), not player 1's other Grizzly Bears (%d)", got, giant, other)
	}
	if !controls(g, 0, fireWhip) {
		t.Errorf("Permanents(0) = %q, want Fire Whip", permanentNames(g, 0))
	}
}

// TestRule704_5m_FireWhipTakenByAuraGraftWithNowhereToGoIsPutIntoTheGraveyard checks 704.5m, 702.5a, 109.5: player 1's Fire Whip enchants their Grizzly Bears. Player 0 controls no creature,
// and their Aura Graft gains control of Fire Whip but can't attach it to another creature it can enchant. It stays on the Bears, which player 0 doesn't control: it is attached to
// an illegal object, and is put into its owner's graveyard as a state-based action.
func TestRule704_5m_FireWhipTakenByAuraGraftWithNowhereToGoIsPutIntoTheGraveyard(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	fireWhip := engine.PutOntoBattlefield(g, 1, "Fire Whip")
	mustAttach(t, g, fireWhip, bears)

	castAuraGraft(t, g, 0, fireWhip)
	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(1)); len(got) != 1 || got[0] != "Fire Whip" {
		t.Errorf("Graveyard(1) = %q, Permanents(0) = %q, Permanents(1) = %q, want Fire Whip in its owner's graveyard", got, permanentNames(g, 0), permanentNames(g, 1))
	}
}

// TestRule800_4c_TheCreatureHostageTakerCastIsExiledWhenControlMagicLeavesIt checks 800.4c, 800.4a, 613.1b: in a game of three players, player 0's Hostage Taker takes player 1's
// Grizzly Bears, and player 0 casts them. Player 2's Control Magic takes them. Player 0 loses and leaves: Hostage Taker and the cards they own leave the game, but the Bears are
// controlled by player 2, so they stay. Player 1's Aura Graft then gains control of Control Magic and attaches it to Hill Giant: the Bears, which entered under player 0's control,
// are controlled by a player who has left the game, and are exiled.
func TestRule800_4c_TheCreatureHostageTakerCastIsExiledWhenControlMagicLeavesIt(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 2, "Hill Giant")
	mustCastID(t, g, 0, engine.PutInHand(g, 0, "Hostage Taker")[0], engine.CastChoices{}, U, B, B, B)
	mustResolveStack(t, g)
	var bears engine.ObjectID
	for _, id := range g.Exile() {
		if g.Name(id) == "Grizzly Bears" {
			bears = id
		}
	}
	mustCastID(t, g, 0, bears, engine.CastChoices{}, G, G)
	mustResolveStack(t, g)
	bears = lastIn(g.Permanents(0))
	if g.Name(bears) != "Grizzly Bears" {
		t.Fatalf("Permanents(0) = %q, want the Grizzly Bears player 0 cast", permanentNames(g, 0))
	}
	controlMagic := engine.PutOntoBattlefield(g, 2, "Control Magic")
	mustAttach(t, g, controlMagic, bears)
	engine.SetLife(g, 0, 0)
	g.PassPriority() // player 0 loses and leaves
	if !g.HasLost(0) || !controls(g, 2, bears) {
		t.Fatalf("HasLost(0) = %v, Permanents(2) = %q, want player 0 gone and the Grizzly Bears with player 2, who control Control Magic", g.HasLost(0), permanentNames(g, 2))
	}

	mustPassToPlayer(t, g, 1)
	castAuraGraft(t, g, 1, controlMagic)
	mustResolveStack(t, g)

	if got := g.AttachedTo(controlMagic); got != giant {
		t.Fatalf("AttachedTo(Control Magic) = %d, want Hill Giant (%d)", got, giant)
	}
	if got := names(g, g.Exile()); !slices.Contains(got, "Grizzly Bears") {
		t.Errorf("Exile() = %q, Permanents(0) = %q, Permanents(1) = %q, Permanents(2) = %q, want the Grizzly Bears exiled: no control effect gives them to a player in the game any more",
			got, permanentNames(g, 0), permanentNames(g, 1), permanentNames(g, 2))
	}
	for p := range engine.PlayerID(3) {
		if controls(g, p, bears) {
			t.Errorf("Permanents(%d) = %q, want the Grizzly Bears nobody's", p, permanentNames(g, p))
		}
	}
}
