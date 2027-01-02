package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const scarletWitch = "Scarlet Witch, Chaotic Avenger"

// witchStart is player 0's main phase with Scarlet Witch first among their permanents and their library topped by the cards, the last one on top.
func witchStart(tops ...string) engine.Start {
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary(append([]string{"Island", "Island"}, tops...)...)},
			{Life: 20, Library: engine.NewLibrary("Island", "Island", "Island")},
		},
		Battlefield: []engine.Permanent{{Card: scarletWitch}},
	}
}

// TestScarletWitchChaoticAvengerHasFlying checks "Flying": a creature without flying or reach can't block her.
func TestScarletWitchChaoticAvengerHasFlying(t *testing.T) {
	t.Parallel()

	if !mustPermanentNamed(t, mustGameAt(t, witchStart("Island")), 0, scarletWitch).Keywords.Has(model.KeywordFlying) {
		t.Error("Scarlet Witch doesn't have flying")
	}
}

// TestScarletWitchChaoticAvengerExilesTheTopTwoCardsFaceDown checks "look at the top two cards of your library, then exile them face down": her controller alone sees
// them, and neither creature, being no Hero, is cast.
func TestScarletWitchChaoticAvengerExilesTheTopTwoCardsFaceDown(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, witchStart("Grizzly Bears", "Hill Giant"))

	mustConnectWithFirst(t, g)

	var mine, theirs []string
	for _, id := range g.Exile() {
		o, _ := g.ViewOf(0).Object(id)
		mine = append(mine, o.Name)
		o, _ = g.ViewOf(1).Object(id)
		theirs = append(theirs, o.Name)
	}
	slices.Sort(mine)
	if !slices.Equal(mine, []string{"Grizzly Bears", "Hill Giant"}) {
		t.Errorf("player 0 sees %q in exile, want the two creatures", mine)
	}
	if !slices.Equal(theirs, []string{"", ""}) {
		t.Errorf("player 1 sees %q in exile, want two cards without names", theirs)
	}
}

// TestScarletWitchChaoticAvengerCastsAHeroOrNoncreatureSpell checks "then you may cast a Hero or noncreature spell ... without paying its mana cost", with no land:
// an artifact, and a Hero creature; one spell alone, of two.
func TestScarletWitchChaoticAvengerCastsAHeroOrNoncreatureSpell(t *testing.T) {
	t.Parallel()

	for name, tops := range map[string][]string{
		"noncreature": {"Grizzly Bears", "Sol Ring"},
		"hero":        {"Grizzly Bears", "Ant-Man, Elusive Avenger"},
		"one_of_two":  {"Mind Stone", "Sol Ring"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, witchStart(tops...))

			mustConnectWithFirst(t, g)

			if got := len(g.Permanents(0)); got != 2 {
				t.Errorf("Permanents(0) = %q, want one spell cast", names(g, g.Permanents(0)))
			}
			if got := len(g.Exile()); got != 1 {
				t.Errorf("len(Exile()) = %d, want the other card", got)
			}
		})
	}
}

// TestScarletWitchChaoticAvengerCastsFromAmongAllTheCardsExiledWithIt checks "from among cards exiled with Scarlet Witch": on her second hit, the card left from the
// first, and never a card something else exiled.
func TestScarletWitchChaoticAvengerCastsFromAmongAllTheCardsExiledWithIt(t *testing.T) {
	t.Parallel()

	s := witchStart("Grizzly Bears", "Hill Giant", "Mind Stone", "Sol Ring")
	s.Players[0].Exile = []string{"Commander's Sphere"}
	g := mustGameAt(t, s)
	mustConnectWithFirst(t, g) // casts one of the two artifacts
	mustPassTo(t, g, 5, model.StepPrecombatMain)

	mustConnectWithFirst(t, g)

	permanents := names(g, g.Permanents(0))
	for _, want := range []string{"Mind Stone", "Sol Ring"} {
		if !slices.Contains(permanents, want) {
			t.Errorf("Permanents(0) = %q, want %s cast", permanents, want)
		}
	}
	if slices.Contains(permanents, "Commander's Sphere") {
		t.Errorf("Permanents(0) = %q, want the card she didn't exile left there", permanents)
	}
}

// TestScarletWitchChaoticAvengerCastsWithTheAdditionalCost checks "cast": the spell still asks for its additional cost (118.8), which a player with an empty hand
// can't pay for Thrill of Possibility.
func TestScarletWitchChaoticAvengerCastsWithTheAdditionalCost(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, witchStart("Hill Giant", "Thrill of Possibility"))

	mustConnectWithFirst(t, g)

	if got := len(g.Exile()); got != 2 {
		t.Errorf("len(Exile()) = %d, want both cards: Thrill can't be cast with no card to discard", got)
	}
}

// TestScarletWitchChaoticAvengerCastsEvenIfSheLeft checks that the trigger resolves as it was put on the stack: Lightning Bolt killing her in response, her
// controller still casts.
func TestScarletWitchChaoticAvengerCastsEvenIfSheLeft(t *testing.T) {
	t.Parallel()

	s := witchStart("Grizzly Bears", "Sol Ring")
	s.Players[1].Hand = []string{"Lightning Bolt"}
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Mountain", Owner: 1, EnteredUnder: 1})
	g := mustGameAt(t, s)
	witch := g.Permanents(0)[0]
	mustAttackWithFirstAndResolve(t, g)
	passRound(g) // declare attackers
	passRound(g) // declare blockers
	g.PassPriority()
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(witch)}}}); err != nil {
		t.Fatalf("CastSpell(1, Lightning Bolt) returned unexpected error: %v", err)
	}

	mustResolveStack(t, g)

	if got := names(g, g.Permanents(0)); !slices.Equal(got, []string{"Sol Ring"}) {
		t.Errorf("Permanents(0) = %q, want the Sol Ring alone", got)
	}
}

// TestScarletWitchChaoticAvengerCastGivesKlawIndestructible checks that the card she casts is played from exile (701.18b), which Klaw, Master of Sound watches.
func TestScarletWitchChaoticAvengerCastGivesKlawIndestructible(t *testing.T) {
	t.Parallel()

	s := witchStart("Grizzly Bears", "Sol Ring")
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: klaw})
	g := mustGameAt(t, s)

	mustConnectWithFirst(t, g)

	if !mustBeIndestructible(t, g) {
		t.Error("Klaw isn't indestructible, want it after the spell Scarlet Witch cast from exile")
	}
}

// TestScarletWitchChaoticAvengerCastsOnlyCardsItsControllerMayLookAt checks "cast ... from among cards exiled with Scarlet Witch" with face-down cards (406.3b):
// player 1 took her with Act of Treason and exiled their own Sol Ring, which player 0, having her back, may not cast, even having seen it on top of the library
// through Garruk's Horde.
func TestScarletWitchChaoticAvengerCastsOnlyCardsItsControllerMayLookAt(t *testing.T) {
	t.Parallel()

	for name, horde := range map[string]bool{"never_seen": false, "seen_on_top_of_the_library": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := witchStart("Grizzly Bears", "Hill Giant", "Grizzly Bears", "Hill Giant")
			s.Players[1].Library = engine.NewLibrary("Sol Ring", "Island")
			s.Players[1].Hand = []string{"Act of Treason"}
			for range 3 {
				s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Mountain", Owner: 1, EnteredUnder: 1})
			}
			if horde {
				s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Garruk's Horde", Owner: 1, EnteredUnder: 1})
			}
			g := mustGameChoosingAt(t, decliningCastsOf{player: 1}, s)
			mustStealAndAttack(t, g)
			mustPassTo(t, g, 5, model.StepPrecombatMain)

			mustConnectWithFirst(t, g)

			if got := len(g.Exile()); got != 3 {
				t.Errorf("len(Exile()) = %d, want 3: player 1's card stays there; Permanents(0) = %q", got, names(g, g.Permanents(0)))
			}
		})
	}
}

// TestScarletWitchChaoticAvengerOffersANewControllerNoCardTheyCannotLookAt checks the same the other way round (406.3b): player 1, having taken her, is offered
// none of the cards player 0 exiled with her.
func TestScarletWitchChaoticAvengerOffersANewControllerNoCardTheyCannotLookAt(t *testing.T) {
	t.Parallel()

	s := witchStart("Mind Stone", "Sol Ring")
	s.Players[1].Hand = []string{"Act of Treason"}
	s.Players[1].Library = engine.NewLibrary("Island", "Island", "Island", "Island", "Island")
	for range 3 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Mountain", Owner: 1, EnteredUnder: 1})
	}
	var offered []model.ObjectID
	g := mustGameChoosingAt(t, recordingCasts{offered: &offered}, s)
	mustConnectWithFirst(t, g) // player 0 declines: both cards stay exiled
	mine := slices.Clone(g.Exile())
	offered = nil

	mustStealAndAttack(t, g)

	for _, id := range offered {
		if slices.Contains(mine, id) {
			t.Errorf("player 1 is offered %d, a card player 0 looked at", id)
		}
	}
}

// mustStealAndAttack has player 1 take Scarlet Witch with Act of Treason on their turn, attack player 0 with her, unblocked, and resolve what that triggers.
func mustStealAndAttack(t *testing.T, g *engine.Game) {
	t.Helper()

	witch := mustPermanentNamed(t, g, 0, scarletWitch).ID
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(witch)}}}); err != nil {
		t.Fatalf("CastSpell(1, Act of Treason) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustPassTo(t, g, 4, model.StepDeclareAttackers)
	if err := g.DeclareAttackers(1, []model.Attack{{Attacker: witch, Defender: 0}}); err != nil {
		t.Fatalf("DeclareAttackers(1, Scarlet Witch) returned unexpected error: %v", err)
	}
	passRound(g) // declare attackers
	passRound(g) // declare blockers
	mustResolveStack(t, g)
}

// decliningCastsOf is the default choices, but the player casts nothing an effect offers.
type decliningCastsOf struct {
	engine.DefaultChooser

	player model.PlayerID
}

func (d decliningCastsOf) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Player == d.player && c.Purpose.Action == model.ActionCast {
		return nil, true
	}
	return d.DefaultChooser.Choose(v, c)
}

// recordingCasts declines every cast an effect offers and records what was offered.
type recordingCasts struct {
	engine.DefaultChooser

	offered *[]model.ObjectID
}

func (r recordingCasts) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionCast {
		return r.DefaultChooser.Choose(v, c)
	}
	for _, o := range c.Options {
		*r.offered = append(*r.offered, o.Object)
	}
	return nil, true
}
