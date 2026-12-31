package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestOrbOfDragonkindAddsTwoManaInAnyCombinationOfColors checks "{1}, {T}: Add two mana in any combination of colors." (105.4, 605.3b): a color for each mana, never colorless.
func TestOrbOfDragonkindAddsTwoManaInAnyCombinationOfColors(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name        string
		combination model.Mana
		want        model.Mana // the pool after, with the {R} still there if the {1} isn't paid
		err         error
	}{
		{name: "two_colors", combination: model.Mana{model.ColorBlue: 1, model.ColorRed: 1}, want: model.Mana{model.ColorBlue: 1, model.ColorRed: 1}},
		{name: "one_color_twice", combination: model.Mana{model.ColorGreen: 2}, want: model.Mana{model.ColorGreen: 2}},
		{name: "none", want: model.Mana{model.ColorRed: 1}, err: engine.ErrNoColorChosen},
		{name: "one_mana_short", combination: model.Mana{model.ColorBlue: 1}, want: model.Mana{model.ColorRed: 1}, err: engine.ErrColorCombination},
		{name: "one_mana_more", combination: model.Mana{model.ColorBlue: 3}, want: model.Mana{model.ColorRed: 1}, err: engine.ErrColorCombination},
		{name: "negative", combination: model.Mana{model.ColorBlue: 7, model.ColorRed: -5}, want: model.Mana{model.ColorRed: 1}, err: engine.ErrColorCombination},
		{name: "colorless", combination: model.Mana{model.ColorBlue: 1, model.ColorColorless: 1}, want: model.Mana{model.ColorRed: 1}, err: engine.ErrColorCantBeAdded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
				Battlefield: []engine.Permanent{{Card: "Orb of Dragonkind"}, {Card: "Mountain"}},
			})
			if err := g.TapForMana(0, g.Permanents(0)[1], engine.ManaChoice{}); err != nil {
				t.Fatalf("TapForMana(0, Mountain) returned unexpected error: %v", err)
			}

			err := g.TapForMana(0, g.Permanents(0)[0], engine.ManaChoice{Combination: tc.combination})

			if !errors.Is(err, tc.err) {
				t.Fatalf("TapForMana(0, Orb of Dragonkind, %v) = %v, want %v", tc.combination, err, tc.err)
			}
			if got := mustPlayer(t, g, 0).ManaPool; got != tc.want {
				t.Errorf("player 0's pool = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestOrbOfDragonkindsManaPaysDragonSpellsOfTheColorsTheCostAsks checks 601.2g-h: paying, the colors of the two mana are chosen as the cost asks them.
func TestOrbOfDragonkindsManaPaysDragonSpellsOfTheColorsTheCostAsks(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		spell string
		lands []string
	}{
		{spell: "Thunderbreak Regent", lands: []string{"Plains", "Plains", "Plains"}},
		{spell: "Shiko, Paragon of the Way", lands: []string{"Plains", "Plains", "Plains", "Plains"}},
	} {
		t.Run(tc.spell, func(t *testing.T) {
			t.Parallel()

			battlefield := []engine.Permanent{{Card: "Orb of Dragonkind"}}
			for _, land := range tc.lands {
				battlefield = append(battlefield, engine.Permanent{Card: land})
			}
			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{tc.spell}}, {Life: 20}},
				Battlefield: battlefield,
			})

			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell(0, %s) returned unexpected error: %v", tc.spell, err)
			}
		})
	}
}

// TestOrbOfDragonkindsManaIsSpentOnDragonsAlone checks "Spend this mana only to cast Dragon spells or activate abilities of Dragons." (106.6, 109.2).
func TestOrbOfDragonkindsManaIsSpentOnDragonsAlone(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Arcane Signet"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Orb of Dragonkind"}, {Card: "Mountain"}, {Card: "Steel Hellkite"}, {Card: "Aether Spellbomb"}},
	})
	if err := g.TapForMana(0, g.Permanents(0)[1], engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(0, Mountain) returned unexpected error: %v", err)
	}
	if err := g.TapForMana(0, g.Permanents(0)[0], engine.ManaChoice{Combination: model.Mana{model.ColorBlue: 2}}); err != nil {
		t.Fatalf("TapForMana(0, Orb of Dragonkind) returned unexpected error: %v", err)
	}

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err == nil {
		t.Errorf("CastSpell(0, Arcane Signet) = nil, want an error: its {2} isn't a Dragon spell's")
	}
	if err := g.ActivateAbility(0, g.Permanents(0)[3], 1, engine.CastChoices{}); err == nil {
		t.Errorf("ActivateAbility(0, Aether Spellbomb) = nil, want an error: it isn't a Dragon's")
	}
	if err := g.ActivateAbility(0, g.Permanents(0)[2], 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Steel Hellkite) returned unexpected error: %v", err)
	}
	if got := mustPlayer(t, g, 0).ManaPool; got != (model.Mana{}) {
		t.Errorf("player 0's pool = %v, want none: the Dragon's ability took both", got)
	}
}

// TestOrbOfDragonkindsManaPaysNoOtherOrbsAbility checks that the search for a way to pay counts no Orb's mana for the {1} of another (106.6, 601.2h):
// two Orbs and one land make two mana for Firespitter Whelp's {2}{R}, not three.
func TestOrbOfDragonkindsManaPaysNoOtherOrbsAbility(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		lands   []string
		payable bool
	}{
		{name: "one_land", lands: []string{"Mountain"}},
		{name: "a_land_for_each", lands: []string{"Mountain", "Plains"}, payable: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			battlefield := permanentsNamed("Orb of Dragonkind", "Orb of Dragonkind")
			battlefield = append(battlefield, permanentsNamed(tc.lands...)...)
			g := mustGameAt(t, engine.Start{
				Turn: 3, Step: model.StepPrecombatMain,
				Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Firespitter Whelp"}}, {Life: 20}},
				Battlefield: battlefield,
			})

			if got := mustCastAction(t, g, g.Hand(0)[0]).Payable; got != tc.payable {
				t.Errorf("casting Firespitter Whelp is payable = %t, want %t", got, tc.payable)
			}
			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); (err == nil) != tc.payable {
				t.Errorf("CastSpell(0, Firespitter Whelp) = %v, want it to succeed: %t", err, tc.payable)
			}
		})
	}
}

// TestOrbOfDragonkindAsksAColorForEachManaAsItsAbilityIsPerformed checks 605.3b: performing the ability, its controller chooses the color of each mana as it resolves.
func TestOrbOfDragonkindAsksAColorForEachManaAsItsAbilityIsPerformed(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, &colorsInTurn{colors: []model.Color{model.ColorBlack, model.ColorGreen}}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Orb of Dragonkind"}, {Card: "Mountain"}},
	})
	if err := g.TapForMana(0, g.Permanents(0)[1], engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(0, Mountain) returned unexpected error: %v", err)
	}
	orb := g.Permanents(0)[0]
	actions := g.Actions(0)
	i := slices.IndexFunc(actions, func(a engine.Action) bool { return a.Kind == engine.ActionKindMana && a.Object == orb })
	if i < 0 {
		t.Fatalf("Actions(0) = %v, want the Orb's mana ability listed", actions)
	}

	if err := g.Perform(0, actions[i]); err != nil {
		t.Fatalf("Perform(0, Orb of Dragonkind) returned unexpected error: %v", err)
	}

	if got, want := mustPlayer(t, g, 0).ManaPool, (model.Mana{model.ColorBlack: 1, model.ColorGreen: 1}); got != want {
		t.Errorf("player 0's pool = %v, want %v", got, want)
	}
}

// colorsInTurn chooses the colors in the order given, one each time a color is asked.
type colorsInTurn struct {
	engine.DefaultChooser

	colors []model.Color
}

func (p *colorsInTurn) Choose(v engine.PlayerView, c choices.Choice) (chosen []int, now bool) {
	if c.Purpose.Action == model.ActionAddMana {
		color := p.colors[0]
		p.colors = p.colors[1:]
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Color == color })}, true
	}
	return p.DefaultChooser.Choose(v, c)
}

// TestOrbOfDragonkindPutsADragonCardOfTheTopSevenIntoHand checks "{R}, {T}, Sacrifice this artifact: Look at the top seven cards of your library. You may reveal a Dragon card from
// among them and put it into your hand. Put the rest on the bottom of your library in a random order.": the eighth card is not looked at.
func TestOrbOfDragonkindPutsADragonCardOfTheTopSevenIntoHand(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		chooser engine.Chooser
		library []string // the top one last
		hand    []string
	}{
		{name: "a_dragon", chooser: engine.DefaultChooser{}, library: []string{"Island", "Thunderbreak Regent", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest"}, hand: []string{"Thunderbreak Regent"}},
		{name: "declined", chooser: decliner{declined: []model.Action{model.ActionPutIntoHand}}, library: []string{"Island", "Thunderbreak Regent", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest"}},
		{name: "the_dragon_eighth", chooser: engine.DefaultChooser{}, library: []string{"Thunderbreak Regent", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase(nil, permanentsNamed("Orb of Dragonkind", "Mountain")...)
			s.Players[0].Library = engine.NewLibrary(tc.library...)
			g := mustGameChoosingAt(t, tc.chooser, s)

			mustActivateAndResolve(t, g, "Orb of Dragonkind", 1)

			if got := names(g, g.Hand(0)); !slices.Equal(got, tc.hand) {
				t.Errorf("Hand(0) = %q, want %q", got, tc.hand)
			}
			if got := len(g.Library(0)) + len(g.Hand(0)); got != 8 {
				t.Errorf("%d cards in library and hand, want 8", got)
			}
			if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Orb of Dragonkind"}) {
				t.Errorf("Graveyard(0) = %q, want the Orb sacrificed", got)
			}
		})
	}
}

// TestOmnathLocusOfTheVoidCountsTheManaLeftAsRestrictedManaIsSpent checks 613.4c as mana is paid (601.2h): the Orb's restriction reads the Hellkite's characteristics
// between the mana taken out of the pool, and Omnath's +1/+1 counts what is left.
func TestOmnathLocusOfTheVoidCountsTheManaLeftAsRestrictedManaIsSpent(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Omnath, Locus of the Void", "Orb of Dragonkind", "Swamp", "Steel Hellkite")...))
	if err := g.TapForMana(0, g.Permanents(0)[2], engine.ManaChoice{}); err != nil {
		t.Fatalf("TapForMana(0, Swamp) returned unexpected error: %v", err)
	}
	if err := g.TapForMana(0, g.Permanents(0)[1], engine.ManaChoice{Combination: model.Mana{model.ColorRed: 1, model.ColorGreen: 1}}); err != nil {
		t.Fatalf("TapForMana(0, Orb of Dragonkind) returned unexpected error: %v", err)
	}

	if err := g.ActivateAbility(0, g.Permanents(0)[3], 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Steel Hellkite) returned unexpected error: %v", err)
	}

	if got := powerToughness(t, g, "Omnath, Locus of the Void"); got != [2]int{6, 6} {
		t.Errorf("Omnath is %v, want [6 6]", got)
	}
}
