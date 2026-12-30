package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// reactorStart is player 0's main phase, with Ambulatory Reactor and the permanents beside it, and the card in their hand.
func reactorStart(t *testing.T, hand string, beside ...string) *engine.Game {
	t.Helper()

	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{hand}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Ambulatory Reactor"}},
	}
	for _, name := range beside {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name})
	}
	return mustGameAt(t, s)
}

// mustCastAction returns the listed action of player 0 casting the card, and fails the test if there is none.
func mustCastAction(t *testing.T, g *engine.Game, card model.ObjectID) engine.Action {
	t.Helper()

	actions := g.Actions(0)
	i := slices.IndexFunc(actions, func(a engine.Action) bool { return a.Kind == engine.ActionKindCast && a.Object == card })
	if i < 0 {
		t.Fatalf("Actions(0) = %v, want casting %s listed", actions, mustObject(t, g, card).Name)
	}
	return actions[i]
}

// TestAmbulatoryReactorsManaCastsArtifactSpellsOnly checks "Artifact creatures you control have "{T}: Add {C}. Spend this mana only to cast an artifact spell or activate
// an ability of an artifact source."": Sol Ring is cast with the Reactor's mana, Grizzly Bears, which needs it for {1} beside a Forest, isn't (106.6).
func TestAmbulatoryReactorsManaCastsArtifactSpellsOnly(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		hand   string
		beside []string
		want   bool
	}{
		{name: "an artifact spell", hand: "Sol Ring", want: true},
		{name: "a creature spell that is no artifact", hand: "Grizzly Bears", beside: []string{"Forest"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := reactorStart(t, tc.hand, tc.beside...)
			if got := mustCastAction(t, g, g.Hand(0)[0]).Payable; got != tc.want {
				t.Errorf("Actions(0) lists casting %s with Payable %t, want %t", tc.hand, got, tc.want)
			}
			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); (err == nil) != tc.want {
				t.Errorf("CastSpell(0, %s) returned error %v, want cast %t", tc.hand, err, tc.want)
			}
		})
	}
}

// TestAmbulatoryReactorsFloatingManaIsSpentFirst checks which {C} of two pays Sol Ring's {1}: the Reactor's, which casts less, so Mind Stone's stays in the pool and casts Grizzly Bears
// beside a Forest.
func TestAmbulatoryReactorsFloatingManaIsSpentFirst(t *testing.T) {
	t.Parallel()

	g := reactorStart(t, "Sol Ring", "Mind Stone", "Forest")
	for i, choice := range []engine.ManaChoice{{Ability: 1}, {}} { // the Reactor's is granted, after the static ability that grants it
		if err := g.TapForMana(0, g.Permanents(0)[i], choice); err != nil {
			t.Fatalf("TapForMana(0, %s) returned unexpected error: %v", mustObject(t, g, g.Permanents(0)[i]).Name, err)
		}
	}
	mustCastFromHandAndResolve(t, g)

	if got := mustPlayer(t, g, 0).ManaPool[model.ColorColorless]; got != 1 {
		t.Fatalf("Player(0).ManaPool[Colorless] after casting Sol Ring = %d, want 1", got)
	}
}

// TestAmbulatoryReactorsManaActivatesAbilitiesOfArtifacts checks "... or activate an ability of an artifact source.": Mind Stone's "{1}, {T}, Sacrifice this artifact: Draw a card." is paid with it.
func TestAmbulatoryReactorsManaActivatesAbilitiesOfArtifacts(t *testing.T) {
	t.Parallel()

	g := reactorStart(t, "Sol Ring", "Mind Stone")
	stone := g.Permanents(0)[1]
	if err := g.ActivateAbility(0, stone, 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Mind Stone, draw) returned unexpected error: %v", err)
	}
}

// TestAmbulatoryReactorsManaPaysNoManaAbilityOfALand checks that the Reactor's {C}, though it may be spent on an artifact spell, doesn't pay Skycloud Expanse's {1}, an ability of
// no artifact source (106.6): an artifact spell is payable only with mana from elsewhere for the Expanse, and the game spends it there (601.2g, 601.2h).
func TestAmbulatoryReactorsManaPaysNoManaAbilityOfALand(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		hand   string
		beside []string
		tapped bool // whether the Reactor's mana is in the pool already
		want   bool
	}{
		{name: "the Reactor's mana alone", hand: "Lumen-Class Frigate", beside: []string{"Skycloud Expanse"}},
		{name: "the Reactor's mana in the pool alone", hand: "Lumen-Class Frigate", beside: []string{"Skycloud Expanse"}, tapped: true},
		{name: "the Reactor's mana is counted once", hand: "Mind Stone", beside: []string{"Skycloud Expanse"}},
		{name: "the Swamp's pays the Expanse or Locutus", hand: "Locutus of Borg", beside: []string{"Swamp", "Skycloud Expanse"}},
		{name: "a Plains pays the Expanse", hand: "Locutus of Borg", beside: []string{"Swamp", "Skycloud Expanse", "Plains"}, want: true},
		{name: "a Swamp's pays the Expanse beside the Reactor's in the pool", hand: "Conclave Mentor", beside: []string{"Biotransference", "Skycloud Expanse", "Forest", "Swamp"}, tapped: true, want: true},
		{name: "the Elves' {G} pays beside their {C} of the Reactor", hand: "Llanowar Elves", beside: []string{"Biotransference", "Llanowar Elves", "Skycloud Expanse"}, want: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := reactorStart(t, tc.hand, tc.beside...)
			if tc.tapped {
				if err := g.TapForMana(0, g.Permanents(0)[0], engine.ManaChoice{Ability: 1}); err != nil {
					t.Fatalf("TapForMana(0, Ambulatory Reactor) returned unexpected error: %v", err)
				}
			}
			if got := mustCastAction(t, g, g.Hand(0)[0]).Payable; got != tc.want {
				t.Errorf("Actions(0) lists casting %s with Payable %t, want %t", tc.hand, got, tc.want)
			}
			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); (err == nil) != tc.want {
				t.Errorf("CastSpell(0, %s) returned error %v, want cast %t", tc.hand, err, tc.want)
			}
		})
	}
}

// manaOffered is [engine.DefaultChooser], which keeps the permanents whose mana abilities it is first offered to pay a cost.
type manaOffered struct {
	engine.DefaultChooser

	offered *[]model.ObjectID
}

func (m manaOffered) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionActivateMana && *m.offered == nil {
		for _, option := range c.Options {
			*m.offered = append(*m.offered, option.Object)
		}
	}
	return m.DefaultChooser.Choose(v, c)
}

// TestAmbulatoryReactorsManaPaysTheOneOfAnArtifactOnly checks two Skycloud Expanses, one of them made an artifact creature by Destiny Spinner under Biotransference:
// with the Reactor's mana and {G} in the pool, the Reactor's pays the {1} of that one, an artifact's ability, and not that of the other, a land's, whose {1} the {G}
// Conclave Mentor needs would have to pay (106.6, 601.2h).
func TestAmbulatoryReactorsManaPaysTheOneOfAnArtifactOnly(t *testing.T) {
	t.Parallel()

	var offered []model.ObjectID
	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Conclave Mentor"}}, {Life: 20}},
	}
	for _, name := range []string{"Ambulatory Reactor", "Destiny Spinner", "Biotransference", "Skycloud Expanse", "Skycloud Expanse", "Forest", "Forest", "Forest", "Forest", "Forest"} {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name})
	}
	g := mustGameChoosingAt(t, manaOffered{offered: &offered}, s)
	permanents := g.Permanents(0)
	reactor, spinner, artifact, land := permanents[0], permanents[1], permanents[3], permanents[4]

	for _, forest := range permanents[5:] { // one {G} more than Destiny Spinner takes
		if err := g.TapForMana(0, forest, engine.ManaChoice{}); err != nil {
			t.Fatalf("TapForMana(0, Forest) returned unexpected error: %v", err)
		}
	}
	if err := g.ActivateAbility(0, spinner, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(artifact)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Destiny Spinner) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	if err := g.TapForMana(0, reactor, engine.ManaChoice{Ability: 1}); err != nil {
		t.Fatalf("TapForMana(0, Ambulatory Reactor) returned unexpected error: %v", err)
	}
	offered = nil
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Conclave Mentor) returned unexpected error: %v", err)
	}
	if !slices.Contains(offered, artifact) || slices.Contains(offered, land) {
		t.Errorf("Choose() was offered the mana abilities of %v, want that of %d and not that of %d", offered, artifact, land)
	}
}

// TestAmbulatoryReactorsManaPaysTheOneOfAnArtifactSource checks a Skycloud Expanse made an artifact creature by Destiny Spinner under Biotransference: the Reactor's
// mana, still to be produced, pays the {1} of its ability, and the {G} left in the pool pays Conclave Mentor beside its {W} (106.6, 601.2g-h).
func TestAmbulatoryReactorsManaPaysTheOneOfAnArtifactSource(t *testing.T) {
	t.Parallel()

	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Conclave Mentor"}}, {Life: 20}},
	}
	for _, name := range []string{"Ambulatory Reactor", "Destiny Spinner", "Biotransference", "Skycloud Expanse", "Forest", "Forest", "Forest", "Forest", "Forest"} {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name})
	}
	g := mustGameAt(t, s)
	permanents := g.Permanents(0)
	spinner, expanse := permanents[1], permanents[3]

	for _, forest := range permanents[4:] { // one {G} more than Destiny Spinner takes
		if err := g.TapForMana(0, forest, engine.ManaChoice{}); err != nil {
			t.Fatalf("TapForMana(0, Forest) returned unexpected error: %v", err)
		}
	}
	if err := g.ActivateAbility(0, spinner, 1, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(expanse)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Destiny Spinner) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if !mustCastAction(t, g, g.Hand(0)[0]).Payable {
		t.Error("Actions(0) lists casting Conclave Mentor with Payable false, want true")
	}
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Errorf("CastSpell(0, Conclave Mentor) returned unexpected error: %v", err)
	}
}

// TestAmbulatoryReactorsManaIsOfferedOnlyIfItPaysSomething checks the mana abilities offered for Conclave Mentor's {G}{W} beside Skycloud Expanse, under Biotransference: the Reactor's
// {C} pays neither it nor the Expanse's {1}, so the Reactor isn't offered, but the {C} Forsaken Monument adds to it pays that {1}, so with it the Reactor is (106.6, 601.2g).
func TestAmbulatoryReactorsManaIsOfferedOnlyIfItPaysSomething(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		beside  []string
		offered bool // whether the Reactor's mana ability is
	}{
		{name: "the Reactor's {C} alone", beside: []string{"Biotransference", "Skycloud Expanse", "Forest", "Swamp"}},
		{name: "with Forsaken Monument's", beside: []string{"Biotransference", "Skycloud Expanse", "Forest", "Forsaken Monument"}, offered: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var offered []model.ObjectID
			s := engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Conclave Mentor"}}, {Life: 20}},
				Battlefield: []engine.Permanent{{Card: "Ambulatory Reactor"}},
			}
			for _, name := range tc.beside {
				s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name})
			}
			g := mustGameChoosingAt(t, manaOffered{offered: &offered}, s)
			reactor := g.Permanents(0)[0]

			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell(0, Conclave Mentor) returned unexpected error: %v", err)
			}
			if got := slices.Contains(offered, reactor); got != tc.offered {
				t.Errorf("Choose() was offered the mana abilities of %v, the Reactor %d among them %t, want %t", offered, reactor, got, tc.offered)
			}
		})
	}
}
