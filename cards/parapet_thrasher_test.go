package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const (
	destroyArtifact = "Destroy target artifact that opponent controls."
	damageOthers    = "This creature deals 4 damage to each other opponent."
	exileToPlay     = "Exile the top card of your library. You may play it this turn."
)

// TestParapetThrasherChoosesNoModeTwiceInATurn checks "choose one that hasn't been chosen this turn": as two Dragons deal combat damage to two opponents, the second
// ability is offered the two modes the first didn't take, and on your next turn the three are offered again.
func TestParapetThrasherChoosesNoModeTwiceInATurn(t *testing.T) {
	t.Parallel()

	chooser := &recordingModes{}
	g := mustGameChoosingAt(t, chooser, thrasherStart("Parapet Thrasher", "Firespitter Whelp"))

	mustAttackWith(t, g, []string{"Parapet Thrasher", "Firespitter Whelp"}, []model.PlayerID{1, 2})

	want := [][]string{{destroyArtifact, damageOthers, exileToPlay}, {damageOthers, exileToPlay}}
	if !slices.EqualFunc(chooser.offered, want, slices.Equal) {
		t.Errorf("modes offered = %q, want %q", chooser.offered, want)
	}

	chooser.offered = nil
	mustPassTo(t, g, 6, model.StepPrecombatMain)
	mustAttackWith(t, g, []string{"Parapet Thrasher"}, []model.PlayerID{2})

	want = [][]string{{destroyArtifact, damageOthers, exileToPlay}}
	if !slices.EqualFunc(chooser.offered, want, slices.Equal) {
		t.Errorf("modes offered on the next turn = %q, want %q", chooser.offered, want)
	}
}

// TestParapetThrasherRemembersItsOwnModes checks that "hasn't been chosen" is of each Parapet Thrasher's ability: the second one is offered all three after the first chose.
func TestParapetThrasherRemembersItsOwnModes(t *testing.T) {
	t.Parallel()

	chooser := &recordingModes{}
	g := mustGameChoosingAt(t, chooser, thrasherStart("Parapet Thrasher", "Parapet Thrasher"))
	thrashers := g.Permanents(0)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: thrashers[0], Defender: 1}, model.Attack{Attacker: thrashers[1], Defender: 1})
	mustPassTo(t, g, 3, model.StepPostcombatMain)

	all := []string{destroyArtifact, damageOthers, exileToPlay}
	if want := [][]string{all, all}; !slices.EqualFunc(chooser.offered, want, slices.Equal) {
		t.Errorf("modes offered = %q, want %q", chooser.offered, want)
	}
}

// TestParapetThrasherAbilityWithNoModeLeftIsRemoved checks that the fourth trigger of a turn, every mode chosen, asks nothing and does nothing (603.3c).
func TestParapetThrasherAbilityWithNoModeLeftIsRemoved(t *testing.T) {
	t.Parallel()

	dragons := []string{"Parapet Thrasher", "Firespitter Whelp", "Firespitter Whelp", "Firespitter Whelp"}
	start := engine.Start{Turn: 3, Step: model.StepPrecombatMain, Battlefield: permanentsNamed(dragons...)}
	for p := range model.PlayerID(5) {
		start.Players = append(start.Players, engine.PlayerStart{Life: 20, Library: engine.NewLibrary("Mountain")})
		if p > 0 { // an artifact to destroy for each opponent, so that no mode lacks a target
			start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Sol Ring", Owner: p, EnteredUnder: p})
		}
	}
	chooser := &recordingModes{}
	g := mustGameChoosingAt(t, chooser, start)
	attacks := make([]model.Attack, len(dragons))
	for i, id := range g.Permanents(0) { // player 0 controls the Dragons alone
		attacks[i] = model.Attack{Attacker: id, Defender: model.PlayerID(i + 1)}
	}

	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, attacks...)
	mustPassTo(t, g, 3, model.StepPostcombatMain)

	all := []string{destroyArtifact, damageOthers, exileToPlay}
	if want := [][]string{all, {damageOthers, exileToPlay}}; !slices.EqualFunc(chooser.offered, want, slices.Equal) {
		t.Errorf("modes offered = %q, want %q, the third mode being left to the third trigger without asking", chooser.offered, want)
	}
}

// TestParapetThrasherIgnoresWhatIsNotADragonYouControl checks "Dragons you control": neither your creature that is no Dragon nor another player's Dragon
// dealing combat damage to your opponent triggers it.
func TestParapetThrasherIgnoresWhatIsNotADragonYouControl(t *testing.T) {
	t.Parallel()

	start := thrasherStart("Parapet Thrasher", "Grizzly Bears")
	start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Firespitter Whelp", Owner: 1, EnteredUnder: 1})
	chooser := &recordingModes{}
	g := mustGameChoosingAt(t, chooser, start)

	mustAttackWith(t, g, []string{"Grizzly Bears"}, []model.PlayerID{1})
	mustPassTo(t, g, 4, model.StepDeclareAttackers)
	whelp := mustPermanentNamed(t, g, 1, "Firespitter Whelp").ID
	if err := g.DeclareAttackers(1, []model.Attack{{Attacker: whelp, Defender: 2}}); err != nil {
		t.Fatalf("DeclareAttackers(1, Firespitter Whelp) returned unexpected error: %v", err)
	}
	mustPassTo(t, g, 4, model.StepPostcombatMain)

	if got := lifeOfEach(g); !slices.Equal(got, []int{20, 18, 18}) {
		t.Fatalf("life of each player = %v, want [20 18 18], both creatures having dealt combat damage", got)
	}
	if len(chooser.offered) != 0 {
		t.Errorf("modes offered = %q, want none", chooser.offered)
	}
}

// TestParapetThrasherDestroysAnArtifactOfTheOpponentDealtDamage checks "destroy target artifact that opponent controls".
func TestParapetThrasherDestroysAnArtifactOfTheOpponentDealtDamage(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, choosingText{action: model.ActionChooseMode, text: destroyArtifact}, thrasherStart("Parapet Thrasher"))

	mustAttackWith(t, g, []string{"Parapet Thrasher"}, []model.PlayerID{2})

	if got := names(g, g.Permanents(2)); len(got) != 0 {
		t.Errorf("player 2's permanents = %v, want none", got)
	}
	if got := names(g, g.Permanents(1)); !slices.Equal(got, []string{"Sol Ring"}) {
		t.Errorf("player 1's permanents = %v, want [Sol Ring]", got)
	}
}

// TestParapetThrasherDamagesEachOtherOpponent checks "4 damage to each other opponent": not the opponent dealt the combat damage.
func TestParapetThrasherDamagesEachOtherOpponent(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, choosingText{action: model.ActionChooseMode, text: damageOthers}, thrasherStart("Parapet Thrasher"))

	mustAttackWith(t, g, []string{"Parapet Thrasher"}, []model.PlayerID{1})

	if got := lifeOfEach(g); !slices.Equal(got, []int{20, 16, 16}) {
		t.Errorf("life totals = %v, want [20 16 16]", got) // 4 combat damage to player 1
	}
}

// TestParapetThrasherPlaysTheCardItExiles checks "exile the top card of your library. You may play it this turn".
func TestParapetThrasherPlaysTheCardItExiles(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, choosingText{action: model.ActionChooseMode, text: exileToPlay}, thrasherStart("Parapet Thrasher"))

	mustAttackWith(t, g, []string{"Parapet Thrasher"}, []model.PlayerID{1})

	exiled := g.Exile()
	if len(exiled) != 1 {
		t.Fatalf("cards exiled = %v, want one", names(g, exiled))
	}
	if _, err := g.PlayLand(0, exiled[0]); err != nil {
		t.Errorf("PlayLand(0, %d) returned unexpected error: %v", exiled[0], err)
	}
}

// thrasherStart is player 0's main phase with the creatures, facing two opponents with a Sol Ring each.
func thrasherStart(creatures ...string) engine.Start {
	s := threePlayers(permanentsNamed(creatures...)...)
	s.Players[0].Library = engine.NewLibrary("Mountain", "Mountain", "Mountain")
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Sol Ring", Owner: 1, EnteredUnder: 1}, engine.Permanent{Card: "Sol Ring", Owner: 2, EnteredUnder: 2})
	return s
}

// recordingModes records the modes offered each time, and chooses as [engine.DefaultChooser] does.
type recordingModes struct {
	engine.DefaultChooser

	offered [][]string
}

func (r *recordingModes) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionChooseMode {
		var texts []string
		for _, o := range c.Options {
			texts = append(texts, o.Text)
		}
		r.offered = append(r.offered, texts)
	}
	return r.DefaultChooser.Choose(v, c)
}
