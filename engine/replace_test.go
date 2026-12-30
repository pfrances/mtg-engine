package engine_test

// Replacement effects on zone changes (614), and the order they apply in (616.1).

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const (
	testLeyline            = "Test Leyline"
	testUnexiler           = "Test Unexiler"
	testUsurper            = "Test Usurper"
	testGatekeeper         = "Test Gatekeeper"
	testTapland            = "Test Tapland"
	testExiler             = "Test Exiler"
	testDestroyAll         = "Test Destroy All"
	testDestroyAllReversed = "Test Destroy All Reversed"

	leylineOfTheVoidName = "Leyline of the Void"
	dauthiVoidwalkerName = "Dauthi Voidwalker"
)

// leyline is a test card whose static ability reads "If a card would be put into a graveyard from anywhere, put it on the bottom of its owner's library instead".
func leyline() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: testLeyline, Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text:    "If a card would be put into a graveyard from anywhere, put it on the bottom of its owner's library instead.",
				Applies: func(_ model.View, m model.ProposedZoneChange) bool { return m.To == model.ZoneGraveyard },
				Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.To, m.Position = model.ZoneLibrary, model.LibraryPositionBottom
					return m
				},
			}}}}},
		},
	})
}

// leylineOfTheVoid is Leyline of the Void. TODO(#280, 103.6a): beginning the game with it on the battlefield from an opening hand isn't wired.
func leylineOfTheVoid() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: leylineOfTheVoidName, ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlack: 2}}, Types: model.NewTypeSet(model.CardTypeEnchantment),
		Oracle: "If this card is in your opening hand, you may begin the game with it on the battlefield.\n" +
			"If a card would be put into an opponent's graveyard from anywhere, exile it instead.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text: "If a card would be put into an opponent's graveyard from anywhere, exile it instead.",
				Applies: func(v model.View, m model.ProposedZoneChange) bool {
					o := v.Object(m.Object)
					return m.To == model.ZoneGraveyard && !o.Token && model.AnOpponent().Matches(v, o.Owner)
				},
				Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.To = model.ZoneExile
					return m
				},
			}}}}},
		},
	})
}

// dauthiVoidwalker is Dauthi Voidwalker. Only its replacement effect is wired, and it puts no void counter on the card it exiles: shadow and its activated ability aren't wired.
func dauthiVoidwalker() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: dauthiVoidwalkerName, ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 2}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Dauthi", "Rogue"), Power: 3, Toughness: 2,
		Oracle: "Shadow (This creature can block or be blocked by only creatures with shadow.)\n" +
			"If a card would be put into an opponent's graveyard from anywhere, instead exile it with a void counter on it.\n" +
			"{T}, Sacrifice this creature: Choose an exiled card an opponent owns with a void counter on it. You may play it this turn without paying its mana cost.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text: "If a card would be put into an opponent's graveyard from anywhere, instead exile it with a void counter on it.",
				Applies: func(v model.View, m model.ProposedZoneChange) bool {
					o := v.Object(m.Object)
					return m.To == model.ZoneGraveyard && !o.Token && model.AnOpponent().Matches(v, o.Owner)
				},
				Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.To = model.ZoneExile
					return m
				},
			}}}}},
		},
	})
}

// unexiler is a test card whose static ability reads "If a card would be put into exile from anywhere, put it into its owner's graveyard instead".
func unexiler() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: testUnexiler, Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text:    "If a card would be put into exile from anywhere, put it into its owner's graveyard instead.",
				Applies: func(_ model.View, m model.ProposedZoneChange) bool { return m.To == model.ZoneExile },
				Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.To = model.ZoneGraveyard
					return m
				},
			}}}}},
		},
	})
}

// usurper is a test card: "Creatures enter under your control", a replacement that modifies under whose control they enter (616.1b).
func usurper() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: testUsurper, Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text: "Creatures enter under your control.",
				Kind: model.ReplacementKindControl,
				Applies: func(v model.View, m model.ProposedZoneChange) bool {
					return m.To == model.ZoneBattlefield && m.Controller != v.You() && v.Object(m.Object).Types.Has(model.CardTypeCreature)
				},
				Modify: func(v model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.Controller = v.You()
					return m
				},
			}}}}},
		},
	})
}

// gatekeeper is a test card whose static ability reads "Creatures your opponents would control enter tapped".
func gatekeeper() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: testGatekeeper, Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text: "Creatures your opponents would control enter tapped.",
				Applies: func(v model.View, m model.ProposedZoneChange) bool {
					return m.To == model.ZoneBattlefield && model.AnOpponent().Matches(v, m.Controller) && !m.Tapped && v.Object(m.Object).Types.Has(model.CardTypeCreature)
				},
				Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.Tapped = true
					return m
				},
			}}}}},
		},
	})
}

// tapland is a test card: a land that "enters tapped" (614.1c).
func tapland() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: testTapland, Types: model.NewTypeSet(model.CardTypeLand),
		Abilities: []model.Ability{model.EntersTapped()},
	})
}

// exiler is a test creature whose static ability reads "If a creature would die, exile it instead".
func exiler() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: testExiler, Types: model.NewTypeSet(model.CardTypeCreature), Power: 2, Toughness: 2,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text: "If a creature would die, exile it instead.",
				Applies: func(v model.View, m model.ProposedZoneChange) bool {
					return m.From == model.ZoneBattlefield && m.To == model.ZoneGraveyard && v.Object(m.Object).Types.Has(model.CardTypeCreature)
				},
				Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.To = model.ZoneExile
					return m
				},
			}}}}},
		},
	})
}

// destroyAll is a test sorcery that destroys all nonland permanents at once (608.2f), the one moved first being the one that entered the battlefield first,
// or last if reversed, so that a test sees that the order of the moves of one event changes nothing.
func destroyAll(name string, reversed bool) *model.OracleCard {
	return model.Sorcery(model.CopiableValues{Name: name,
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ids := ctx.Permanents(model.ObjectFilter{ExcludedTypes: model.NewTypeSet(model.CardTypeLand)})
				if reversed {
					slices.Reverse(ids)
				}
				ctx.Destroy(ids...)
			})},
		},
	})
}

// mustNewReplacementGame is [mustNewGameInMainPhaseWith] for a game with the test cards of this file besides those of [mustCatalog].
func mustNewReplacementGame(t *testing.T, chooser engine.Chooser) *engine.Game {
	t.Helper()

	cfg := engine.Config{Catalog: mustCatalog(t, leyline(), leylineOfTheVoid(), dauthiVoidwalker(), unexiler(), usurper(), gatekeeper(), tapland(), exiler(), destroyAll(testDestroyAll, false), destroyAll(testDestroyAllReversed, true)), Chooser: chooser}
	decks := make([]engine.Deck, 4)
	for p := range decks {
		decks[p].Library = []string{"Island", "Island", "Island", "Island", "Island"}
	}
	g := mustNewGameFrom(t, cfg, decks)
	passAll(g) // upkeep
	passAll(g) // draw
	return g
}

// replacementChooser chooses the replacement of the source among those to apply, and records each such choice; it chooses everything else as DefaultChooser does.
func replacementChooser(source *model.ObjectID, asked *[]choices.Choice) engine.Chooser {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionApplyReplacement {
			return nil
		}
		*asked = append(*asked, c)
		return indexes(c, *source)
	}}
}

// TestRule616_1_TheAffectedObjectsControllerChoosesTheReplacementToApply checks 616.1, 616.1e, 616.1f: Luminous Phantom, controlled by player 0, would be put into
// a graveyard with an opponent's Test Leyline on the battlefield. Both replacements apply, and player 0 chooses which first; the other then no longer applies.
func TestRule616_1_TheAffectedObjectsControllerChoosesTheReplacementToApply(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name        string
		chooseOwn   bool
		wantExiled  bool
		wantLibrary bool
	}{
		{name: "the Phantom's own", chooseOwn: true, wantExiled: true},
		{name: "the Leyline's", wantLibrary: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var source model.ObjectID
			var asked []choices.Choice
			g := mustNewReplacementGame(t, replacementChooser(&source, &asked))
			mustDisturbVeteran(t, g)
			mustResolveStack(t, g)
			phantom := lastIn(g.Permanents(0))
			leyline := engine.PutOntoBattlefield(g, 1, testLeyline)
			source = leyline
			if tc.chooseOwn {
				source = phantom
			}

			engine.PutIntoGraveyard(g, phantom)

			if len(asked) != 1 {
				t.Fatalf("replacement choices = %d, want 1", len(asked))
			}
			c := asked[0]
			if c.Player != 0 || c.Object != phantom || len(c.Options) != 2 || c.Least != 1 || c.Most != 1 {
				t.Errorf("choice = %+v, want player 0 choosing one of two for the Phantom (%d)", c, phantom)
			}
			if got := indexes(c, phantom, leyline); got[0] < 0 || got[1] < 0 {
				t.Errorf("options = %+v, want the Phantom's and the Leyline's", c.Options)
			}
			_, exiled := hasCardNamed(g, g.Exile(), lunarchVeteran)
			bottom := g.Library(0)[0]
			inLibrary := g.Name(bottom) == lunarchVeteran
			if exiled != tc.wantExiled || inLibrary != tc.wantLibrary {
				t.Errorf("exiled, on the bottom of the library = %t, %t; want %t, %t", exiled, inLibrary, tc.wantExiled, tc.wantLibrary)
			}
			if _, ok := hasCardNamed(g, g.Graveyard(0), lunarchVeteran); ok {
				t.Errorf("Graveyard(0) = %q, want no Lunarch Veteran", names(g, g.Graveyard(0)))
			}
		})
	}
}

// TestReplacementsOfferTheObjectsOwnFirst checks the order the replacements of a move are offered in, which [engine.DefaultChooser] applies them in
// (616.1e lets the player choose any): Luminous Phantom would be put into a graveyard with an opponent's Leyline of the Void on the battlefield, and its own replacement
// comes first, before those of the static abilities of the permanents. Issue #121 (PR 4b) keeps that order as a card's own replacement effects become static abilities.
func TestReplacementsOfferTheObjectsOwnFirst(t *testing.T) {
	t.Parallel()

	var asked []choices.Choice
	g := mustNewReplacementGame(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionApplyReplacement {
			asked = append(asked, c)
		}
		return nil
	}})
	mustDisturbVeteran(t, g)
	mustResolveStack(t, g)
	phantom := lastIn(g.Permanents(0))
	leyline := engine.PutOntoBattlefield(g, 1, leylineOfTheVoidName)

	engine.PutIntoGraveyard(g, phantom)

	if len(asked) != 1 {
		t.Fatalf("replacement choices = %d, want 1", len(asked))
	}
	if got, want := indexes(asked[0], phantom, leyline), []int{0, 1}; !slices.Equal(got, want) {
		t.Errorf("indexes of the Phantom's and Leyline of the Void's options = %v, want %v", got, want)
	}
}

// TestRule614_5_AReplacementAppliesOnceToAnEvent checks 614.5, 616.2: Luminous Phantom would be put into a graveyard with Test Unexiler on the battlefield.
// Its own replacement exiles it instead, which makes the Unexiler's apply, which puts it into the graveyard instead: the Phantom's has applied to the event already.
func TestRule614_5_AReplacementAppliesOnceToAnEvent(t *testing.T) {
	t.Parallel()

	var source model.ObjectID
	var asked []choices.Choice
	g := mustNewReplacementGame(t, replacementChooser(&source, &asked))
	mustDisturbVeteran(t, g)
	mustResolveStack(t, g)
	phantom := lastIn(g.Permanents(0))
	engine.PutOntoBattlefield(g, 1, testUnexiler)

	engine.PutIntoGraveyard(g, phantom)

	if len(asked) != 0 {
		t.Errorf("replacement choices = %+v, want none: only one applies at a time", asked)
	}
	if _, ok := hasCardNamed(g, g.Graveyard(0), lunarchVeteran); !ok {
		t.Errorf("Graveyard(0) = %q, want Lunarch Veteran", names(g, g.Graveyard(0)))
	}
	if _, ok := hasCardNamed(g, g.Exile(), lunarchVeteran); ok {
		t.Errorf("Exile() = %q, want no Lunarch Veteran", names(g, g.Exile()))
	}
}

// TestRule616_1b_AControlChangingReplacementIsAppliedBeforeAnyOther checks 616.1b, 616.1f: Grizzly Bears would enter under player 1's control,
// with player 0's Test Gatekeeper and Test Usurper on the battlefield, the Gatekeeper first. The Usurper's must be applied first, without a choice;
// the bears then enter under player 0's control, which the Gatekeeper's no longer applies to: untapped.
func TestRule616_1b_AControlChangingReplacementIsAppliedBeforeAnyOther(t *testing.T) {
	t.Parallel()

	var source model.ObjectID
	var asked []choices.Choice
	g := mustNewReplacementGame(t, replacementChooser(&source, &asked))
	engine.PutOntoBattlefield(g, 0, testGatekeeper)
	engine.PutOntoBattlefield(g, 0, testUsurper)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.ExilePermanent(g, bears)

	permanent := engine.ReturnFromExile(g, lastIn(g.Exile()))

	if len(asked) != 0 {
		t.Errorf("replacement choices = %+v, want none: the Usurper's must be applied first", asked)
	}
	controller, _ := g.Controller(permanent)
	tapped, _ := g.IsTapped(permanent)
	if g.Name(permanent) != "Grizzly Bears" || controller != 0 || tapped {
		t.Errorf("entered %q under player %d, tapped %t; want Grizzly Bears under player 0, untapped", g.Name(permanent), controller, tapped)
	}
}

// TestRule614_1c_ALandThatEntersTappedEntersTapped checks 614.1c, 113.6h: "This land enters tapped" replaces the land being played entering the battlefield.
func TestRule614_1c_ALandThatEntersTappedEntersTapped(t *testing.T) {
	t.Parallel()

	g := mustNewReplacementGame(t, nil)
	land := engine.PutInHand(g, 0, testTapland)[0]

	permanent, err := g.PlayLand(0, land)
	if err != nil {
		t.Fatalf("PlayLand(0, %s) returned unexpected error: %v", testTapland, err)
	}
	if tapped, _ := g.IsTapped(permanent); !tapped {
		t.Errorf("IsTapped(%s) = false, want true", testTapland)
	}
}

// TestRule608_2f_TheReplacementsOfAnEventAreThoseOfTheGameBeforeIt checks 608.2f, 614.1, 614.4, 613.1f: Test Exiler and Grizzly Bears destroyed at once, both are exiled,
// whichever moves first: the Exiler's replacement exists as the event would happen. Luminous Phantom destroyed with Humility goes to the graveyard, whichever
// moves first: as the event would happen, it has lost its abilities.
func TestRule608_2f_TheReplacementsOfAnEventAreThoseOfTheGameBeforeIt(t *testing.T) {
	t.Parallel()

	for _, spell := range []string{testDestroyAll, testDestroyAllReversed} {
		t.Run("Exiler and bears/"+spell, func(t *testing.T) {
			t.Parallel()

			g := mustNewReplacementGame(t, nil)
			engine.PutOntoBattlefield(g, 0, testExiler)
			engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

			engine.Resolving(g, spell)()

			if got := names(g, g.Exile()); !slices.Contains(got, testExiler) || !slices.Contains(got, "Grizzly Bears") {
				t.Errorf("Exile() = %q, want Test Exiler and Grizzly Bears", got)
			}
		})
		t.Run("Phantom and Humility/"+spell, func(t *testing.T) {
			t.Parallel()

			g := mustNewReplacementGame(t, nil)
			mustDisturbVeteran(t, g)
			mustResolveStack(t, g)
			engine.PutOntoBattlefield(g, 1, "Humility")

			engine.Resolving(g, spell)()

			if _, ok := hasCardNamed(g, g.Graveyard(0), lunarchVeteran); !ok {
				t.Errorf("Graveyard(0) = %q, want Lunarch Veteran", names(g, g.Graveyard(0)))
			}
		})
	}
}

// TestRule614_4_EmbraceOblivionGoesToItsGraveyardOnceDauthiVoidwalkerIsDestroyed checks 614.4, 608.2n: player 0's Embrace Oblivion destroys player 1's Dauthi Voidwalker,
// then is put into player 0's graveyard as it finishes resolving. That is an event of its own, after the Voidwalker left: its replacement no longer exists.
func TestRule614_4_EmbraceOblivionGoesToItsGraveyardOnceDauthiVoidwalkerIsDestroyed(t *testing.T) {
	t.Parallel()

	g := mustNewReplacementGame(t, nil)
	sacrificed := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	voidwalker := engine.PutOntoBattlefield(g, 1, dauthiVoidwalkerName)
	mustCastWith(t, g, 0, "Embrace Oblivion", engine.CastChoices{Targets: oneEach(model.TargetObject(voidwalker)), Paid: []model.ObjectID{sacrificed}}, model.ColorBlack)

	mustResolveStack(t, g)

	if _, ok := hasCardNamed(g, g.Graveyard(1), dauthiVoidwalkerName); !ok {
		t.Fatalf("Graveyard(1) = %q, want Dauthi Voidwalker destroyed", names(g, g.Graveyard(1)))
	}
	if _, ok := hasCardNamed(g, g.Graveyard(0), "Embrace Oblivion"); !ok {
		t.Errorf("Graveyard(0) = %q, Exile() = %q, want Embrace Oblivion in its owner's graveyard", names(g, g.Graveyard(0)), names(g, g.Exile()))
	}
}
