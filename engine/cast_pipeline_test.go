package engine_test

// Each test puts the cards that permit or prohibit casting into a game, and checks what Game.Actions offers player 0 for the card it is about,
// through the stages of casting (601.2, 601.3): the permission, the timing, the prohibitions, the total cost, then the payment.

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

const W, U, B, R, G = model.ColorWhite, model.ColorBlue, model.ColorBlack, model.ColorRed, model.ColorGreen

// castOffer is an action to cast a card as a test expects [engine.Game.Actions] to list it: its proposal, with the permission by the name of its
// source ("" for the rules of the game), its total cost and whether the player can pay it.
// The cost is compared without what its caster names (SacrificeN, Discard and Choose of [model.Cost]): a filter holds a func, which [reflect.DeepEqual] can't compare.
// That a spell has someone to name for them is what Payable says.
type castOffer struct {
	Way      spellcast.Way
	Via      string
	Optional []int
	Cost     model.Cost
	Payable  bool
}

// String returns the offer as a failure message shows it.
func (o castOffer) String() string {
	return fmt.Sprintf("{%+v via %q optional %v cost %s+%dX payable %t}", o.Way, o.Via, o.Optional, formatCost(o.Cost), o.Cost.Mana.X, o.Payable)
}

// castOffers returns the actions to cast the cards of that name that Actions offers player p, in order.
func castOffers(g *engine.Game, p model.PlayerID, name string) []castOffer {
	var offers []castOffer
	for _, a := range g.Actions(p) {
		if a.Kind != engine.ActionKindCast || g.Name(a.Object) != name {
			continue
		}
		o := castOffer{Way: a.Way, Optional: a.Optional, Cost: a.Cost, Payable: a.Payable}
		o.Cost.SacrificeN, o.Cost.Discard, o.Cost.Choose = model.NamedCost{}, model.NamedCost{}, nil // see castOffer
		if a.Via.Source() != 0 {
			o.Via = g.Name(a.Via.Source())
		}
		offers = append(offers, o)
	}
	return offers
}

// wantOffers checks that Actions offers player 0 those actions to cast the cards of that name, in that order; none if it can't cast them.
func wantOffers(t *testing.T, g *engine.Game, name string, want ...castOffer) {
	t.Helper()
	wantOffersOf(t, g, 0, name, want...)
}

// wantOffersOf is [wantOffers] for player p.
func wantOffersOf(t *testing.T, g *engine.Game, p model.PlayerID, name string, want ...castOffer) {
	t.Helper()
	if got := castOffers(g, p, name); !reflect.DeepEqual(got, want) {
		t.Errorf("Actions(%d) to cast %s:\n got  %v\n want %v", p, name, got, want)
	}
}

// wantValuesOfX checks the values of X player 0 is offered as they cast the card.
func wantValuesOfX(t *testing.T, g *engine.Game, id model.ObjectID, want ...int) {
	t.Helper()
	if got := g.CastOptions(0, id, engine.CastChoices{}).X; !slices.Equal(got, want) {
		t.Errorf("CastOptions(0, %s).X = %v, want %v", g.Name(id), got, want)
	}
}

// manaCost returns the cost of that much generic mana and those mana symbols.
func manaCost(generic int, symbols ...model.Color) model.Cost {
	c := model.Cost{Mana: model.ManaCost{Generic: generic}}
	for _, s := range symbols {
		c.Mana.Symbols[s]++
	}
	return c
}

// withX returns the cost with an {X} besides.
func withX(c model.Cost) model.Cost {
	c.Mana.X = 1
	return c
}

// withLife returns the cost with n life to pay besides.
func withLife(c model.Cost, n int) model.Cost {
	c.Life = n
	return c
}

// xSorcery returns a noncreature spell with mana value 2 + X, which no card of the catalog is.
func xSorcery() *model.OracleCard { return xSorceryWith(model.CopiableValues{}) }

// xSorceryWith returns xSorcery with the rules the values have about casting it.
func xSorceryWith(v model.CopiableValues) *model.OracleCard {
	v.Name, v.ManaCost = "X Sorcery", model.ManaCost{Symbols: model.Mana{U: 2}, X: 1}
	v.Abilities = append([]model.Ability{model.SpellAbility{Effect: model.Do(func(model.Ctx) {})}}, v.Abilities...)
	return model.Sorcery(v)
}

const (
	winnower = "Your opponents can't cast spells with even mana values."
	lavinia  = "Each opponent can't cast noncreature spells with mana value greater than the number of lands that player controls."
)

func mustCastID(t *testing.T, g *engine.Game, p model.PlayerID, id model.ObjectID, choices engine.CastChoices, colors ...model.Color) {
	t.Helper()
	for _, c := range colors {
		engine.AddMana(g, p, c)
	}
	if err := g.CastSpell(p, id, choices); err != nil {
		t.Fatalf("CastSpell(%s): %v", g.Name(id), err)
	}
}

// priorityToPlayer0 has players pass until player 0, whose casting the tests check, has priority, in the same step.
func priorityToPlayer0(t *testing.T, g *engine.Game) {
	t.Helper()
	mustPassToPlayer(t, g, 0)
}

// mustPassToPlayer has players pass until player p has priority, in the same step.
func mustPassToPlayer(t *testing.T, g *engine.Game, p model.PlayerID) {
	t.Helper()
	for range g.PlayerCount() {
		if who, ok := engine.PriorityPlayer(g); ok && who == p {
			return
		}
		g.PassPriority()
	}
	t.Fatalf("player %d never got priority", p)
}

// formatCost returns the cost as a card prints it, its mana then the life it has to pay besides: {2}{B} + 2 life.
func formatCost(c model.Cost) string {
	var b strings.Builder
	if c.Mana.Generic > 0 || c.Mana.ManaValue() == 0 {
		fmt.Fprintf(&b, "{%d}", c.Mana.Generic)
	}
	for color, n := range c.Mana.Symbols {
		for range n {
			fmt.Fprintf(&b, "{%v}", model.Color(color))
		}
	}
	if life := c.LifeFor(0); life > 0 {
		fmt.Fprintf(&b, " + %d life", life)
	}
	return b.String()
}

// endStep has players pass until the step is over, so that the priority rounds of mustPassUntil begin with the active player again.
func endStep(g *engine.Game) {
	turn, step := g.Turn(), g.Step()
	for g.Turn() == turn && g.Step() == step {
		g.PassPriority()
	}
}

func lastIn(ids []model.ObjectID) model.ObjectID { return ids[len(ids)-1] }

// TestRule601_3_LurrusPermissionHasAFilterACountAndAWindow checks 601.3: Lurrus: a permission with a filter, a count and a window.
func TestRule601_3_LurrusPermissionHasAFilterACountAndAWindow(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Lurrus of the Dream-Den")
	engine.PutInGraveyard(g, 0, "Grizzly Bears")
	engine.PutInGraveyard(g, 0, "Timeline Culler")
	wantOffers(t, g, "Grizzly Bears", castOffer{Way: spellcast.Way{From: model.ZoneGraveyard}, Via: "Lurrus of the Dream-Den", Cost: manaCost(1, G)})
	// Timeline Culler has its own permission for warp, and Lurrus allows its mana cost.
	wantOffers(t, g, "Timeline Culler",
		castOffer{Way: spellcast.Way{From: model.ZoneGraveyard, AlternativeCost: model.AlternativeCostKindWarp}, Via: "Timeline Culler", Cost: withLife(manaCost(0, B), 2)},
		castOffer{Way: spellcast.Way{From: model.ZoneGraveyard}, Via: "Lurrus of the Dream-Den", Cost: manaCost(0, B, B)},
	)
	mustCastID(t, g, 0, lastIn(g.Graveyard(0)), engine.CastChoices{}, B, B) // Timeline Culler for its mana cost: through Lurrus
	mustResolveStack(t, g)
	wantOffers(t, g, "Grizzly Bears") // once each turn: used up
}

// TestRule601_3_WhichPermissionIsThePlayersChoice checks 601.3: Lurrus and Karador: which permission is the player's choice.
func TestRule601_3_WhichPermissionIsThePlayersChoice(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Lurrus of the Dream-Den")
	engine.PutOntoBattlefield(g, 0, "Karador, Ghost Chieftain")
	engine.PutInGraveyard(g, 0, "Grizzly Bears")
	engine.PutInGraveyard(g, 0, "Grizzly Bears")
	lurrus := castOffer{Way: spellcast.Way{From: model.ZoneGraveyard}, Via: "Lurrus of the Dream-Den", Cost: manaCost(1, G)}
	other := castOffer{Way: spellcast.Way{From: model.ZoneGraveyard}, Via: "Karador, Ghost Chieftain", Cost: manaCost(1, G)}
	wantOffers(t, g, "Grizzly Bears", lurrus, other, lurrus, other) // two cards, two permissions each
	for _, c := range []model.Color{model.ColorGreen, model.ColorGreen, model.ColorGreen, model.ColorGreen} {
		engine.AddMana(g, 0, c)
	}
	bears := lastIn(g.Graveyard(0))
	if err := g.CastSpell(0, bears, engine.CastChoices{}); !errors.Is(err, engine.ErrWhichPermission) {
		t.Fatalf("CastSpell(Grizzly Bears) without a permission = %v, want ErrWhichPermission", err)
	}
	var via []spellcast.Permission
	for _, a := range g.Actions(0) {
		if a.Kind == engine.ActionKindCast && a.Object == bears {
			via = append(via, a.Via)
		}
	}
	mustCastID(t, g, 0, bears, engine.CastChoices{Via: via[0]})
	mustResolveStack(t, g)
	// The other one is left, and is the only one now.
	wantOffers(t, g, "Grizzly Bears", castOffer{Way: spellcast.Way{From: model.ZoneGraveyard}, Via: "Karador, Ghost Chieftain", Cost: manaCost(1, G), Payable: true})
	mustCastID(t, g, 0, lastIn(g.Graveyard(0)), engine.CastChoices{})
}

// TestRule601_3_KessExilesInsteadThroughItsPermission checks 601.3: Kess: exile instead, a replacement that comes with the permission.
func TestRule601_3_KessExilesInsteadThroughItsPermission(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Kess, Dissident Mage")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutInGraveyard(g, 0, "Swords to Plowshares")
	wantOffers(t, g, "Swords to Plowshares", castOffer{Way: spellcast.Way{From: model.ZoneGraveyard}, Via: "Kess, Dissident Mage", Cost: manaCost(0, W)})
	mustCastID(t, g, 0, lastIn(g.Graveyard(0)), engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, W)
	mustResolveStack(t, g)
	if names := names(g, g.Exile()); !slices.Contains(names, "Swords to Plowshares") {
		t.Errorf("exile = %v, want Swords to Plowshares there", names)
	}
}

// TestRule118_9_PermissionGivesARequiredAlternativeCost checks 118.9, 601.3: Bolas's Citadel: a required alternative cost given by the permission.
func TestRule118_9_PermissionGivesARequiredAlternativeCost(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Bolas's Citadel")
	engine.PutOnTopOfLibrary(g, 0, "Lashwhip Predator")
	wantOffers(t, g, "Lashwhip Predator", castOffer{Way: spellcast.Way{From: model.ZoneLibrary, AlternativeCost: model.AlternativeCostKindFromAnotherEffect}, Via: "Bolas's Citadel", Cost: withLife(manaCost(0), 6), Payable: true})
	engine.PutOntoBattlefield(g, 1, "Trinisphere")
	wantOffers(t, g, "Lashwhip Predator", castOffer{Way: spellcast.Way{From: model.ZoneLibrary, AlternativeCost: model.AlternativeCostKindFromAnotherEffect}, Via: "Bolas's Citadel", Cost: withLife(manaCost(3), 6)})
	engine.PutOntoBattlefield(g, 1, "Drannith Magistrate")
	wantOffers(t, g, "Lashwhip Predator") // 101.2: "can't" wins
}

// TestRule601_2f_AlternativeCostAndAnAdditionalCostWithXLifeAddUp checks 601.2f, 118.9, 107.3a, 119.4: Toxic Deluge ("pay X life") cast from the top of the library
// through Bolas's Citadel, whose life replaces the mana cost: the total is 3 + X life, and a player with less life can't cast it.
func TestRule601_2f_AlternativeCostAndAnAdditionalCostWithXLifeAddUp(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		x, life  int
		wantLife int // the life paid; the cast is refused if the player has less
	}{
		{name: "X 0", x: 0, life: 40, wantLife: 3},
		{name: "X 2", x: 2, life: 40, wantLife: 5},
		{name: "exactly enough", x: 2, life: 5, wantLife: 5},
		{name: "one short", x: 2, life: 4, wantLife: 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, 0, "Bolas's Citadel")
			engine.PutOnTopOfLibrary(g, 0, "Toxic Deluge")
			library := g.Library(0)
			deluge := library[len(library)-1]
			engine.SetLife(g, 0, tc.life)
			choices := engine.CastChoices{Way: spellcast.Way{From: model.ZoneLibrary, AlternativeCost: model.AlternativeCostKindFromAnotherEffect}, X: tc.x}
			total, err := g.CastCost(0, deluge, choices)
			if err != nil {
				t.Fatalf("CastCost(Toxic Deluge, X %d) returned unexpected error: %v", tc.x, err)
			}
			if got := total.Cost.LifeFor(tc.x); got != tc.wantLife {
				t.Errorf("CastCost(Toxic Deluge, X %d) life = %d, want %d", tc.x, got, tc.wantLife)
			}
			err = g.CastSpell(0, deluge, choices)
			if tc.life < tc.wantLife {
				if !errors.Is(err, engine.ErrNotEnoughLife) {
					t.Errorf("CastSpell(Toxic Deluge, X %d) with %d life error = %v, want %v", tc.x, tc.life, err, engine.ErrNotEnoughLife)
				}
				return
			}
			if err != nil {
				t.Fatalf("CastSpell(Toxic Deluge, X %d) returned unexpected error: %v", tc.x, err)
			}
			if got := g.Life(0); got != tc.life-tc.wantLife {
				t.Errorf("life after casting Toxic Deluge with X %d = %d, want %d", tc.x, got, tc.life-tc.wantLife)
			}
		})
	}
}

// lifeForX returns an artifact of the test, as no card in print has an alternative cost of X life: "You may cast spells from the top of your library by paying X life
// rather than pay their mana costs" is what it says.
func lifeForX() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:  "Altar of X",
		Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
			From: model.ZoneLibrary, Spells: model.AnySpell,
			Instead: model.CostFromAnotherEffect(func(model.Object) model.Cost { return model.Cost{XLife: 1} }),
		}}}}}},
	})
}

// TestRule118_9_AnAlternativeCostOfXLifeIsPaid checks 118.9, 107.3a, 107.3b, 119.4: a spell cast for an alternative cost of X life has its caster pay the value of X they
// announce, whether it has no {X}, as Grizzly Bears, or has one, as Exsanguinate, whose X that value then is.
func TestRule118_9_AnAlternativeCostOfXLifeIsPaid(t *testing.T) {
	t.Parallel()

	for name, spellsX := range map[string]int{"Grizzly Bears": 0, "Exsanguinate": 2} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := newPlayerGame(t, 0, nil, lifeForX())
			engine.PutOntoBattlefield(g, 0, "Altar of X")
			engine.PutOnTopOfLibrary(g, 0, name)
			library := g.Library(0)
			spell := library[len(library)-1]
			chosen := engine.CastChoices{Way: spellcast.Way{From: model.ZoneLibrary, AlternativeCost: model.AlternativeCostKindFromAnotherEffect}, X: 2}

			total, err := g.CastCost(0, spell, chosen)
			if err != nil {
				t.Fatalf("CastCost(%s, X 2) returned unexpected error: %v", name, err)
			}
			if got := total.Cost.LifeFor(2); got != 2 {
				t.Errorf("CastCost(%s, X 2) life = %d, want 2", name, got)
			}
			if err := g.CastSpell(0, spell, chosen); err != nil {
				t.Fatalf("CastSpell(%s, X 2) returned unexpected error: %v", name, err)
			}
			if got := g.Life(0); got != 38 {
				t.Errorf("life after casting %s for X life with X 2 = %d, want 38", name, got)
			}
			passAll(g)
			if got := g.Life(1); got != 40-spellsX { // Exsanguinate has each opponent lose X life
				t.Errorf("Life(1) once %s resolves = %d, want %d", name, got, 40-spellsX)
			}
		})
	}
}

// TestRule601_2f_XLifeOfTheAlternativeAndTheAdditionalCostBothPaid checks 601.2f, 118.9d, 107.3i, 119.4: Toxic Deluge ("pay X life") cast for an alternative cost of X life
// has its caster pay X twice, and a player one life short of that can't cast it.
func TestRule601_2f_XLifeOfTheAlternativeAndTheAdditionalCostBothPaid(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		life int
		want error
	}{
		{name: "exactly enough", life: 4},
		{name: "one short", life: 3, want: engine.ErrNotEnoughLife},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := newPlayerGame(t, 0, nil, lifeForX())
			engine.PutOntoBattlefield(g, 0, "Altar of X")
			engine.PutOnTopOfLibrary(g, 0, "Toxic Deluge")
			library := g.Library(0)
			deluge := library[len(library)-1]
			engine.SetLife(g, 0, tc.life)
			chosen := engine.CastChoices{Way: spellcast.Way{From: model.ZoneLibrary, AlternativeCost: model.AlternativeCostKindFromAnotherEffect}, X: 2}

			err := g.CastSpell(0, deluge, chosen)

			if !errors.Is(err, tc.want) {
				t.Fatalf("CastSpell(Toxic Deluge, X 2) with %d life error = %v, want %v", tc.life, err, tc.want)
			}
			paid := 4
			if tc.want != nil {
				paid = 0
			}
			if got := g.Life(0); got != tc.life-paid {
				t.Errorf("Life(0) = %d, want %d", got, tc.life-paid)
			}
		})
	}
}

// TestRule118_9_OptionalAlternativeCostFromTheHandThenTheTotalCost checks 118.9, 601.2f: Omniscience: an optional alternative cost from the hand, then the cost stage.
func TestRule118_9_OptionalAlternativeCostFromTheHandThenTheTotalCost(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Omniscience")
	engine.PutInHand(g, 0, "Rout")
	wantOffers(t, g, "Rout",
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(3, W, W)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Optional: []int{0}, Cost: manaCost(5, W, W)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, AlternativeCost: model.AlternativeCostKindWithoutPayingManaCost}, Via: "Omniscience", Cost: manaCost(0), Payable: true},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, AlternativeCost: model.AlternativeCostKindWithoutPayingManaCost}, Via: "Omniscience", Optional: []int{0}, Cost: manaCost(2)},
	)
	engine.PutOntoBattlefield(g, 1, "Thalia, Guardian of Thraben")
	wantOffers(t, g, "Rout",
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(4, W, W)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Optional: []int{0}, Cost: manaCost(6, W, W)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, AlternativeCost: model.AlternativeCostKindWithoutPayingManaCost}, Via: "Omniscience", Cost: manaCost(1)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, AlternativeCost: model.AlternativeCostKindWithoutPayingManaCost}, Via: "Omniscience", Optional: []int{0}, Cost: manaCost(3)},
	)
	engine.PutOntoBattlefield(g, 2, "Trinisphere")
	wantOffers(t, g, "Rout",
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(4, W, W)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Optional: []int{0}, Cost: manaCost(6, W, W)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, AlternativeCost: model.AlternativeCostKindWithoutPayingManaCost}, Via: "Omniscience", Cost: manaCost(3)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, AlternativeCost: model.AlternativeCostKindWithoutPayingManaCost}, Via: "Omniscience", Optional: []int{0}, Cost: manaCost(3)},
	)
}

// TestRule601_3_TopOfTheLibraryForTheSpellsOwnCosts checks 601.3, 702.185a: Garruk's Horde: the top of the library, for the spell's own costs.
func TestRule601_3_TopOfTheLibraryForTheSpellsOwnCosts(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Garruk's Horde")
	engine.PutOnTopOfLibrary(g, 0, "Rout")
	wantOffers(t, g, "Rout")
	engine.PutOnTopOfLibrary(g, 0, "Nova Hellkite")
	wantOffers(t, g, "Nova Hellkite", castOffer{Way: spellcast.Way{From: model.ZoneLibrary}, Via: "Garruk's Horde", Cost: manaCost(3, R, R)}) // not warp: it is from the hand only (702.185a)
}

// TestRule611_2a_PermissionFromAResolutionUntilTheEndOfYourNextTurn checks 601.3, 611.2a: Light Up the Stage: a permission created by a resolution, for two objects, until the end of your next turn.
func TestRule611_2a_PermissionFromAResolutionUntilTheEndOfYourNextTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOnTopOfLibrary(g, 0, "Grizzly Bears", "Swords to Plowshares")
	mustCastID(t, g, 0, engine.PutInHand(g, 0, "Light Up the Stage")[0], engine.CastChoices{}, R, R, R)
	mustResolveStack(t, g)
	wantOffers(t, g, "Swords to Plowshares", castOffer{Way: spellcast.Way{From: model.ZoneExile}, Via: "Light Up the Stage", Cost: manaCost(0, W)})
	wantOffers(t, g, "Grizzly Bears", castOffer{Way: spellcast.Way{From: model.ZoneExile}, Via: "Light Up the Stage", Cost: manaCost(1, G)})
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	priorityToPlayer0(t, g)
	wantOffers(t, g, "Swords to Plowshares", castOffer{Way: spellcast.Way{From: model.ZoneExile}, Via: "Light Up the Stage", Cost: manaCost(0, W)})
	wantOffers(t, g, "Grizzly Bears") // a creature, on another player's turn
	endStep(g)
	mustPassUntil(t, g, 5, model.StepPrecombatMain)
	wantOffers(t, g, "Grizzly Bears", castOffer{Way: spellcast.Way{From: model.ZoneExile}, Via: "Light Up the Stage", Cost: manaCost(1, G)})
	mustPassUntil(t, g, 6, model.StepUpkeep)
	priorityToPlayer0(t, g)
	wantOffers(t, g, "Swords to Plowshares") // over at the end of player 0's next turn
}

// TestRule611_2a_UntilTheEndOfYourNextTurnIsTheTurnOfWhoseEffectItIs checks 611.2a, 601.3: Light Up the Stage cast by player 1 of 4: its permission is player 1's, so it still holds
// on the turns of the players after them, including player 0's, and it is over at the end of player 1's next turn, not at the end of the next turn of player 0.
func TestRule611_2a_UntilTheEndOfYourNextTurnIsTheTurnOfWhoseEffectItIs(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	engine.PutOnTopOfLibrary(g, 1, "Grizzly Bears", "Swords to Plowshares")
	mustCastID(t, g, 1, engine.PutInHand(g, 1, "Light Up the Stage")[0], engine.CastChoices{}, R, R, R)
	mustResolveStack(t, g)
	swords := castOffer{Way: spellcast.Way{From: model.ZoneExile}, Via: "Light Up the Stage", Cost: manaCost(0, W)}
	for _, turn := range []int{3, 5, 6} { // players 2 and 0, then player 1 again
		mustPassUntil(t, g, turn, model.StepPrecombatMain)
		mustPassToPlayer(t, g, 1)
		wantOffersOf(t, g, 1, "Swords to Plowshares", swords)
	}
	endStep(g)
	mustPassUntil(t, g, 7, model.StepUpkeep)
	mustPassToPlayer(t, g, 1)
	wantOffersOf(t, g, 1, "Swords to Plowshares") // over at the end of player 1's next turn
}

// TestRule611_2c_APermissionIsAboutTheObjectsItsScopeHas checks 611.2c, 601.3: Light Up the Stage: the permission is for the two cards it exiled, not for Hill Giant,
// another card in exile.
func TestRule611_2c_APermissionIsAboutTheObjectsItsScopeHas(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.ExilePermanent(g, engine.PutOntoBattlefield(g, 0, "Hill Giant"))
	engine.PutOnTopOfLibrary(g, 0, "Grizzly Bears", "Swords to Plowshares")
	mustCastID(t, g, 0, engine.PutInHand(g, 0, "Light Up the Stage")[0], engine.CastChoices{}, R, R, R)
	mustResolveStack(t, g)

	wantOffers(t, g, "Swords to Plowshares", castOffer{Way: spellcast.Way{From: model.ZoneExile}, Via: "Light Up the Stage", Cost: manaCost(0, W)})
	wantOffers(t, g, "Hill Giant")
}

// TestRule611_2_TwoEffectsOfOneSourceAreTwoPermissions checks 601.3, 611.2: two effects of one source, Hill Giant, that each let player 0 cast a spell from their graveyard once
// during the turn, are two permissions: casting a spell through one leaves the other for another spell.
func TestRule611_2_TwoEffectsOfOneSourceAreTwoPermissions(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	source := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	engine.PutInGraveyard(g, 0, "Grizzly Bears")
	engine.PutInGraveyard(g, 0, "Grizzly Bears")
	oncePerTurn := model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{From: model.ZoneGraveyard, Spells: model.AnySpell, PerTurn: 1}}}}
	engine.Create(g, source, 0, model.UntilEndOfTurn, oncePerTurn)
	engine.Create(g, source, 0, model.UntilEndOfTurn, oncePerTurn)
	for range 4 {
		engine.AddMana(g, 0, G)
	}
	bears := lastIn(g.Graveyard(0))
	var via []spellcast.Permission
	for _, a := range g.Actions(0) {
		if a.Kind == engine.ActionKindCast && a.Object == bears && a.Via.Source() == source {
			via = append(via, a.Via)
		}
	}
	if len(via) != 2 {
		t.Fatalf("permissions to cast Grizzly Bears from the graveyard that the effects give = %d, want 2", len(via))
	}

	mustCastID(t, g, 0, bears, engine.CastChoices{Via: via[0]})
	mustResolveStack(t, g)

	wantOffers(t, g, "Grizzly Bears", castOffer{Way: spellcast.Way{From: model.ZoneGraveyard}, Via: "Hill Giant", Cost: manaCost(1, G), Payable: true}) // the effect that wasn't used
}

// TestRule113_2c_TwoStaticAbilitiesOfAPermanentAreTwoPermissions checks 113.2c, 601.3: each of two static abilities of a permanent that let its controller cast a spell from their graveyard
// once each turn is a permission of its own, so player 0 casts two. No card of the catalog has two such abilities, so the enchantment is of the test's own.
func TestRule113_2c_TwoStaticAbilitiesOfAPermanentAreTwoPermissions(t *testing.T) {
	t.Parallel()

	once := model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{From: model.ZoneGraveyard, Spells: model.AnySpell, PerTurn: 1}}}}}
	g := mustNewGameInMainPhase(t)
	engine.PutCardOntoBattlefield(g, 0, model.Permanent(model.CopiableValues{
		Name: "Test Crypt", Types: model.NewTypeSet(model.CardTypeEnchantment), Abilities: []model.Ability{once, once},
	}))
	for range 3 {
		engine.PutInGraveyard(g, 0, "Grizzly Bears")
	}
	for left := 2; left > 0; left-- {
		engine.AddMana(g, 0, G)
		engine.AddMana(g, 0, G)
		bears := lastIn(g.Graveyard(0))
		var via []spellcast.Permission
		for _, a := range g.Actions(0) {
			if a.Kind == engine.ActionKindCast && a.Object == bears {
				via = append(via, a.Via)
			}
		}
		if len(via) != left {
			t.Fatalf("permissions to cast Grizzly Bears from the graveyard = %d, want %d", len(via), left)
		}
		mustCastID(t, g, 0, bears, engine.CastChoices{Via: via[0]})
		mustResolveStack(t, g)
	}
	wantOffers(t, g, "Grizzly Bears") // each was used once
}

// TestRule609_4b_AnotherPlayersCardWithManaOfAnyType checks 601.3, 609.4b: Hostage Taker: another player's card, and mana of any type.
func TestRule609_4b_AnotherPlayersCardWithManaOfAnyType(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustCastID(t, g, 0, engine.PutInHand(g, 0, "Hostage Taker")[0], engine.CastChoices{}, U, B, B, B)
	mustResolveStack(t, g) // the creature, then its trigger: Grizzly Bears is the only legal target
	wantOffers(t, g, "Grizzly Bears", castOffer{Way: spellcast.Way{From: model.ZoneExile}, Via: "Hostage Taker", Cost: manaCost(1, G)})
	engine.AddMana(g, 0, B)
	engine.AddMana(g, 0, B)
	wantOffers(t, g, "Grizzly Bears", castOffer{Way: spellcast.Way{From: model.ZoneExile}, Via: "Hostage Taker", Cost: manaCost(1, G), Payable: true}) // {B}{B} pays {1}{G} (609.4b)
}

// TestRule601_3c_FlashForMoreFlashForFreeAndAProhibitionOverBoth checks 601.3, 601.3b-c: Rout and Vedalken Orrery: flash for more, flash for free, and a prohibition over both.
func TestRule601_3c_FlashForMoreFlashForFreeAndAProhibitionOverBoth(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 0, "Rout", "Grizzly Bears")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	priorityToPlayer0(t, g)
	wantOffers(t, g, "Rout", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Optional: []int{0}, Cost: manaCost(5, W, W)}) // 601.3c: paying {2} is the player's choice
	wantOffers(t, g, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Vedalken Orrery")
	wantOffers(t, g, "Rout",
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(3, W, W)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Optional: []int{0}, Cost: manaCost(5, W, W)},
	)
	wantOffers(t, g, "Grizzly Bears", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(1, G)})
	engine.PutCounters(g, engine.PutOntoBattlefield(g, 1, "Teferi, Time Raveler"), model.CounterKindLoyalty, 4) // with no loyalty it would be put into the graveyard (704.5i)
	wantOffers(t, g, "Rout")
	wantOffers(t, g, "Grizzly Bears")
}

// TestRule601_3b_AsThoughFlashDoesntGiveFlash checks 601.3b: Vedalken Orrery: the spell is cast as though it had flash, and doesn't have it.
func TestRule601_3b_AsThoughFlashDoesntGiveFlash(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Vedalken Orrery")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	priorityToPlayer0(t, g)
	mustCastID(t, g, 0, engine.PutInHand(g, 0, "Grizzly Bears")[0], engine.CastChoices{}, model.ColorGreen, model.ColorGreen)
	if bears := lastIn(g.Stack()); engine.HasKeyword(g, bears, model.KeywordFlash) {
		t.Errorf("Grizzly Bears cast through Vedalken Orrery has flash on the stack")
	}
}

// TestRule601_3b_PermissionFromOneTimingFromTheOther checks 601.3, 601.3b: Lurrus and Vedalken Orrery: a permission from one, the timing from the other.
func TestRule601_3b_PermissionFromOneTimingFromTheOther(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Lurrus of the Dream-Den")
	engine.PutInGraveyard(g, 0, "Grizzly Bears")
	mustPassUntil(t, g, 1, model.StepBeginningOfCombat)
	priorityToPlayer0(t, g)
	wantOffers(t, g, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Vedalken Orrery")
	wantOffers(t, g, "Grizzly Bears", castOffer{Way: spellcast.Way{From: model.ZoneGraveyard}, Via: "Lurrus of the Dream-Den", Cost: manaCost(1, G)})
}

// TestRule611_2c_AsThoughFlashForTheTurn checks 601.3b, 611.2c: Borne Upon a Wind: as though they had flash, a rule a resolution creates for the turn.
func TestRule611_2c_AsThoughFlashForTheTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 0, "Grizzly Bears")
	mustCastID(t, g, 0, engine.PutInHand(g, 0, "Borne Upon a Wind")[0], engine.CastChoices{}, U, U)
	mustResolveStack(t, g)
	mustPassUntil(t, g, 1, model.StepBeginningOfCombat)
	priorityToPlayer0(t, g)
	wantOffers(t, g, "Grizzly Bears", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(1, G)}) // a card it didn't affect as it began
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	priorityToPlayer0(t, g)
	wantOffers(t, g, "Grizzly Bears") // this turn only
}

// TestRule702_8a_TeferiGivesFlashOutsideTheBattlefield checks 613.1f, 702.8a: Teferi, Mage of Zhalfir: flash given to cards in every zone but the battlefield.
func TestRule702_8a_TeferiGivesFlashOutsideTheBattlefield(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Teferi, Mage of Zhalfir")
	mine := engine.PutInHand(g, 0, "Grizzly Bears")[0]
	theirs := engine.PutInHand(g, 1, "Grizzly Bears")[0]
	onBattlefield := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	for _, c := range []struct {
		name string
		id   model.ObjectID
		want bool
	}{{"your card in hand", mine, true}, {"an opponent's card", theirs, false}, {"your permanent", onBattlefield, false}} {
		if got := engine.HasKeyword(g, c.id, model.KeywordFlash); got != c.want {
			t.Errorf("%s: has flash = %v, want %v", c.name, got, c.want)
		}
	}
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	priorityToPlayer0(t, g)
	wantOffers(t, g, "Grizzly Bears", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(1, G)})
}

// TestRule601_3_CardsOwnProhibitionOnTiming checks 601.3: Berserk: the card's own prohibition on timing.
func TestRule601_3_CardsOwnProhibitionOnTiming(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutInHand(g, 0, "Berserk")
	wantOffers(t, g, "Berserk", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(0, G)})
	mustPassUntil(t, g, 1, model.StepPostcombatMain)
	wantOffers(t, g, "Berserk")
}

// TestRule601_3a_ValueOfXGetsAroundAProhibition checks 601.3a: Void Winnower: a prohibition the value of X can get around.
func TestRule601_3a_ValueOfXGetsAroundAProhibition(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Void Winnower")
	engine.PutInHand(g, 0, "Grizzly Bears", "Swords to Plowshares", "Stroke of Genius")
	wantOffers(t, g, "Grizzly Bears")
	wantOffers(t, g, "Swords to Plowshares", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(0, W)})
	wantOffers(t, g, "Stroke of Genius", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: withX(manaCost(2, U))}) // its mana value is 3 + X
	for range 7 {
		engine.AddMana(g, 0, U)
	}
	id := inHand(t, g, 0, "Stroke of Genius")
	wantValuesOfX(t, g, id, 0, 2, 4)
	err := g.CastSpell(0, id, engine.CastChoices{Targets: oneEach(model.TargetPlayer(0)), X: 1})
	wantProhibitedBy(t, g, err, "Void Winnower", "Your opponents can't cast spells with even mana values.")
	mustCastID(t, g, 0, id, engine.CastChoices{Targets: oneEach(model.TargetPlayer(0)), X: 0})
}

// TestRule601_3_ProhibitionOnAnyPlayerOnWhatTheSpellIs checks 601.3, 601.3a: Gaddock Teeg: a prohibition on any player, on what the spell is.
func TestRule601_3_ProhibitionOnAnyPlayerOnWhatTheSpellIs(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Gaddock Teeg")
	engine.PutInHand(g, 0, "Stroke of Genius", "Rout", "Lashwhip Predator", "Swords to Plowshares")
	// No value of X gets around "{X} in their mana costs" (601.3a).
	wantOffers(t, g, "Stroke of Genius")
	for _, c := range []model.Color{U, U, U, U} {
		engine.AddMana(g, 0, c)
	}
	stroke := inHand(t, g, 0, "Stroke of Genius")
	err := g.CastSpell(0, stroke, engine.CastChoices{Targets: oneEach(model.TargetPlayer(0)), X: 0})
	wantProhibitedBy(t, g, err, "Gaddock Teeg", "Noncreature spells with {X} in their mana costs can't be cast.")
	wantOffers(t, g, "Rout")
	wantOffers(t, g, "Lashwhip Predator", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(4, G, G)})
	wantOffers(t, g, "Swords to Plowshares", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(0, W)})
}

// TestRule601_3a_ValuesOfXThatGetAroundTwoProhibitions checks 601.3a: Lavinia and Void Winnower: the values of X that get around both.
func TestRule601_3a_ValuesOfXThatGetAroundTwoProhibitions(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Lavinia, Azorius Renegade")
	for range 3 {
		engine.PutOntoBattlefield(g, 0, "Island")
	}
	stroke := engine.PutInHand(g, 0, "Stroke of Genius")[0]
	for range 10 {
		engine.AddMana(g, 0, U) // more than any value of X allowed takes
	}
	wantOffers(t, g, "Stroke of Genius", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: withX(manaCost(2, U)), Payable: true})
	wantValuesOfX(t, g, stroke, 0) // 3 + X no more than 3 lands
	for range 3 {
		engine.PutOntoBattlefield(g, 0, "Island")
	}
	wantValuesOfX(t, g, stroke, 0, 1, 2, 3)
	engine.PutOntoBattlefield(g, 1, "Void Winnower")
	wantValuesOfX(t, g, stroke, 0, 2) // and odd
	err := g.CastSpell(0, stroke, engine.CastChoices{Targets: oneEach(model.TargetPlayer(0)), X: 4})
	wantProhibitedBy(t, g, err, "Lavinia, Azorius Renegade", "Each opponent can't cast noncreature spells with mana value greater than the number of lands that player controls.")
}

// TestRule601_3a_PayableWithTheLeastX checks 601.3a: Void Winnower: whether the spell can be paid for is with the least X it may be cast with.
func TestRule601_3a_PayableWithTheLeastX(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Void Winnower")
	sorcery := engine.PutCardInHand(g, 0, xSorcery())
	engine.AddMana(g, 0, U)
	engine.AddMana(g, 0, U)
	wantOffers(t, g, "X Sorcery", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: withX(manaCost(0, U, U))}) // X = 0 gives mana value 2, which is even
	engine.AddMana(g, 0, U)
	wantOffers(t, g, "X Sorcery", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: withX(manaCost(0, U, U)), Payable: true})
	for range 3 {
		engine.AddMana(g, 0, U)
	}
	wantValuesOfX(t, g, sorcery, 1, 3)
}

// TestRule601_3_PermissionOfGreaterManaValuesTakesAnXThatReachesThem checks 601.3, 601.2e, 202.3e: a permission of mana value 4 or greater, as Glarb,
// Calamity's Augur's, which the catalog doesn't hold, lets the player begin to cast X Sorcery, whose mana value is 2 + X, with X 2 or more.
func TestRule601_3_PermissionOfGreaterManaValuesTakesAnXThatReachesThem(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutCardOntoBattlefield(g, 0, model.Permanent(model.CopiableValues{
		Name: "Test Augur", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
				From: model.ZoneGraveyard, Spells: model.AnySpell, ManaValue: model.Always(model.AtLeast(4)),
			}}}}},
		},
	}))
	engine.PutIntoGraveyard(g, engine.PutCardInHand(g, 0, xSorcery()))
	sorcery := g.Graveyard(0)[0]
	for range 6 {
		engine.AddMana(g, 0, U)
	}
	way := spellcast.Way{From: model.ZoneGraveyard}
	wantOffers(t, g, "X Sorcery", castOffer{Way: way, Via: "Test Augur", Cost: withX(manaCost(0, U, U)), Payable: true})
	wantValuesOfX(t, g, sorcery, 2, 3, 4)
	err := g.CastSpell(0, sorcery, engine.CastChoices{Way: way, X: 1}) // mana value 3
	if !errors.Is(err, engine.ErrNoPermission) {
		t.Errorf("CastSpell(X Sorcery, X 1) error = %v, want %v", err, engine.ErrNoPermission)
	}
	mustCastID(t, g, 0, sorcery, engine.CastChoices{Way: way, X: 2})
}

// TestRule601_2e_RefusalNamesEveryProhibition checks 601.2e, 601.3: Lavinia and Void Winnower: a refusal says every rule that prohibits the spell.
func TestRule601_2e_RefusalNamesEveryProhibition(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Lavinia, Azorius Renegade")
	engine.PutOntoBattlefield(g, 1, "Void Winnower")
	engine.PutOntoBattlefield(g, 0, "Island")
	id := engine.PutCardInHand(g, 0, xSorcery())
	wantOffers(t, g, "X Sorcery")                       // 2 + X is always more than 1 land
	err := g.CastSpell(0, id, engine.CastChoices{X: 0}) // mana value 2: more than 1 land, and even
	wantProhibitedBy(t, g, err, "Lavinia, Azorius Renegade", lavinia, "Void Winnower", winnower)
	for range 3 {
		engine.PutOntoBattlefield(g, 0, "Island")
	}
	for range 8 {
		engine.AddMana(g, 0, U)
	}
	wantOffers(t, g, "X Sorcery", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: withX(manaCost(0, U, U)), Payable: true})
	wantValuesOfX(t, g, id, 1)                         // 2 + X no more than 4 lands, and odd
	err = g.CastSpell(0, id, engine.CastChoices{X: 2}) // mana value 4: Lavinia allows it
	wantProhibitedBy(t, g, err, "Void Winnower", winnower)
	err = g.CastSpell(0, id, engine.CastChoices{X: 3}) // mana value 5: odd
	wantProhibitedBy(t, g, err, "Lavinia, Azorius Renegade", lavinia)
}

// TestRule601_3a_FilterThatReadsXIsACardWrittenWrong checks 601.3a: a card whose rule reads X in its filter, rather than saying the mana values
// it covers, is malformed, however high the threshold.
func TestRule601_3a_FilterThatReadsXIsACardWrittenWrong(t *testing.T) {
	t.Parallel()

	def := xSorceryWith(model.CopiableValues{Own: model.CastRules{Prohibitions: []model.CastProhibition{
		{Spells: func(_ model.View, c model.Casting) bool { return c.Spell.ManaValue() >= 500 }, Text: "Test: mana value 500 or greater."},
	}}})
	if err := def.Check(); err == nil {
		t.Error("Check() of a card whose prohibition reads X = nil, want an error")
	}
}

// TestRule601_3a_FilterThatReadsXForItsOwnAlternativeCostIsACardWrittenWrong checks 601.3a: a card whose rule reads X only as it is cast
// for one of its own alternative costs is malformed too (118.9).
func TestRule601_3a_FilterThatReadsXForItsOwnAlternativeCostIsACardWrittenWrong(t *testing.T) {
	t.Parallel()

	def := xSorceryWith(model.CopiableValues{
		AlternativeCosts: []model.AlternativeCost{model.Bestow(model.Cost{})},
		Own: model.CastRules{AsThoughFlash: []model.AsThoughFlash{{Spells: func(_ model.View, c model.Casting) bool {
			return c.AlternativeCost == model.AlternativeCostKindBestow && c.Spell.ManaValue() >= 500
		}}}},
	})
	if err := def.Check(); err == nil {
		t.Error("Check() of a card whose filter reads X for its own alternative cost = nil, want an error")
	}
}

// TestRule601_3_ProhibitionThatCounts checks 601.3: Rule of Law: a prohibition that counts.
func TestRule601_3_ProhibitionThatCounts(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Rule of Law")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutInHand(g, 0, "Swords to Plowshares")
	mustCastID(t, g, 0, engine.PutInHand(g, 0, "Swords to Plowshares")[0], engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, W)
	wantOffers(t, g, "Swords to Plowshares")
}

// TestRule601_3_ProhibitionsForAWhile checks 601.3, 611.2: Silence and Grand Abolisher: prohibitions for a while.
func TestRule601_3_ProhibitionsForAWhile(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Grand Abolisher")
	engine.PutInHand(g, 0, "Swords to Plowshares")
	wantOffers(t, g, "Swords to Plowshares", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(0, W)})
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	priorityToPlayer0(t, g)
	wantOffers(t, g, "Swords to Plowshares") // during player 1's turn
	endStep(g)
	mustPassUntil(t, g, 3, model.StepPrecombatMain)
	mustCastID(t, g, 2, engine.PutInHand(g, 2, "Silence")[0], engine.CastChoices{}, W)
	mustResolveStack(t, g)
	priorityToPlayer0(t, g)
	wantOffers(t, g, "Swords to Plowshares") // player 2 cast Silence
	endStep(g)
	mustPassUntil(t, g, 4, model.StepUpkeep)
	priorityToPlayer0(t, g)
	wantOffers(t, g, "Swords to Plowshares", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(0, W)})
}

// TestRule716_3a_CardOrItsAdventure checks 716.3a: Bonecrusher Giant: the card or its Adventure, each with its own characteristics.
func TestRule716_3a_CardOrItsAdventure(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 0, "Bonecrusher Giant")
	wantOffers(t, g, "Bonecrusher Giant",
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(2, R)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, Form: model.FormAdventure}, Cost: manaCost(1, R)},
	)
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	priorityToPlayer0(t, g)
	wantOffers(t, g, "Bonecrusher Giant", castOffer{Way: spellcast.Way{From: model.ZoneHand, Form: model.FormAdventure}, Cost: manaCost(1, R)}) // Stomp is an instant
}

// TestRule716_3a_PermissionForCreaturesAllowsTheCardNotTheAdventure checks 601.3, 716.3a: Bonecrusher Giant from a graveyard: a permission for creature spells allows the card, not Stomp.
func TestRule716_3a_PermissionForCreaturesAllowsTheCardNotTheAdventure(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInGraveyard(g, 0, "Bonecrusher Giant")
	engine.AllowFromGraveyard(g, 0, func(_ model.View, c model.Casting) bool { return c.Spell.Types.Has(model.CardTypeCreature) })
	wantOffers(t, g, "Bonecrusher Giant", castOffer{Way: spellcast.Way{From: model.ZoneGraveyard}, Cost: manaCost(2, R)})
}

// TestRule716_3d_AdventureExiledAndItsCardCastFromThere checks 716.3b, 716.3d: Stomp: an Adventure is exiled as it resolves, and its card may be cast from there, not as an Adventure.
func TestRule716_3d_AdventureExiledAndItsCardCastFromThere(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutInHand(g, 0, "Bonecrusher Giant")[0]
	life := g.Life(1)
	mustCastID(t, g, 0, giant, engine.CastChoices{Way: spellcast.Way{Form: model.FormAdventure}, Targets: oneEach(model.TargetPlayer(1))}, R, R)
	if stomp := lastIn(g.Stack()); g.Name(stomp) != "Stomp" || engine.ManaValue(g, stomp) != 2 {
		t.Errorf("on the stack: %s with mana value %d, want Stomp with 2 (716.3b)", g.Name(stomp), engine.ManaValue(g, stomp))
	}
	mustResolveStack(t, g)
	if got := g.Life(1); got != life-2 {
		t.Errorf("Life(1) = %d, want %d", got, life-2)
	}
	if len(g.Exile()) != 1 || g.Name(g.Exile()[0]) != "Bonecrusher Giant" {
		t.Fatalf("Exile() = %q, want the Bonecrusher Giant", names(g, g.Exile()))
	}
	wantOffers(t, g, "Bonecrusher Giant", castOffer{Way: spellcast.Way{From: model.ZoneExile}, Via: "Stomp", Cost: manaCost(2, R)}) // the permission its resolution created
}

// TestRule608_2b_AnAdventureWithItsTargetIllegalGoesToItsOwnersGraveyard checks 608.2b, 716.3d: Path to Exile exiles the Grizzly Bears that Stomp targets, so Stomp doesn't resolve
// and is put into its owner's graveyard: it isn't exiled, which happens only as it resolves, and nothing allows its card to be cast.
func TestRule608_2b_AnAdventureWithItsTargetIllegalGoesToItsOwnersGraveyard(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	target := model.TargetObject(engine.PutOntoBattlefield(g, 1, "Grizzly Bears"))
	mustCastWith(t, g, 0, "Bonecrusher Giant", engine.CastChoices{Way: spellcast.Way{Form: model.FormAdventure}, Targets: oneEach(target)}, R, R)
	mustCastWith(t, g, 0, "Path to Exile", engine.CastChoices{Targets: oneEach(target)}, W)
	mustResolveStack(t, g)

	if got, want := names(g, g.Graveyard(0)), []string{"Path to Exile", "Bonecrusher Giant"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
	if got, want := names(g, g.Exile()), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
	wantOffers(t, g, "Bonecrusher Giant")
}

// TestRule716_3d_AnAdventureThatResolvesWithoutAllItsTargetsIsExiled checks 608.2b, 716.3d on Dizzying Swoop, "Tap up to two target creatures": with one of its two targets illegal,
// or with no target chosen, it resolves, so it is exiled and its card may be cast from there.
func TestRule716_3d_AnAdventureThatResolvesWithoutAllItsTargetsIsExiled(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		targeted bool // at the Hill Giant and at the Grizzly Bears, which leave; at nothing otherwise
	}{
		{name: "one_of_two_targets_illegal", targeted: true},
		{name: "no_target"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
			bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			targets := [][]model.Target{nil}
			if tc.targeted {
				targets[0] = []model.Target{model.TargetObject(giant), model.TargetObject(bears)}
			}
			mustCastWith(t, g, 0, "Ardenvale Tactician", engine.CastChoices{Way: spellcast.Way{Form: model.FormAdventure}, Targets: targets}, W, W)
			mustCastWith(t, g, 0, "Path to Exile", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, W)
			mustResolveStack(t, g)

			wantTapped(t, g, giant, tc.targeted, "after Dizzying Swoop resolved")
			if got, want := names(g, g.Exile()), []string{"Grizzly Bears", "Ardenvale Tactician"}; !slices.Equal(got, want) {
				t.Errorf("Exile() = %q, want %q", got, want)
			}
			wantOffers(t, g, "Ardenvale Tactician", castOffer{Way: spellcast.Way{From: model.ZoneExile}, Via: "Dizzying Swoop", Cost: manaCost(1, W, W)})
			wantOffers(t, g, "Grizzly Bears") // the Adventure lets its own card be played, not the others in exile
		})
	}
}

// TestRule709_3a_HalfOrBothFusedEachWithItsManaValue checks 601.3, 702.102, 709.3a, 709.4b: Far // Away: a half, or both fused from the hand, each with its own mana value.
func TestRule709_3a_HalfOrBothFusedEachWithItsManaValue(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	card := engine.PutInHand(g, 0, "Far // Away")[0]
	if got := engine.ManaValue(g, card); got != 5 {
		t.Errorf("ManaValue(Far // Away in hand) = %d, want 5, its halves' combined (709.4b)", got)
	}
	wantOffers(t, g, "Far // Away",
		castOffer{Way: spellcast.Way{From: model.ZoneHand, Form: model.FormLeftHalf}, Cost: manaCost(1, U)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, Form: model.FormRightHalf}, Cost: manaCost(2, B)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, Form: model.FormFused}, Cost: manaCost(3, U, B)},
	)
	teeg := engine.PutOntoBattlefield(g, 1, "Gaddock Teeg") // noncreature, mana value 4 or greater: 2 and 3 get by, 5 doesn't
	wantOffers(t, g, "Far // Away",
		castOffer{Way: spellcast.Way{From: model.ZoneHand, Form: model.FormLeftHalf}, Cost: manaCost(1, U)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, Form: model.FormRightHalf}, Cost: manaCost(2, B)},
	)
	for _, c := range []model.Color{U, U, B, B, B} {
		engine.AddMana(g, 0, c)
	}
	err := g.CastSpell(0, card, engine.CastChoices{Way: spellcast.Way{Form: model.FormFused}})
	wantProhibitedBy(t, g, err, "Gaddock Teeg", "Noncreature spells with mana value 4 or greater can't be cast.")
	engine.ExilePermanent(g, teeg)
	engine.PutOntoBattlefield(g, 1, "Void Winnower") // even mana values: 2 doesn't get by, 3 and 5 do
	wantOffers(t, g, "Far // Away",
		castOffer{Way: spellcast.Way{From: model.ZoneHand, Form: model.FormRightHalf}, Cost: manaCost(2, B), Payable: true},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, Form: model.FormFused}, Cost: manaCost(3, U, B), Payable: true},
	)
}

// TestRule702_102a_FuseOnlyFromTheHand checks 702.102a: Far // Away from a graveyard: either half, but fuse only from the hand.
func TestRule702_102a_FuseOnlyFromTheHand(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInGraveyard(g, 0, "Far // Away")
	engine.AllowFromGraveyard(g, 0, model.AnySpell)
	wantOffers(t, g, "Far // Away",
		castOffer{Way: spellcast.Way{From: model.ZoneGraveyard, Form: model.FormLeftHalf}, Cost: manaCost(1, U)},
		castOffer{Way: spellcast.Way{From: model.ZoneGraveyard, Form: model.FormRightHalf}, Cost: manaCost(2, B)},
	)
}

// TestRule702_102d_LeftHalfThenRightHalf checks 702.102d: Far // Away fused: the left half, then the right half.
func TestRule702_102d_LeftHalfThenRightHalf(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	card := engine.PutInHand(g, 0, "Far // Away")[0]
	mustCastID(t, g, 0, card, engine.CastChoices{Way: spellcast.Way{Form: model.FormFused}, Targets: oneEach(model.TargetObject(bears), model.TargetPlayer(1))}, U, B, B, B, B)
	mustResolveStack(t, g)
	if got := names(g, g.Hand(1)); !slices.Contains(got, "Grizzly Bears") {
		t.Errorf("Hand(1) = %q, want the Grizzly Bears Far returned", got)
	}
	if got := len(g.Permanents(1)); got != 0 {
		t.Errorf("player 1 has %d permanents, want 0: the other bears sacrificed to Away", got)
	}
	if got := names(g, g.Graveyard(0)); !slices.Equal(got, []string{"Far // Away"}) {
		t.Errorf("Graveyard(0) = %q, want Far // Away", got)
	}
}

// TestRule719_3_PrototypedSpellAndPermanent checks 118.9a, 719.3a-b: Phyrexian Fleshgorger: prototyped, another mana cost, color and size for the spell and the permanent.
func TestRule719_3_PrototypedSpellAndPermanent(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	card := engine.PutInHand(g, 0, "Phyrexian Fleshgorger")[0]
	wantOffers(t, g, "Phyrexian Fleshgorger",
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(7)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, Form: model.FormPrototyped}, Cost: manaCost(1, B, B)},
	)
	mustCastID(t, g, 0, card, engine.CastChoices{Way: spellcast.Way{Form: model.FormPrototyped}}, B, B, B)
	mustResolveStack(t, g)
	permanent := lastIn(g.Permanents(0))
	if g.Name(permanent) != "Phyrexian Fleshgorger" || g.Power(permanent) != 3 || g.Toughness(permanent) != 3 || engine.ManaValue(g, permanent) != 3 {
		t.Errorf("%s: %d/%d, mana value %d, want Phyrexian Fleshgorger 3/3, mana value 3 (719.3b)",
			g.Name(permanent), g.Power(permanent), g.Toughness(permanent), engine.ManaValue(g, permanent))
	}
	engine.PutOntoBattlefield(g, 0, "Omniscience") // not an alternative cost: prototyped, it may be cast for free (118.9a)
	engine.PutInHand(g, 0, "Phyrexian Fleshgorger")
	wantOffers(t, g, "Phyrexian Fleshgorger",
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(7)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, Form: model.FormPrototyped}, Cost: manaCost(1, B, B)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, AlternativeCost: model.AlternativeCostKindWithoutPayingManaCost}, Via: "Omniscience", Cost: manaCost(0), Payable: true},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, AlternativeCost: model.AlternativeCostKindWithoutPayingManaCost, Form: model.FormPrototyped}, Via: "Omniscience", Cost: manaCost(0), Payable: true},
	)
}

// TestRule601_2f_TotalCostOnlyWhileUntapped checks 601.2f: Trinisphere: it applies to the total cost, so only while it is untapped.
func TestRule601_2f_TotalCostOnlyWhileUntapped(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	sphere := engine.PutOntoBattlefield(g, 1, "Trinisphere")
	engine.PutInHand(g, 0, "Swords to Plowshares", "Timeline Culler")
	wantOffers(t, g, "Swords to Plowshares", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(2, W)})
	wantOffers(t, g, "Timeline Culler",
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(1, B, B)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, AlternativeCost: model.AlternativeCostKindWarp}, Via: "Timeline Culler", Cost: withLife(manaCost(2, B), 2)},
	)
	engine.Tap(g, sphere)
	wantOffers(t, g, "Swords to Plowshares", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(0, W)})
}

// wantProhibitedBy checks that err says the rules of those cards, with those texts, prohibit casting the spell: by is source, text, source, text...
func wantProhibitedBy(t *testing.T, g *engine.Game, err error, by ...string) {
	t.Helper()
	pe, ok := errors.AsType[*spellcast.ProhibitedError](err)
	var got []string
	if ok {
		for _, r := range pe.By {
			got = append(got, g.Name(r.Source), r.Text)
		}
	}
	if !slices.Equal(got, by) {
		t.Errorf("CastSpell() = %v, want prohibited by %q", err, by)
		return
	}
	t.Logf("refused: %q", got)
}

// TestRule614_1a_ASpellCastThroughKessIsExiledHoweverItLeavesTheStack checks 614.1a, 601.3, 608.2b, 701.6a: Kess's "If a spell cast this way would be put into
// your graveyard, exile it instead" applies however the spell leaves the stack: countered, or not resolving because its target became illegal.
func TestRule614_1a_ASpellCastThroughKessIsExiledHoweverItLeavesTheStack(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		leave func(g *engine.Game, spell, target model.ObjectID)
	}{
		{"countered", func(g *engine.Game, spell, _ model.ObjectID) {
			mustCastWith(t, g, 0, "Reject Imperfection", engine.CastChoices{Targets: oneEach(model.TargetObject(spell))}, U, U, U)
		}},
		{"its target illegal", func(g *engine.Game, _, target model.ObjectID) { engine.PutIntoGraveyard(g, target) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, 0, "Kess, Dissident Mage")
			bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			engine.PutInGraveyard(g, 0, "Swords to Plowshares")
			mustCastID(t, g, 0, lastIn(g.Graveyard(0)), engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, W)
			tc.leave(g, lastIn(g.Stack()), bears)
			mustResolveStack(t, g)

			if names := names(g, g.Exile()); !slices.Contains(names, "Swords to Plowshares") {
				t.Errorf("exile = %v, want Swords to Plowshares there", names)
			}
			if names := names(g, g.Graveyard(0)); slices.Contains(names, "Swords to Plowshares") {
				t.Errorf("Graveyard(0) = %v, want no Swords to Plowshares", names)
			}
		})
	}
}

// TestRule616_1_TheReplacementThatComesWithKessIsOfferedAsKess checks 616.1, 614.1a: Swords to Plowshares, cast through Kess, would be put into a graveyard with
// an opponent's Leyline of the Void on the battlefield. Its controller chooses which applies, between the one that came with the spell, offered first as Kess's, and the Leyline's.
func TestRule616_1_TheReplacementThatComesWithKessIsOfferedAsKess(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	g := mustNewReplacementGame(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionApplyReplacement {
			asked = append(asked, c)
		}
		return nil
	}})
	kess := engine.PutOntoBattlefield(g, 0, "Kess, Dissident Mage")
	leyline := engine.PutOntoBattlefield(g, 1, leylineOfTheVoidName)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutInGraveyard(g, 0, "Swords to Plowshares")
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	mustCastID(t, g, 0, lastIn(g.Graveyard(0)), engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, W)

	mustResolveStack(t, g)

	if len(asked) != 1 {
		t.Fatalf("replacement choices = %+v, want one", asked)
	}
	if got, want := indexes(asked[0], kess, leyline), []int{0, 1}; !slices.Equal(got, want) {
		t.Errorf("indexes of Kess's and Leyline of the Void's options = %v, want %v", got, want)
	}
}

// TestRule118_3_ActionsCountsAllTheManaOfASource checks 118.3, 605.3b: Sol Ring: its {C}{C} pays Arcane Signet's {2}, as the cast does when the mana is needed.
func TestRule118_3_ActionsCountsAllTheManaOfASource(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 0, "Arcane Signet")
	engine.PutOntoBattlefield(g, 0, "Sol Ring")
	wantOffers(t, g, "Arcane Signet", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(2), Payable: true})
}

// TestRule118_3_ActionsChoosesTheColorOfEachSource checks 118.3, 605.3b: Ezuri, Stalker of Spheres ({2}{G}{U}) is payable with Chromatic Lantern, an Island and two Plains,
// as the player taps Chromatic Lantern for {G}: a source of a color of their choice pays the symbol no other source can.
func TestRule118_3_ActionsChoosesTheColorOfEachSource(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 0, "Ezuri, Stalker of Spheres")
	for _, name := range []string{"Chromatic Lantern", "Island", "Plains", "Plains"} {
		engine.PutOntoBattlefield(g, 0, name)
	}
	wantOffers(t, g, "Ezuri, Stalker of Spheres",
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(2, model.ColorGreen, model.ColorBlue), Payable: true})
}

// TestRule118_3_ActionsSkipsASourceThatDealsDamage checks 118.3: Ancient Tomb deals damage as it taps, so the cast never taps it for the player: {2} isn't payable with it alone.
func TestRule118_3_ActionsSkipsASourceThatDealsDamage(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInHand(g, 0, "Arcane Signet")
	engine.PutOntoBattlefield(g, 0, "Ancient Tomb")
	wantOffers(t, g, "Arcane Signet", castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(2)})
}
