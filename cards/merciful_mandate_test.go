package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// Outside a combat phase, Merciful Mandate only untaps (725.2g).
func TestMercifulMandateUntapsYourCreatures(t *testing.T) {
	t.Parallel()

	s := mandateStart()
	s.Battlefield[0].Tapped = true
	s.Battlefield[1].Tapped = true
	s.Battlefield = append(s.Battlefield, opponents("Grizzly Bears")...)
	s.Battlefield[len(s.Battlefield)-1].Tapped = true
	g := mustGameAt(t, s)
	mustCastMandateAndResolve(t, g)

	for _, id := range g.Permanents(0)[:2] {
		if mustPermanent(t, g, id).Tapped {
			t.Errorf("Object(%s).Tapped after Merciful Mandate = true, want false", mustObject(t, g, id).Name)
		}
	}
	if !mustPermanent(t, g, g.Permanents(1)[0]).Tapped {
		t.Error("Object(the opponent's Grizzly Bears).Tapped = false, want true")
	}
	if got, want := g.Step(), model.StepPrecombatMain; got != want {
		t.Errorf("Step() after Merciful Mandate in a main phase = %v, want %v", got, want)
	}
}

// Ending the combat phase exiles Merciful Mandate, removes the attacker from combat before it deals damage and goes on to the postcombat main phase (725.2b, 725.2d).
func TestMercifulMandateEndsTheCombatPhase(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mandateStart())
	mustAttackWithBears(t, g)
	mustCastMandateAndResolve(t, g)

	if got, want := g.Step(), model.StepPostcombatMain; got != want {
		t.Errorf("Step() after Merciful Mandate in combat = %v, want %v", got, want)
	}
	if got, want := names(g, g.Exile()), []string{"Merciful Mandate"}; !slices.Equal(got, want) {
		t.Errorf("Exile() after Merciful Mandate = %v, want %v", got, want)
	}
	if got, want := mustPlayer(t, g, 1).Life, 20; got != want {
		t.Errorf("Player(1).Life after Merciful Mandate = %d, want %d", got, want)
	}
}

// The player may let the combat phase go on.
func TestMercifulMandateMayLetCombatGoOn(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, decliner{declined: []model.Action{0}}, mandateStart())
	mustAttackWithBears(t, g)
	mustCastMandateAndResolve(t, g)

	if got, want := g.Step(), model.StepDeclareAttackers; got != want {
		t.Errorf("Step() after declining = %v, want %v", got, want)
	}
	mustPassTo(t, g, g.Turn(), model.StepPostcombatMain)
	if got, want := mustPlayer(t, g, 1).Life, 18; got != want {
		t.Errorf("Player(1).Life after the attack = %d, want %d", got, want)
	}
}

// Every other object on the stack is exiled too: a spell goes to exile and an ability ceases to exist, neither resolving (725.2b).
func TestMercifulMandateExilesTheStack(t *testing.T) {
	t.Parallel()

	s := mandateStart()
	s.Players[1].Hand = []string{"Abrade"}
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Mother of Runes"})
	s.Battlefield = append(s.Battlefield, opponents("Mountain", "Mountain")...)
	g := mustGameAt(t, s)
	mustAttackWithBears(t, g)
	bears := g.Permanents(0)[0]
	mother := mustPermanentNamed(t, g, 0, "Mother of Runes").ID
	if err := g.ActivateAbility(0, mother, 0, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Mother of Runes) returned unexpected error: %v", err)
	}
	mustPass(t, g, 0)
	mustTapAll(t, g, 1, "Mountain")
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Modes: []int{0}, Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
		t.Fatalf("CastSpell(1, Abrade) returned unexpected error: %v", err)
	}
	mustPass(t, g, 1)
	mustTapAll(t, g, 0, "Plains")
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Merciful Mandate) returned unexpected error: %v", err)
	}
	passRound(t, g)

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() after Merciful Mandate = %v, want none", names(g, got))
	}
	got := names(g, g.Exile())
	slices.Sort(got)
	if want := []string{"Abrade", "Merciful Mandate"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %v, want %v", got, want)
	}
	if _, ok := g.Object(bears); !ok {
		t.Errorf("Grizzly Bears, which Abrade targeted, has left the battlefield")
	}
}

// The end of combat step is skipped, so "Exile that token at end of combat" doesn't happen in this combat (725.2e).
func TestMercifulMandateSkipsTheEndOfCombatStep(t *testing.T) {
	t.Parallel()

	s := mandateStart()
	s.Battlefield = append(s.Battlefield, engine.Permanent{
		Card: "U.S.S. Stargazer, Here and There", Counters: model.CountersOf(model.CounterKindCharge, 6),
	})
	g := mustGameAt(t, s)
	mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
	mustAttack(t, g, mustPermanentNamed(t, g, 0, "U.S.S. Stargazer, Here and There").ID)
	mustResolveStack(t, g)
	mustCastMandateAndResolve(t, g)
	mustPassTo(t, g, g.Turn(), model.StepEnd)

	if got := tappedOf(t, g, "Spacecraft Illusion Token"); len(got) != 1 {
		t.Errorf("%d Illusions remain, want 1", len(got))
	}
}

// mustTapAll has the player tap each of their permanents with the name for mana.
func mustTapAll(t *testing.T, g *engine.Game, p model.PlayerID, name string) {
	t.Helper()

	for _, id := range g.Permanents(p) {
		if mustObject(t, g, id).Name == name {
			if err := g.TapForMana(p, id, engine.ManaChoice{}); err != nil {
				t.Fatalf("TapForMana(%d, %s) returned unexpected error: %v", p, name, err)
			}
		}
	}
}

// mustAttackWithBears has player 0 attack player 1 with their first Grizzly Bears, up to their receiving priority in the declare attackers step.
func mustAttackWithBears(t *testing.T, g *engine.Game) {
	t.Helper()

	mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
	mustAttack(t, g, g.Permanents(0)[0])
}

// mandateStart is a start of player 0's main phase with two creatures and the mana for Merciful Mandate, which they hold.
func mandateStart() engine.Start {
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Merciful Mandate"}, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
		},
		Battlefield: []engine.Permanent{{Card: "Grizzly Bears"}, {Card: "Grizzly Bears"}, {Card: "Plains"}, {Card: "Plains"}},
	}
}

// mustCastMandateAndResolve has player 0 cast Merciful Mandate, the only card of their hand, and everyone pass until the stack is empty.
func mustCastMandateAndResolve(t *testing.T, g *engine.Game) {
	t.Helper()

	mustTapAll(t, g, 0, "Plains")
	mustCastFromHandAndResolve(t, g)
}
