package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const leylineOfSanctityName = "Leyline of Sanctity"

// leylineOfSanctity is Leyline of Sanctity.
func leylineOfSanctity() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: leylineOfSanctityName, ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorWhite: 2}}, Types: model.NewTypeSet(model.CardTypeEnchantment),
		MayBeginOnBattlefield: true,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.PlayerKeywords{Players: model.You(), Keywords: model.NewKeywordSet(model.KeywordHexproof)}}}}},
		},
	})
}

// leylineHands returns a library of 7 cards, all of them the opening hand: the cards, then Forests.
func leylineHands(cards ...string) []string {
	return append(slices.Clone(cards), slices.Repeat([]string{"Forest"}, 7-len(cards))...)
}

// newLeylineGame starts a game of players whose libraries are their opening hands, with the Leylines in the catalog and the cards of own.
func newLeylineGame(t *testing.T, chooser engine.Chooser, libraries [][]string, own ...*model.OracleCard) *engine.Game {
	t.Helper()

	cfg, decks := formatConfig(model.FormatNoCommander, len(libraries))
	for p := range decks {
		decks[p].Library = libraries[p]
	}
	cfg.Catalog = mustCatalog(t, append(own, leylineOfSanctity(), leylineOfTheVoid())...)
	cfg.Chooser = chooser
	return mustNewGameWithOpeningHands(t, cfg, decks)
}

// battlefieldNames returns the names of the permanents of each player, in turn order.
func battlefieldNames(g *engine.Game) []string {
	var found []string
	for p := range g.PlayerCount() {
		found = append(found, names(g, g.Permanents(model.PlayerID(p)))...)
	}
	return found
}

// TestRule103_6_EachPlayerBeginsWithCardsFromTheirOpeningHandInTurnOrder checks 103.6, 103.6a, 101.4e: once every opening hand is kept, the starting player, then each other player in turn order,
// begins the game with any of the cards of their hand that allow it; a player with none isn't asked, and one may leave theirs in hand.
func TestRule103_6_EachPlayerBeginsWithCardsFromTheirOpeningHandInTurnOrder(t *testing.T) {
	t.Parallel()

	var asked []model.PlayerID
	var actions []model.Action
	var offered [][]string
	chooser := picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		actions = append(actions, c.Purpose.Action)
		if c.Purpose.Action != model.ActionBeginOnBattlefield {
			return nil
		}
		asked = append(asked, c.Player)
		var names []string
		for _, o := range c.Options {
			names = append(names, v.Name(o.Object))
		}
		offered = append(offered, names)
		if c.Player == 2 {
			return []int{}
		}
		return []int{0}
	}}

	g := newLeylineGame(t, chooser, [][]string{leylineHands(leylineOfSanctityName), leylineHands(), leylineHands(leylineOfTheVoidName), leylineHands(leylineOfTheVoidName)})

	if want := []model.PlayerID{0, 2, 3}; !slices.Equal(asked, want) {
		t.Errorf("players asked what they begin with = %v, want %v", asked, want)
	}
	if want := [][]string{{leylineOfSanctityName}, {leylineOfTheVoidName}, {leylineOfTheVoidName}}; !slices.EqualFunc(offered, want, slices.Equal) {
		t.Errorf("cards offered = %q, want %q", offered, want)
	}
	if first := slices.Index(actions, model.ActionBeginOnBattlefield); first != 4 {
		t.Errorf("choices of the actions = %v, want the four mulligan declarations first", actions)
	}
	if got, want := battlefieldNames(g), []string{leylineOfSanctityName, leylineOfTheVoidName}; !slices.Equal(got, want) {
		t.Errorf("permanents = %q, want %q", got, want)
	}
	for p, want := range map[model.PlayerID]int{0: 6, 2: 7, 3: 6} {
		if got := len(g.Hand(p)); got != want {
			t.Errorf("len(Hand(%d)) = %d, want %d", p, got, want)
		}
	}
}

// TestRule103_6_APlayerTakesTheirActionsInAnyOrder checks 103.6, 613.7d: a player's cards are put onto the battlefield one at a time in the order they choose.
func TestRule103_6_APlayerTakesTheirActionsInAnyOrder(t *testing.T) {
	t.Parallel()

	var offered []string
	chooser := picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionBeginOnBattlefield {
			return nil
		}
		for _, o := range c.Options {
			offered = append(offered, v.Name(o.Object))
		}
		return []int{1, 0}
	}}
	g := newLeylineGame(t, chooser, [][]string{leylineHands(leylineOfSanctityName, leylineOfTheVoidName), leylineHands()})

	slices.Reverse(offered)
	if got := battlefieldNames(g); len(offered) != 2 || !slices.Equal(got, offered) {
		t.Errorf("permanents = %q, want the cards in the order chosen, %q", got, offered)
	}
}

// TestDefaultChooserBeginsWithEveryCardThatAllowsIt checks the policy of [engine.DefaultChooser] (#280).
func TestDefaultChooserBeginsWithEveryCardThatAllowsIt(t *testing.T) {
	t.Parallel()

	g := newLeylineGame(t, engine.DefaultChooser{}, [][]string{leylineHands(leylineOfSanctityName, leylineOfSanctityName), leylineHands()})

	if got, want := battlefieldNames(g), []string{leylineOfSanctityName, leylineOfSanctityName}; !slices.Equal(got, want) {
		t.Errorf("permanents = %q, want %q", got, want)
	}
}

// TestTheGameWaitsForWhatAPlayerBeginsWithAndItsClonesChooseApart checks that the game of [engine.NewGame] may wait on the choice, and a clone made then makes it apart from the game,
// the act being done again as it ends ([engine.Checks.Replay]) (#280).
func TestTheGameWaitsForWhatAPlayerBeginsWithAndItsClonesChooseApart(t *testing.T) {
	t.Parallel()

	chooser := waiter{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionBeginOnBattlefield {
			return nil // not at once: the game waits
		}
		return []int{}
	}}
	g := newLeylineGame(t, chooser, [][]string{leylineHands(leylineOfSanctityName), leylineHands(leylineOfTheVoidName)})
	if q, ok := g.Question(); !ok || q.Kind != engine.QuestionKindChoice || q.Player != 0 || q.Choice.Purpose.Action != model.ActionBeginOnBattlefield {
		t.Fatalf("Question() = %+v, %t, want player 0 asked what they begin with", q, ok)
	}
	clone := g.Clone()

	mustChoose(t, g, 0)
	mustChoose(t, g, 0)
	mustChoose(t, clone)
	mustChoose(t, clone, 0)

	for name, game := range map[string]struct {
		got  []string
		want []string
	}{
		"game":  {battlefieldNames(g), []string{leylineOfSanctityName, leylineOfTheVoidName}},
		"clone": {battlefieldNames(clone), []string{leylineOfTheVoidName}},
	} {
		if !slices.Equal(game.got, game.want) {
			t.Errorf("permanents of the %s = %q, want %q", name, game.got, game.want)
		}
	}
}

// TestRule103_8_WhatBeginsTheGameOnTheBattlefieldEnteredInNoTurn checks 103.6a, 103.8: a permanent that begins the game on the battlefield is there before the first turn,
// so it didn't enter it.
func TestRule103_8_WhatBeginsTheGameOnTheBattlefieldEnteredInNoTurn(t *testing.T) {
	t.Parallel()

	var entered int
	var leylineEntered bool
	probe := instant("Entry Probe", model.Do(func(ctx model.Ctx) {
		entered = ctx.PermanentsEntered(model.ObjectFilter{})
		leylineEntered = len(ctx.Permanents(model.ObjectFilter{Where: func(v model.View, o model.Object) bool { return v.EnteredThisTurn(o.ID) }})) > 0
	}))
	g := newLeylineGame(t, engine.DefaultChooser{}, [][]string{leylineHands(leylineOfSanctityName), leylineHands()}, probe)

	mustCastWith(t, g, 0, "Entry Probe", engine.CastChoices{})
	passAll(t, g)

	if entered != 0 || leylineEntered {
		t.Errorf("permanents that entered this turn = %d, one of them on the battlefield %t, want none", entered, leylineEntered)
	}
}

// TestRule302_6_WhatBeginsTheGameOnTheBattlefieldCanAttackInTheFirstTurn checks 302.6, 103.6a: the starting player has controlled what they began the game with since before their first turn began,
// so a Leyline that Opalescence makes a creature attacks in it.
func TestRule302_6_WhatBeginsTheGameOnTheBattlefieldCanAttackInTheFirstTurn(t *testing.T) {
	t.Parallel()

	g := newLeylineGame(t, engine.DefaultChooser{}, [][]string{leylineHands(leylineOfSanctityName), leylineHands()}, opalescence())
	engine.PutOntoBattlefield(g, 0, "Opalescence")
	leyline := permanentNamed(g, 0, leylineOfSanctityName)
	mustPassUntil(t, g, 1, model.StepDeclareAttackers)

	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: leyline, Defender: 1}}); err != nil {
		t.Errorf("DeclareAttackers() with the Leyline returned unexpected error: %v", err)
	}
}

// TestRule302_6_ACreatureBegunWithIsSummoningSickUntilItsControllersFirstTurn checks 302.6, 103.6a: a player who has had no turn hasn't controlled a creature since their most recent turn began,
// so its ability with the tap symbol waits for their first turn.
func TestRule302_6_ACreatureBegunWithIsSummoningSickUntilItsControllersFirstTurn(t *testing.T) {
	t.Parallel()

	source := model.Permanent(model.CopiableValues{
		Name: "Opening Mana Creature", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		MayBeginOnBattlefield: true,
		Abilities:             []model.Ability{model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor}},
	})
	g := newLeylineGame(t, engine.DefaultChooser{}, [][]string{leylineHands(), leylineHands("Opening Mana Creature")}, source)
	id := permanentNamed(g, 1, "Opening Mana Creature")
	green := engine.ManaChoice{Color: model.ColorGreen}
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	first := g.Clone() // passing priority in it would leave the next turn's passes one off
	mustPassToPlayer(t, first, 1)
	if err := first.TapForMana(1, id, green); err == nil {
		t.Error("TapForMana() in the first turn, before the player's first, returned no error, want one")
	}

	mustPassUntil(t, g, 2, model.StepUpkeep)
	if err := g.TapForMana(1, id, green); err != nil {
		t.Errorf("TapForMana() in the player's first turn returned unexpected error: %v", err)
	}
}

// TestRule103_8_WhatReadsWhatEnteredThisTurnSeesNothingOfWhatBeganTheGame checks 103.6a, 103.8, 613: a static ability of a permanent that begins the game on the battlefield,
// which reads what entered this turn, applies as nothing did, once the game has started.
func TestRule103_8_WhatReadsWhatEnteredThisTurnSeesNothingOfWhatBeganTheGame(t *testing.T) {
	t.Parallel()

	creatures := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	watcher := model.Permanent(model.CopiableValues{
		Name: "Opening Watcher", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		MayBeginOnBattlefield: true,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: creatures},
				Mods: []model.Mod{model.ModifyPT{PT: model.Dynamic(func(v model.View, _ model.Object) model.PT {
					n := v.PermanentsEntered(model.ObjectFilter{})
					for _, id := range v.Permanents(model.ObjectFilter{}) {
						if v.EnteredThisTurn(id) {
							n += 100
						}
					}
					return model.PT{Power: n, Toughness: n}
				})}},
			}},
			// Its filter has the characteristics read as the creature enters.
			model.Whenever(model.Enters(model.A(model.ObjectFilter{Types: creatures.Types, Where: func(_ model.View, o model.Object) bool { return o.Power >= 0 }})), model.Do(func(model.Ctx) {})),
		},
	})
	g := newLeylineGame(t, engine.DefaultChooser{}, [][]string{leylineHands("Opening Watcher"), leylineHands()}, watcher)

	if o, _ := g.Object(permanentNamed(g, 0, "Opening Watcher")); o.Power != 1 {
		t.Errorf("power = %d, want 1", o.Power)
	}
}

// opalescence is Opalescence.
func opalescence() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Opalescence", ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorWhite: 2}}, Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeEnchantment), ExcludedSubtypes: model.ListOf(model.SubtypeAura), Another: true}},
				Mods: []model.Mod{
					model.AddTypes{Types: model.NewTypeSet(model.CardTypeCreature)},
					model.SetPT{PT: model.Dynamic(func(_ model.View, o model.Object) model.PT {
						return model.PT{Power: o.ManaValue(), Toughness: o.ManaValue()}
					})},
				},
			}},
		},
	})
}
