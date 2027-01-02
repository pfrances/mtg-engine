package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const jaceName = "Jace, Multiverse Architect"

// mustDeclareAttackOnJaceSide has player 0 keep a Jace and a Liliana through to player 1's turn, whose Grizzly Bears then attacks what is named, the player for none,
// with that many Forests to pay with, and returns what the declaration did.
func mustDeclareAttackOnJaceSide(t *testing.T, forests int, chooser engine.Chooser, attacked string) error {
	t.Helper()

	walkers := permanentsNamed(jaceName, "Liliana, the Last Hope")
	walkers[0].Counters = model.CountersOf(model.CounterKindLoyalty, 4)
	walkers[1].Counters = model.CountersOf(model.CounterKindLoyalty, 3)
	lands := slices.Repeat([]string{"Forest"}, forests)
	battlefield := slices.Concat(walkers, theirs(append(lands, "Grizzly Bears")...))
	g := mustGameChoosingAt(t, chooser, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20, Library: engine.NewLibrary("Forest")}},
		Battlefield: battlefield,
	})
	mustPassTo(t, g, 4, model.StepDeclareAttackers)

	attack := model.Attack{Attacker: mustPermanentNamed(t, g, 1, "Grizzly Bears").ID, Defender: 0}
	if attacked != "" {
		attack.Planeswalker = mustPermanentNamed(t, g, 0, attacked).ID
	}
	return g.DeclareAttackers(1, []model.Attack{attack})
}

// TestJaceKeepsTheCreaturesOfAnOpponentWhoDoesntPayFromAttackingYourJaces checks "At the beginning of combat on each opponent's turn, they may pay {2}. If they don't,
// creatures they control can't attack Jaces you control this turn.": you and your other planeswalkers may still be attacked.
func TestJaceKeepsTheCreaturesOfAnOpponentWhoDoesntPayFromAttackingYourJaces(t *testing.T) {
	t.Parallel()

	declining := decliner{declined: []model.Action{model.ActionPayMana}}
	tests := []struct {
		name     string
		forests  int
		chooser  engine.Chooser
		attacked string
		wantErr  error
	}{
		{name: "paid", forests: 2, attacked: jaceName},
		{name: "declined", forests: 2, chooser: declining, attacked: jaceName, wantErr: engine.ErrCantAttack},
		{name: "too_little_mana", forests: 1, attacked: jaceName, wantErr: engine.ErrCantAttack},
		{name: "another_planeswalker", attacked: "Liliana, the Last Hope"},
		{name: "you"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if err := mustDeclareAttackOnJaceSide(t, tc.forests, tc.chooser, tc.attacked); !errors.Is(err, tc.wantErr) {
				t.Errorf("DeclareAttackers() = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

// mustJaceGame returns a main phase of player 0 with Jace, Multiverse Architect at 4 loyalty, then the permanents, over a library of the cards, listed from the bottom.
func mustJaceGame(t *testing.T, library []string, permanents ...engine.Permanent) *engine.Game {
	t.Helper()

	walker := engine.Permanent{Card: jaceName, Counters: model.CountersOf(model.CounterKindLoyalty, 4)}
	s := mainPhase(nil, append([]engine.Permanent{walker}, permanents...)...)
	s.Players[0].Library = engine.NewLibrary(library...)
	return mustGameAt(t, s)
}

// TestJaceDrawsTwoCardsAndPutsOneOnTheBottom checks "+1: Draw two cards, then put a card from your hand on the bottom of your library.".
func TestJaceDrawsTwoCardsAndPutsOneOnTheBottom(t *testing.T) {
	t.Parallel()

	g := mustJaceGame(t, []string{"Island", "Swamp", "Forest"})

	mustActivateAndResolve(t, g, jaceName, 1)

	if hand, library := len(g.Hand(0)), names(g, g.Library(0)); hand != 1 || len(library) != 2 {
		t.Errorf("Hand(0) has %d cards and Library(0) = %q, want 1 card and 2", hand, library)
	}
}

// TestJaceExilesYourCreatureForTheNextCreatureOrPlaneswalkerOfYourLibrary checks "−3: Exile another target planeswalker or creature you control. Reveal cards from
// the top of your library until you reveal a creature or planeswalker card. Put that card onto the battlefield and the rest on the bottom of your library in a random order.".
func TestJaceExilesYourCreatureForTheNextCreatureOrPlaneswalkerOfYourLibrary(t *testing.T) {
	t.Parallel()

	g := mustJaceGame(t, []string{"Island", "Hill Giant", "Forest"}, permanentsNamed("Grizzly Bears")...)

	mustActivateAndResolve(t, g, jaceName, 2, model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID))

	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Grizzly Bears"}) {
		t.Errorf("Exile() = %q, want the Grizzly Bears", got)
	}
	if got, library := countNamed(g, 0, "Hill Giant"), names(g, g.Library(0)); got != 1 || !slices.Equal(library, []string{"Forest", "Island"}) {
		t.Errorf("player 0 controls %d Hill Giant and Library(0) = %q, want 1, with the Forest revealed under the Island", got, library)
	}
}

// TestJaceCanExileNeitherItselfNorAnOpponentsCreature checks "another target planeswalker or creature you control".
func TestJaceCanExileNeitherItselfNorAnOpponentsCreature(t *testing.T) {
	t.Parallel()

	g := mustJaceGame(t, []string{"Forest"}, theirs("Grizzly Bears")...)
	walker := mustPermanentNamed(t, g, 0, jaceName).ID

	for _, target := range []model.ObjectID{walker, mustPermanentNamed(t, g, 1, "Grizzly Bears").ID} {
		err := g.ActivateAbility(0, walker, 2, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(target)}}})
		if !errors.Is(err, engine.ErrIllegalTarget) {
			t.Errorf("ActivateAbility targeting %s = %v, want %v", nameOf(g, target), err, engine.ErrIllegalTarget)
		}
	}
}

// TestJaceCanBeYourCommander checks "Jace, Multiverse Architect can be your commander.".
func TestJaceCanBeYourCommander(t *testing.T) {
	t.Parallel()

	catalog, err := sharedCatalog()
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}

	if err := engine.CheckCommanders(model.FormatCommander, []string{jaceName}, catalog); err != nil {
		t.Errorf("CheckCommanders(Commander, Jace) = %v, want nil", err)
	}
}

// TestJaceLeavesTheJacesOfAnotherPlayerToBeAttacked checks "Jaces you control": player 1 pays the Jace of player 2 but not that of player 0, whose ability, put on the stack
// last (101.4), asks first. The Jace of player 2 may then be attacked, and that of player 0 may not.
func TestJaceLeavesTheJacesOfAnotherPlayerToBeAttacked(t *testing.T) {
	t.Parallel()

	loyalty := model.CountersOf(model.CounterKindLoyalty, 4)
	battlefield := append(theirs("Grizzly Bears", "Forest", "Forest"),
		engine.Permanent{Card: jaceName, Counters: loyalty}, engine.Permanent{Card: jaceName, Owner: 2, EnteredUnder: 2, Counters: loyalty})
	g := mustGameChoosingAt(t, &decliningTheFirstPayment{}, engine.Start{
		Turn: 3, Active: 1, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}, {Life: 20}},
		Battlefield: battlefield,
	})
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	bears := mustPermanentNamed(t, g, 1, "Grizzly Bears").ID

	err := g.DeclareAttackers(1, []model.Attack{{Attacker: bears, Defender: 0, Planeswalker: mustPermanentNamed(t, g, 0, jaceName).ID}})

	if !errors.Is(err, engine.ErrCantAttack) {
		t.Errorf("DeclareAttackers() at the Jace of player 0 = %v, want %v", err, engine.ErrCantAttack)
	}
	mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: bears, Defender: 2, Planeswalker: mustPermanentNamed(t, g, 2, jaceName).ID})
}

// TestJaceKeepsTheCreaturesFromAttackingThatTurnAlone checks "this turn": player 1, who didn't pay as their combat of turn 4 began, pays on the extra turn a Time Warp
// gives them and attacks Jace then.
func TestJaceKeepsTheCreaturesFromAttackingThatTurnAlone(t *testing.T) {
	t.Parallel()

	walker := engine.Permanent{Card: jaceName, Counters: model.CountersOf(model.CounterKindLoyalty, 4)}
	g := mustGameChoosingAt(t, &decliningTheFirstPayment{}, engine.Start{
		Turn: 4, Active: 1, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20, Hand: []string{"Time Warp"}, Library: engine.NewLibrary("Island")}},
		Battlefield: append([]engine.Permanent{walker}, theirs("Island", "Island", "Island", "Island", "Island", "Forest", "Forest", "Grizzly Bears")...),
	})
	for _, island := range g.Permanents(1)[:5] {
		if err := g.TapForMana(1, island, engine.ManaChoice{}); err != nil {
			t.Fatalf("TapForMana(1, Island) returned unexpected error: %v", err)
		}
	}
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(1)}}}); err != nil {
		t.Fatalf("CastSpell(1, Time Warp) returned unexpected error: %v", err)
	}
	passRound(t, g)
	mustPassTo(t, g, 4, model.StepDeclareAttackers)
	mustDeclareAttackersOf(t, g, 1)
	mustPassTo(t, g, 5, model.StepDeclareAttackers)

	mustDeclareAttackersOf(t, g, 1, model.Attack{
		Attacker: mustPermanentNamed(t, g, 1, "Grizzly Bears").ID, Defender: 0, Planeswalker: mustPermanentNamed(t, g, 0, jaceName).ID,
	})
}

// decliningTheFirstPayment declines the first mana it is asked to pay, and chooses as [engine.DefaultChooser] does otherwise.
type decliningTheFirstPayment struct {
	engine.DefaultChooser

	declined bool
}

func (d *decliningTheFirstPayment) Choose(v engine.PlayerView, c choices.Choice) (chosen []int, ok bool) {
	if c.Purpose.Action == model.ActionPayMana && !d.declined {
		d.declined = true
		return nil, true
	}
	return d.DefaultChooser.Choose(v, c)
}

// TestJaceAsksNothingOnYourTurn checks "each opponent's turn": as your combat begins you are asked for no {2}.
func TestJaceAsksNothingOnYourTurn(t *testing.T) {
	t.Parallel()

	g := mustJaceGame(t, []string{"Forest"}, forests(2)...)

	mustPassTo(t, g, 3, model.StepEndOfCombat)

	for _, id := range g.Permanents(0) {
		if mustPermanent(t, g, id).Tapped {
			t.Errorf("%s is tapped, want nothing paid", nameOf(g, id))
		}
	}
}

// TestJacePutsAPlaneswalkerItRevealsOntoTheBattlefield checks "until you reveal a creature or planeswalker card".
func TestJacePutsAPlaneswalkerItRevealsOntoTheBattlefield(t *testing.T) {
	t.Parallel()

	g := mustJaceGame(t, []string{"Hill Giant", "Liliana, the Last Hope"}, permanentsNamed("Grizzly Bears")...)

	mustActivateAndResolve(t, g, jaceName, 2, model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID))

	if walker, giant := countNamed(g, 0, "Liliana, the Last Hope"), countNamed(g, 0, "Hill Giant"); walker != 1 || giant != 0 {
		t.Errorf("player 0 controls %d Liliana and %d Hill Giant, want 1 and 0", walker, giant)
	}
}
