package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// knownTo returns the names of the cards of the other player's hand, then of their library from the bottom up, that the player sees.
func knownTo(g *engine.Game, viewer, p model.PlayerID) []string {
	view := g.ViewOf(viewer)
	seen := slices.Concat(view.Hand(p), view.Library(p))
	return names(g, slices.DeleteFunc(seen, func(id model.ObjectID) bool { return id == 0 }))
}

// TestAnOpponentKnowsTheCardsATextReveals checks that the opponent of who plays the card knows, once it has resolved, those cards left in a hand or a library that its text has revealed (701.20a),
// and no other: neither one its controller looked at and took or left without revealing it (701.20e), nor one they found that the text doesn't reveal (701.23e).
func TestAnOpponentKnowsTheCardsATextReveals(t *testing.T) {
	t.Parallel()

	declining := func(a model.Action) engine.Chooser { return decliner{declined: []model.Action{a}} }
	attacks := func(library []string, permanents ...engine.Permanent) engine.Start {
		s := mainPhase(nil, permanents...)
		s.Players[0].Library = engine.NewLibrary(library...)
		return s
	}
	lands := func(s engine.Start, names ...string) engine.Start {
		s.Battlefield = permanentsNamed(names...)
		return s
	}
	partnerWith := lands(searchStart("Sylvia Brightspear", "Island"), "Plains", "Plains", "Plains")
	partnerWith.Players[1].Library = engine.NewLibrary("Island", "Khorvath Brightflame")
	warped := spellStart("Chaos Warp", []string{"Mountain", "Mountain", "Mountain"}, engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1, Token: true})
	warped.Players[1].Library = engine.NewLibrary("Lightning Bolt")
	dying := spellStart("Lightning Bolt", []string{"Mountain"}, engine.Permanent{Card: "Matter Reshaper"})
	dying.Players[0].Library = engine.NewLibrary("Island", "Serra Angel")
	upkeep := func(t *testing.T, g *engine.Game) {
		t.Helper()
		mustPassTo(t, g, 5, model.StepUpkeep)
		mustResolveStack(t, g)
	}
	castHorn := func(t *testing.T, g *engine.Game) {
		t.Helper()
		mustCastAndResolve(t, g, "Herald's Horn")
		upkeep(t, g)
	}
	activate := func(t *testing.T, g *engine.Game) {
		t.Helper()
		if err := g.ActivateAbility(0, g.Permanents(0)[0], 0, engine.CastChoices{}); err != nil {
			t.Fatalf("ActivateAbility(0, %s, 0) returned unexpected error: %v", nameOf(g, g.Permanents(0)[0]), err)
		}
		mustResolveStack(t, g)
	}
	cycle := func(t *testing.T, g *engine.Game) {
		t.Helper()
		if err := g.ActivateAbility(0, g.Hand(0)[0], 0, engine.CastChoices{}); err != nil {
			t.Fatalf("ActivateAbility(0, %s, 0) returned unexpected error: %v", nameOf(g, g.Hand(0)[0]), err)
		}
		mustResolveStack(t, g)
	}

	for _, tc := range []struct {
		name    string
		chooser engine.Chooser
		start   engine.Start
		play    func(*testing.T, *engine.Game)
		owner   model.PlayerID // whose cards they are, player 0's but where they are the opponent's
		known   []string
	}{
		{name: "Satyr Wayfinder", start: searchStart("Satyr Wayfinder", "Forest", "Sol Ring", "Grizzly Bears", "Island", "Hill Giant"), play: mustCastFromHandAndResolve, known: []string{"Island"}},
		{
			name: "Fact or Fiction", chooser: piles{first: []string{"Forest"}, offered: &[]string{}}, known: []string{"Opt"},
			start: lands(searchStart("Fact or Fiction", "Forest", "Opt"), "Island", "Island", "Island", "Island"), play: mustCastFromHandAndResolve,
		},
		{name: "Matter Reshaper", start: dying, known: []string{"Serra Angel"}, play: func(t *testing.T, g *engine.Game) {
			t.Helper()
			mustCastAt(t, g, mustPermanentNamed(t, g, 0, "Matter Reshaper").ID)
		}},
		{name: "Ambassador K'Ehleyr", start: attacks([]string{"Island", "Opt"}, permanentsNamed("Ambassador K'Ehleyr")...), known: []string{"Opt"}, play: func(t *testing.T, g *engine.Game) {
			t.Helper()
			mustPassTo(t, g, 3, model.StepBeginningOfCombat)
			mustResolveStack(t, g)
		}},
		{name: "Alexander, Ship's Fool", start: attacks([]string{"Island", "Opt"}, permanentsNamed("Alexander, Ship's Fool")...), play: activate, known: []string{"Opt"}},
		{name: "Commander Spock", start: attacks([]string{"Island", "Hill Giant"}, permanentsNamed("Commander Spock")...), play: mustAttackWithFirstAndResolve, known: []string{"Hill Giant"}},
		{name: "B'Elanna Torres, an artifact", start: attacks([]string{"Island", "Sol Ring"}, permanentsNamed("B'Elanna Torres, Scrapper", "Island", "Island")...), play: activate, known: []string{"Sol Ring"}},
		{name: "B'Elanna Torres, a land", start: attacks([]string{"Sol Ring", "Island"}, permanentsNamed("B'Elanna Torres, Scrapper", "Island", "Island")...), play: activate, known: []string{"Island"}},
		{
			name: "B'Elanna Torres, declined", chooser: declining(model.ActionReveal), play: activate,
			start: attacks([]string{"Island", "Sol Ring"}, permanentsNamed("B'Elanna Torres, Scrapper", "Island", "Island")...),
		},
		{name: "Herald's Horn", chooser: naming("Bear"), start: chosenTypeStart([]string{"Herald's Horn"}, "Forest", "Grizzly Bears"), play: castHorn, known: []string{"Grizzly Bears"}},
		{name: "Herald's Horn, declined", chooser: decliningToPutIntoHand{}, start: chosenTypeStart([]string{"Herald's Horn"}, "Forest", "Grizzly Bears"), play: castHorn},
		{name: "Sidequest: Catch a Fish", start: attacks([]string{"Forest", "Grizzly Bears"}, permanentsNamed("Sidequest: Catch a Fish")...), play: upkeep, known: []string{"Grizzly Bears"}},
		{
			name: "Adaptive Omnitool", play: mustAttackWithFirstAndResolve, known: []string{"Sol Ring"},
			start: attacks([]string{"Island", "Sol Ring", "Forest"}, engine.Permanent{Card: "Grizzly Bears"}, engine.Permanent{Card: "Adaptive Omnitool", AttachedTo: 1}),
		},
		{name: "Cultivate", start: searchStart("Cultivate", "Dryad Arbor", "Plains", "Plains"), play: mustCastFromHandAndResolve, known: []string{"Plains"}},
		{
			name: "Captain Kirk, Boldly Going", play: mustCastFromHandAndResolve, known: []string{"Plains"},
			start: lands(searchStart("Captain Kirk, Boldly Going", "Dryad Arbor", "Plains"), "Forest", "Forest", "Plains", "Island"),
		},
		{name: "Sylvia Brightspear", start: partnerWith, play: mustCastFromHandAndResolve, owner: 1, known: []string{"Khorvath Brightflame"}},
		{name: "Chaos Warp", start: warped, owner: 1, known: []string{"Lightning Bolt"}, play: func(t *testing.T, g *engine.Game) {
			t.Helper()
			mustCastAt(t, g, g.Permanents(1)[0])
		}},
		{name: "Horta", start: searchStart("Horta", "Dryad Arbor", "Plains"), play: cycle, known: []string{"Plains"}}, // basic landcycling
		{
			name: "Sarkhan, Dragon Ascendant", play: mustCastFromHandAndResolve, known: []string{"Rapacious Dragon"},
			start: mainPhase([]string{"Sarkhan, Dragon Ascendant", "Rapacious Dragon", "Hill Giant"}, permanentsNamed("Mountain", "Mountain")...),
		},
		{name: "Demonic Tutor", start: lands(searchStart("Demonic Tutor", "Island", "Sol Ring"), "Swamp", "Swamp"), play: mustCastFromHandAndResolve},
		{name: "Impulse", start: lands(searchStart("Impulse", "Island", "Sol Ring"), "Island", "Island"), play: mustCastFromHandAndResolve},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, tc.chooser, tc.start)
			tc.play(t, g)

			if got := knownTo(g, 1-tc.owner, tc.owner); !slices.Equal(got, tc.known) {
				t.Errorf("the cards of player %d's hand and library their opponent knows = %q, want %q", tc.owner, got, tc.known)
			}
		})
	}
}
