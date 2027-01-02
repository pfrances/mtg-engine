package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const archnemesis = "Archnemesis"

// archnemesisStart is player 0's main phase in a game of three with Archnemesis in hand, the mana for it and a Hill Giant.
func archnemesisStart() engine.Start {
	players := make([]engine.PlayerStart, 3)
	for p := range players {
		players[p] = engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Island", "Island", "Island", "Island")}
	}
	players[0].Hand = []string{archnemesis}
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain, Players: players,
		Battlefield: []engine.Permanent{{Card: "Hill Giant"}, {Card: "Island"}, {Card: "Swamp"}, {Card: "Island"}},
	}
}

// mustEnchant casts Archnemesis on the player.
func mustEnchant(t *testing.T, g *engine.Game, p model.PlayerID) {
	t.Helper()

	card := mustInHand(t, g, archnemesis)
	if err := g.CastSpell(0, card, engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(p)}}}); err != nil {
		t.Fatalf("CastSpell(0, %s, targeting player %d) returned unexpected error: %v", archnemesis, p, err)
	}
	mustResolveStack(t, g)
}

// TestArchnemesisEnchantsAnOpponent checks "Enchant opponent": the spell targets an opponent, and it enters attached to them and stays; its controller can't be targeted.
func TestArchnemesisEnchantsAnOpponent(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, archnemesisStart())
	card := mustInHand(t, g, archnemesis)
	err := g.CastSpell(0, card, engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(0)}}})
	if !errors.Is(err, engine.ErrIllegalTarget) {
		t.Fatalf("CastSpell(0, %s, targeting yourself) error = %v, want %v", archnemesis, err, engine.ErrIllegalTarget)
	}

	mustEnchant(t, g, 2)
	passRound(g)

	if p, ok := mustEnchantedPlayer(t, g); !ok || p != 2 {
		t.Errorf("enchanted player = %d, %t, want 2, true", p, ok)
	}
}

// TestArchnemesisDrainsTheEnchantedPlayerYouAttack checks "whenever you attack enchanted player, that player loses 2 life. You draw a card and gain 2 life": for
// an attack on the enchanted player, and none on another.
func TestArchnemesisDrainsTheEnchantedPlayerYouAttack(t *testing.T) {
	t.Parallel()

	for name, c := range map[string]struct {
		attacked                  model.PlayerID
		yourLife, theirLife, hand int
	}{
		"enchanted": {attacked: 1, yourLife: 22, theirLife: 18, hand: 1},
		"another":   {attacked: 2, yourLife: 20, theirLife: 20, hand: 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, archnemesisStart())
			mustEnchant(t, g, 1)

			mustAttackWithGiant(t, g, c.attacked)

			if yours, theirs := mustPlayer(t, g, 0).Life, mustPlayer(t, g, 1).Life; yours != c.yourLife || theirs != c.theirLife {
				t.Errorf("life = %d and %d, want %d and %d", yours, theirs, c.yourLife, c.theirLife)
			}
			if got := len(g.Hand(0)); got != c.hand {
				t.Errorf("len(Hand(0)) = %d, want %d", got, c.hand)
			}
		})
	}
}

// TestArchnemesisIgnoresAttacksBetweenOthers checks "you" in both abilities: player 2 attacks the enchanted player, which drains nobody and moves nothing.
func TestArchnemesisIgnoresAttacksBetweenOthers(t *testing.T) {
	t.Parallel()

	s := archnemesisStart()
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Grizzly Bears", Owner: 2, EnteredUnder: 2})
	g := mustGameAt(t, s)
	mustEnchant(t, g, 1)
	mustPassTo(t, g, 5, model.StepDeclareAttackers)
	bears := g.Permanents(2)[0]

	if err := g.DeclareAttackers(2, []model.Attack{{Attacker: bears, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers(2, Grizzly Bears at player 1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if p, _ := mustEnchantedPlayer(t, g); p != 1 || mustPlayer(t, g, 1).Life != 20 || mustPlayer(t, g, 0).Life != 20 {
		t.Errorf("enchanted player = %d, life = %d and %d, want 1, 20 and 20", p, mustPlayer(t, g, 0).Life, mustPlayer(t, g, 1).Life)
	}
}

// TestArchnemesisFollowsAPlayerWhoAttacksYou checks "whenever a player attacks you, you may attach this Aura to that player": from player 1 to player 2, who attacks.
func TestArchnemesisFollowsAPlayerWhoAttacksYou(t *testing.T) {
	t.Parallel()

	s := archnemesisStart()
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Grizzly Bears", Owner: 2, EnteredUnder: 2})
	g := mustGameAt(t, s)
	mustEnchant(t, g, 1)
	mustPassTo(t, g, 5, model.StepDeclareAttackers)
	bears := g.Permanents(2)[0]

	if err := g.DeclareAttackers(2, []model.Attack{{Attacker: bears, Defender: 0}}); err != nil {
		t.Fatalf("DeclareAttackers(2, Grizzly Bears at player 0) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if p, ok := mustEnchantedPlayer(t, g); !ok || p != 2 {
		t.Errorf("enchanted player = %d, %t, want 2, true", p, ok)
	}
}

// TestArchnemesisStaysWhenTheAttackerHasProtection checks 702.16c and 701.3b: player 2, protected from enchantments by their Serra's Emissary, attacks you, and
// the Aura can't be attached to them, so it stays on player 1.
func TestArchnemesisStaysWhenTheAttackerHasProtection(t *testing.T) {
	t.Parallel()

	s := archnemesisStart()
	s.Players[2].Hand = []string{"Serra's Emissary"}
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Grizzly Bears", Owner: 2, EnteredUnder: 2})
	for range 7 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Plains", Owner: 2, EnteredUnder: 2})
	}
	g := mustGameChoosingAt(t, answering{action: model.ActionChooseCardType, text: model.CardTypeEnchantment.String()}, s)
	mustEnchant(t, g, 1)
	bears := mustPermanentNamed(t, g, 2, "Grizzly Bears").ID
	mustPassTo(t, g, 5, model.StepPrecombatMain)
	if err := g.CastSpell(2, g.Hand(2)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(2, Serra's Emissary) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustPassTo(t, g, 5, model.StepDeclareAttackers)

	if err := g.DeclareAttackers(2, []model.Attack{{Attacker: bears, Defender: 0}}); err != nil {
		t.Fatalf("DeclareAttackers(2, Grizzly Bears at player 0) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if p, ok := mustEnchantedPlayer(t, g); !ok || p != 1 {
		t.Errorf("enchanted player = %d, %t, want 1, true", p, ok)
	}
}

// TestArchnemesisIsPutIntoTheGraveyardAsTheEnchantedPlayerLeaves checks 303.4c and 704.5m.
func TestArchnemesisIsPutIntoTheGraveyardAsTheEnchantedPlayerLeaves(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, archnemesisStart())
	mustEnchant(t, g, 1)

	if err := g.Concede(1); err != nil {
		t.Fatalf("Concede(1) returned unexpected error: %v", err)
	}
	passRound(g)

	if got := names(g, g.Graveyard(0)); len(got) != 1 || got[0] != archnemesis {
		t.Errorf("Graveyard(0) = %q, want %s", got, archnemesis)
	}
}

// TestArchnemesisLeavesAPlayerWhoGainsProtection checks 702.16c: Teferi's Protection gives the enchanted player protection from everything.
func TestArchnemesisLeavesAPlayerWhoGainsProtection(t *testing.T) {
	t.Parallel()

	s := archnemesisStart()
	s.Players[1].Hand = []string{"Teferi's Protection"}
	for range 3 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Plains", Owner: 1, EnteredUnder: 1})
	}
	g := mustGameAt(t, s)
	mustEnchant(t, g, 1)
	g.PassPriority()

	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(1, Teferi's Protection) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	passRound(g)

	if got := names(g, g.Graveyard(0)); len(got) != 1 || got[0] != archnemesis {
		t.Errorf("Graveyard(0) = %q, want %s", got, archnemesis)
	}
}

// TestArchnemesisReturnedToTheBattlefieldEnchantsAnOpponent checks 303.4f: put onto the battlefield without being cast, by Sun Titan, it enchants the player
// its controller chooses.
func TestArchnemesisReturnedToTheBattlefieldEnchantsAnOpponent(t *testing.T) {
	t.Parallel()

	s := archnemesisStart()
	s.Players[0].Hand = []string{"Sun Titan"}
	s.Players[0].Graveyard = []string{archnemesis}
	for range 6 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Plains"})
	}
	g := mustGameAt(t, s)

	mustCast(t, g, "Sun Titan")
	mustResolveStack(t, g)

	if p, ok := mustEnchantedPlayer(t, g); !ok || p == 0 {
		t.Errorf("enchanted player = %d, %t, want an opponent", p, ok)
	}
}

// TestArchnemesisMayStay checks "you may attach": declining, player 2 having attacked you, leaves it on player 1.
func TestArchnemesisMayStay(t *testing.T) {
	t.Parallel()

	s := archnemesisStart()
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Grizzly Bears", Owner: 2, EnteredUnder: 2})
	g := mustGameChoosingAt(t, decliningToAttach{}, s)
	mustEnchant(t, g, 1)
	mustPassTo(t, g, 5, model.StepDeclareAttackers)

	if err := g.DeclareAttackers(2, []model.Attack{{Attacker: g.Permanents(2)[0], Defender: 0}}); err != nil {
		t.Fatalf("DeclareAttackers(2, Grizzly Bears at player 0) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if p, ok := mustEnchantedPlayer(t, g); !ok || p != 1 {
		t.Errorf("enchanted player = %d, %t, want 1, true", p, ok)
	}
}

// TestArchnemesisTakenByAnotherPlayer checks "opponent", which is its controller's (303.4c, 704.5m): the enchanted player taking it with Confiscate, it enchants
// its own controller and goes to the graveyard; player 2 taking it, it stays on player 1.
func TestArchnemesisTakenByAnotherPlayer(t *testing.T) {
	t.Parallel()

	t.Run("by_the_enchanted_player", func(t *testing.T) {
		t.Parallel()

		g := mustConfiscateArchnemesis(t, 1)

		if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{archnemesis}) {
			t.Errorf("Graveyard(0) = %q, want %s", got, archnemesis)
		}
	})
	t.Run("by_a_third_player", func(t *testing.T) {
		t.Parallel()

		g := mustConfiscateArchnemesis(t, 2)

		if p, ok := mustPermanentNamed(t, g, 2, archnemesis).AttachedPlayer.Player(); !ok || p != 1 {
			t.Errorf("enchanted player = %d, %t, want 1, true", p, ok)
		}
	})
}

// TestArchnemesisCantTargetAPlayerWithHexproof checks "Enchant opponent" as a target (303.4, 702.11d): Leyline of Sanctity keeps player 1 from being one.
func TestArchnemesisCantTargetAPlayerWithHexproof(t *testing.T) {
	t.Parallel()

	s := archnemesisStart()
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Leyline of Sanctity", Owner: 1, EnteredUnder: 1})
	g := mustGameAt(t, s)

	err := g.CastSpell(0, mustInHand(t, g, archnemesis), engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(1)}}})

	if !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("CastSpell(0, %s, targeting player 1) = %v, want %v", archnemesis, err, engine.ErrIllegalTarget)
	}
}

// TestArchnemesisIsNotResolvedOnAPlayerWhoLeft checks 608.3c: the targeted player leaving the game before the spell resolves, it is put into the graveyard.
func TestArchnemesisIsNotResolvedOnAPlayerWhoLeft(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, archnemesisStart())
	mustCast(t, g, archnemesis, model.TargetPlayer(1))
	if err := g.Concede(1); err != nil {
		t.Fatalf("Concede(1) returned unexpected error: %v", err)
	}

	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{archnemesis}) {
		t.Errorf("Graveyard(0) = %q, want %s", got, archnemesis)
	}
}

// TestArchnemesisPhasedOutIsPutIntoTheGraveyardWhenItPhasesInToAPlayerWhoLeft checks 303.4c with a phased-out Aura: Teferi's Protection has it phased out as the
// enchanted player leaves, and it goes to the graveyard once it has phased back in.
func TestArchnemesisPhasedOutIsPutIntoTheGraveyardWhenItPhasesInToAPlayerWhoLeft(t *testing.T) {
	t.Parallel()

	s := archnemesisStart()
	s.Players[0].Hand = append(s.Players[0].Hand, "Teferi's Protection")
	for range 3 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Plains"})
	}
	g := mustGameAt(t, s)
	mustEnchant(t, g, 1)
	mustCastAndResolve(t, g, "Teferi's Protection")
	if err := g.Concede(1); err != nil {
		t.Fatalf("Concede(1) returned unexpected error: %v", err)
	}

	mustPassTo(t, g, 5, model.StepPrecombatMain) // player 2's turn, player 1's being gone
	mustPassTo(t, g, 6, model.StepPrecombatMain) // player 0's turn, as whose untap step it phases in

	if got := names(g, g.Graveyard(0)); !slices.Contains(got, archnemesis) {
		t.Errorf("Graveyard(0) = %q, want %s", got, archnemesis)
	}
}

// TestACopyOfArchnemesisAttachedToNothingIsPutIntoTheGraveyard checks 704.5m: Mirage Mirror, becoming a copy of Archnemesis, is an Aura attached to nothing.
func TestACopyOfArchnemesisAttachedToNothingIsPutIntoTheGraveyard(t *testing.T) {
	t.Parallel()

	s := archnemesisStart()
	s.Battlefield = append(s.Battlefield,
		engine.Permanent{Card: "Mirage Mirror"}, engine.Permanent{Card: "Island"}, engine.Permanent{Card: "Island"}, engine.Permanent{Card: "Island"})
	g := mustGameAt(t, s)
	mustEnchant(t, g, 1)
	mirror, aura := mustPermanentNamed(t, g, 0, "Mirage Mirror").ID, mustPermanentNamed(t, g, 0, archnemesis).ID

	if err := g.ActivateAbility(0, mirror, 0, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(aura)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Mirage Mirror) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Mirage Mirror"}) {
		t.Errorf("Graveyard(0) = %q, want the Mirage Mirror", got)
	}
}

// TestArchnemesisReturnedByOpenTheVaultsEnchantsAnOpponent checks 303.4f with an effect that targets nothing (702.11d): it enchants an opponent, one with
// hexproof from Leyline of Sanctity included.
func TestArchnemesisReturnedByOpenTheVaultsEnchantsAnOpponent(t *testing.T) {
	t.Parallel()

	for name, leyline := range map[string]bool{"no_hexproof": false, "every_opponent_has_hexproof": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := archnemesisStart()
			s.Players[0].Hand = []string{"Open the Vaults"}
			s.Players[0].Graveyard = []string{archnemesis}
			for range 6 {
				s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Plains"})
			}
			if leyline {
				for _, p := range []model.PlayerID{1, 2} {
					s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Leyline of Sanctity", Owner: p, EnteredUnder: p})
				}
			}
			g := mustGameAt(t, s)

			mustCastAndResolve(t, g, "Open the Vaults")

			if p, ok := mustEnchantedPlayer(t, g); !ok || p == 0 {
				t.Errorf("enchanted player = %d, %t, want an opponent", p, ok)
			}
		})
	}
}

// mustAttackWithGiant has player 0's Hill Giant attack the player, and resolves what that triggers.
func mustAttackWithGiant(t *testing.T, g *engine.Game, p model.PlayerID) {
	t.Helper()

	mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
	giant := g.Permanents(0)[0]
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: giant, Defender: p}}); err != nil {
		t.Fatalf("DeclareAttackers(0, Hill Giant at player %d) returned unexpected error: %v", p, err)
	}
	mustResolveStack(t, g)
}

// mustConfiscateArchnemesis is a game in which player p has taken with Confiscate player 0's Archnemesis, on player 1.
func mustConfiscateArchnemesis(t *testing.T, p model.PlayerID) *engine.Game {
	t.Helper()

	s := archnemesisStart()
	s.Players[p].Hand = []string{"Confiscate"}
	for range 6 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Island", Owner: p, EnteredUnder: p})
	}
	g := mustGameAt(t, s)
	mustEnchant(t, g, 1)
	aura := mustPermanentNamed(t, g, 0, archnemesis).ID
	mustPassTo(t, g, 3+int(p), model.StepPrecombatMain)
	confiscate := g.Hand(p)[0]
	if err := g.CastSpell(p, confiscate, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(aura)}}}); err != nil {
		t.Fatalf("CastSpell(%d, Confiscate) returned unexpected error: %v", p, err)
	}
	mustResolveStack(t, g)
	return g
}

// mustEnchantedPlayer returns the player that player 0's Archnemesis enchants, and whether it enchants one.
func mustEnchantedPlayer(t *testing.T, g *engine.Game) (model.PlayerID, bool) {
	t.Helper()

	return mustPermanentNamed(t, g, 0, archnemesis).AttachedPlayer.Player()
}
