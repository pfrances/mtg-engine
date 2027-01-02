package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestWillieLumpkinStopsTheDrawerFromAttackingItsControllerDuringTheirNextTurn checks "Willie Lumpkin can't be blocked." and "Whenever Willie Lumpkin deals combat damage to
// an opponent, you draw a card and that player may draw a card. If they do, that player can't attack you or permanents you control during their next turn.".
func TestWillieLumpkinStopsTheDrawerFromAttackingItsControllerDuringTheirNextTurn(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		chooser engine.Chooser
		drawn   int
		turn    int
		want    bool
	}{
		{name: "they draw, on their next turn", chooser: drawing(true), drawn: 1, turn: 4},
		{name: "they draw, on the turn after that", chooser: drawing(true), drawn: 1, turn: 6, want: true},
		{name: "they decline, on their next turn", chooser: drawing(false), turn: 4, want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase(nil, permanentsNamed("Willie Lumpkin, Postman")...)
			s.Players[1].Library = engine.NewLibrary("Forest", "Forest", "Forest")
			s.Battlefield = append(s.Battlefield, opponents("Grizzly Bears")...)
			g := mustGameChoosingAt(t, tc.chooser, s)
			willie, bears := g.Permanents(0)[0], g.Permanents(1)[0]
			passRound(g)
			passRound(g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: willie, Defender: 1})
			mustPassTo(t, g, 3, model.StepPostcombatMain)
			if got := len(g.Hand(0)); got != 1 {
				t.Errorf("cards in Willie's controller's hand = %d, want 1", got)
			}
			if got := len(g.Hand(1)); got != tc.drawn {
				t.Errorf("cards in the damaged player's hand = %d, want %d", got, tc.drawn)
			}
			mustPassTo(t, g, tc.turn, model.StepDeclareAttackers)

			err := g.DeclareAttackers(1, []model.Attack{{Attacker: bears, Defender: 0}})

			if got := err == nil; got != tc.want {
				t.Errorf("DeclareAttackers() returned error %v, want an attack: %t", err, tc.want)
			}
		})
	}
}

// TestWillieLumpkinStopsTheDrawerFromAttackingAPlaneswalkerOfItsController checks "that player can't attack you or permanents you control".
func TestWillieLumpkinStopsTheDrawerFromAttackingAPlaneswalkerOfItsController(t *testing.T) {
	t.Parallel()

	s := threePlayers(permanentsNamed("Willie Lumpkin, Postman", "Liliana, the Last Hope")...) // a third player, whom the drawer may still attack
	s.Battlefield[1].Counters = model.CountersOf(model.CounterKindLoyalty, 3)
	s.Battlefield = append(s.Battlefield, opponents("Grizzly Bears")...)
	g := mustGameChoosingAt(t, drawing(true), s)
	willie, liliana, bears := g.Permanents(0)[0], g.Permanents(0)[1], g.Permanents(1)[0]
	passRound(g)
	passRound(g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: willie, Defender: 1})
	mustPassTo(t, g, 4, model.StepDeclareAttackers)

	err := g.DeclareAttackers(1, []model.Attack{{Attacker: bears, Defender: 0, Planeswalker: liliana}})

	if !errors.Is(err, engine.ErrCantAttack) {
		t.Errorf("DeclareAttackers() against the planeswalker = %v, want %v", err, engine.ErrCantAttack)
	}
}

// TestWillieLumpkinLetsTheDrawerAttackInAnExtraTurnAfterTheirNext checks that the prohibition ends with the damaged player's next turn (611.2a): an extra turn they take
// right after it is past it, though Willie Lumpkin's controller hasn't had a turn since.
func TestWillieLumpkinLetsTheDrawerAttackInAnExtraTurnAfterTheirNext(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Willie Lumpkin, Postman")...)
	s.Players[1].Library = engine.NewLibrary("Forest", "Forest", "Forest")
	s.Players[1].Hand = []string{"Time Warp"}
	s.Battlefield = append(s.Battlefield, opponents("Island", "Island", "Island", "Island", "Island", "Grizzly Bears")...)
	g := mustGameChoosingAt(t, drawing(true), s)
	willie, bears := g.Permanents(0)[0], mustPermanentNamed(t, g, 1, "Grizzly Bears").ID
	passRound(g)
	passRound(g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: willie, Defender: 1})
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	timeWarp := g.Hand(1)[0]
	if err := g.CastSpell(1, timeWarp, engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(1)}}}); err != nil {
		t.Fatalf("CastSpell(1, Time Warp) returned unexpected error: %v", err)
	}
	mustPassTo(t, g, 5, model.StepDeclareAttackers)

	if err := g.DeclareAttackers(1, []model.Attack{{Attacker: bears, Defender: 0}}); err != nil {
		t.Errorf("DeclareAttackers() in the extra turn returned unexpected error: %v", err)
	}
}

// drawing draws when it may, if it is true, and doesn't if it is false; it chooses as [engine.DefaultChooser] does otherwise.
type drawing bool

func (d drawing) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	switch {
	case c.Purpose.Action != model.ActionDraw:
		return engine.DefaultChooser{}.Choose(v, c)
	case bool(d):
		return []int{0}, true
	}
	return []int{}, true
}

// TestWillieLumpkinCantBeBlocked checks "Willie Lumpkin can't be blocked.".
func TestWillieLumpkinCantBeBlocked(t *testing.T) {
	t.Parallel()

	g, attacking, defending := mustAttackedGame(t, []string{"Willie Lumpkin, Postman"}, []string{"Grizzly Bears"})

	if err := g.DeclareBlockers(1, []model.Block{{Blocker: defending[0], Attacker: attacking[0]}}); err == nil {
		t.Errorf("DeclareBlockers() returned no error, want Willie Lumpkin unblockable")
	}
}
