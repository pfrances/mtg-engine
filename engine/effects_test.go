package engine_test

// The continuous effects resolutions create (611.2), goad among them (701.15): who each is for, how long each lasts and the order they are kept in.

import (
	"reflect"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// TestRule609_4b_ChromaticOrreryLetsThePayerOfAWardCostSpendTheirManaAsThoughItWereOfAnyColor checks 609.4b, 702.21a, 118.12a: player 1, who controls Chromatic Orrery,
// targets player 0's creature that has ward {U} with Swords to Plowshares, and pays the ward cost with white mana: the rule about spending mana is the payer's, not the ward controller's.
func TestRule609_4b_ChromaticOrreryLetsThePayerOfAWardCostSpendTheirManaAsThoughItWereOfAnyColor(t *testing.T) {
	t.Parallel()

	warded := testCreature("Warded", model.Ward(model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}}))
	cfg, decks := testConfig(t, warded)
	asked := 0
	cfg.Chooser = asksToPayMana(true, &asked)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	target := engine.PutOntoBattlefield(g, 0, "Warded")
	engine.Tap(g, engine.PutOntoBattlefield(g, 1, "Chromatic Orrery")) // its own mana would pay the cost
	mustPassToPlayer(t, g, 1)
	mustSwordsAt(t, g, 1, target)
	engine.AddMana(g, 1, model.ColorWhite)
	resolveStack(t, g)

	if controls(g, 0, target) {
		t.Errorf("Permanents(0) = %q, want Warded exiled: player 1 paid its ward cost with white mana (asked %d times)", permanentNames(g, 0), asked)
	}
}

// TestRule702_185a_TheOwnerOfAWarpedCardCastsItWhicheverSeatTheyHave checks 702.185a: player 1 warps Knight Luminary on their turn, and casts it from exile on a later turn of theirs.
func TestRule702_185a_TheOwnerOfAWarpedCardCastsItWhicheverSeatTheyHave(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustCastWith(t, g, 1, "Knight Luminary", engine.CastChoices{Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindWarp}}, mana(model.ColorWhite, model.ColorColorless)...)
	mustResolveStack(t, g)
	mustPassUntil(t, g, 2, model.StepEnd)
	mustResolveStack(t, g)
	i := slices.IndexFunc(g.Exile(), func(id model.ObjectID) bool { return g.Name(id) == "Knight Luminary" })
	if i < 0 {
		t.Fatalf("Exile() = %v, want Knight Luminary", names(g, g.Exile()))
	}
	exiled := g.Exile()[i]
	mustPassUntil(t, g, 6, model.StepPrecombatMain)

	mustCastID(t, g, 1, exiled, engine.CastChoices{}, model.ColorWhite, model.ColorColorless, model.ColorColorless, model.ColorColorless)
}

// TestRule716_3d_TheControllerOfAnAdventureCastsItsCardFromExileWhicheverSeatTheyHave checks 716.3d: player 1 casts Stomp, and on their turn casts Bonecrusher Giant from exile.
func TestRule716_3d_TheControllerOfAnAdventureCastsItsCardFromExileWhicheverSeatTheyHave(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	giant := engine.PutInHand(g, 1, "Bonecrusher Giant")[0]
	mustPassToPlayer(t, g, 1)
	mustCastID(t, g, 1, giant, engine.CastChoices{Way: spellcast.Way{Form: model.FormAdventure}, Targets: oneEach(model.TargetPlayer(0))}, R, R)
	mustResolveStack(t, g)
	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Bonecrusher Giant"}) {
		t.Fatalf("Exile() = %q, want the Bonecrusher Giant", got)
	}
	exiled := g.Exile()[0]
	mustPassUntil(t, g, 2, model.StepPrecombatMain)

	mustCastID(t, g, 1, exiled, engine.CastChoices{}, R, model.ColorColorless, model.ColorColorless)
}

// TestActionsOffersThePermissionsOfResolutionsFirstInTheOrderTheyWereCreated checks #277: the rules in force are listed with the resolutions' first, in their timestamp order,
// then the permanents', which the offers to cast follow: Grizzly Bears in a graveyard is offered through two permissions of resolutions, then through Karador, Ghost Chieftain's.
func TestActionsOffersThePermissionsOfResolutionsFirstInTheOrderTheyWereCreated(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Karador, Ghost Chieftain")
	for _, name := range []string{"Hill Giant", "Typhoid Rats"} {
		source := engine.PutOntoBattlefield(g, 1, name)
		engine.Create(g, source, 0, model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{From: model.ZoneGraveyard, Spells: model.AnySpell}}}})
	}
	engine.PutInGraveyard(g, 0, "Grizzly Bears")

	var via []string
	for _, o := range castOffers(g, 0, "Grizzly Bears") {
		via = append(via, o.Via)
	}
	if want := []string{"Hill Giant", "Typhoid Rats", "Karador, Ghost Chieftain"}; !slices.Equal(via, want) {
		t.Errorf("the permissions Grizzly Bears is offered through = %q, want %q", via, want)
	}
}

// TestReplacementEffectsOfResolutionsAreOfferedInTheOrderTheyWereCreated checks #277: player 0 casts Eerie Interference, then Shieldmate's Blessing at themselves, and is attacked by
// Hill Giant: of the two prevention effects they choose between (616.1e), the first offered is the one created first.
func TestReplacementEffectsOfResolutionsAreOfferedInTheOrderTheyWereCreated(t *testing.T) {
	t.Parallel()

	var asked []model.PlayerID
	var offered [][]string
	g := newThreePlayerGame(t, replacementChoices(&asked, &offered, func([]string) int { return 0 }))
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	mustPassToPlayer(t, g, 0)
	castEerieInterference(t, g, 0)
	mustPassToPlayer(t, g, 0)
	castShieldmatesBlessing(t, g, model.TargetPlayer(0))
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: giant, Defender: 0})
	mustPassUntil(t, g, 2, model.StepEndOfCombat)

	if want := [][]string{{eerieText, shieldText}}; !reflect.DeepEqual(offered, want) {
		t.Errorf("effects offered = %q, want %q", offered, want)
	}
}

// TestRule616_1_APlayersShieldsAreChosenForInTheOrderTheyApplyThem checks 616.1, 615.7: player 0 casts Shieldmate's Blessing at themselves, and Ancient Tomb's 2 damage
// leaves 1 of that shield, then casts it again. Grizzly Bears and Hill Giant attack them, and they order the two shields on each damage. With the older one first, they choose
// what it prevents, 1, then what the newer one does, 3. With the newer one first, they choose what it prevents, and the older one is left one damage, with nothing to choose.
func TestRule616_1_APlayersShieldsAreChosenForInTheOrderTheyApplyThem(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		first int // the shield applied first, of the two offered in the order they were created
		want  []int
	}{
		{name: "the_older_first", first: 0, want: []int{1, 3}},
		{name: "the_newer_first", first: 1, want: []int{3}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var asked []choices.Choice
			prevent := preventingDamage(&asked)
			g := newThreePlayerGame(t, picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
				if c.Purpose.Action == model.ActionApplyReplacement {
					return []int{tc.first}
				}
				chosen, _ := prevent.Choose(v, c)
				return chosen
			}})
			mustPassUntil(t, g, 1, model.StepPrecombatMain)
			bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
			giant := engine.PutOntoBattlefield(g, 1, "Hill Giant")
			tomb := engine.PutOntoBattlefield(g, 0, "Ancient Tomb")
			mustPassUntil(t, g, 2, model.StepPrecombatMain)
			mustPassToPlayer(t, g, 0)
			castShieldmatesBlessing(t, g, model.TargetPlayer(0))
			mustPassToPlayer(t, g, 0)
			mustTapForMana(t, g, 0, tomb)
			castShieldmatesBlessing(t, g, model.TargetPlayer(0))
			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 0}, model.Attack{Attacker: giant, Defender: 0})
			mustPassUntil(t, g, 2, model.StepEndOfCombat)

			var left []int
			for _, c := range asked {
				left = append(left, c.Least)
			}
			if !slices.Equal(left, tc.want) {
				t.Errorf("damage left of the shields chosen for, in order = %v, want %v", left, tc.want)
			}
		})
	}
}

// TestRule800_4m_AnEffectUntilTheEndOfTheNextTurnOfAPlayerWhoLeftEndsWhenThatTurnWouldHaveBegun checks 800.4m, 611.2a: an effect of player 1 gives a creature of player 0 flying
// until the end of player 1's next turn. Player 1 leaves: it lasts until their turn would have begun, between those of players 0 and 2.
func TestRule800_4m_AnEffectUntilTheEndOfTheNextTurnOfAPlayerWhoLeftEndsWhenThatTurnWouldHaveBegun(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.Create(g, bears, 1, model.UntilEndOfYourNextTurn, model.Continuous{Objects: model.TheseObjects{bears}, Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordFlying)}}})
	mustLose(t, g, 1)
	if !engine.HasKeyword(g, bears, model.KeywordFlying) {
		t.Fatal("Grizzly Bears doesn't have flying as player 1 leaves, want it until their turn would have begun")
	}
	mustPassUntil(t, g, 2, model.StepUpkeep)

	if engine.HasKeyword(g, bears, model.KeywordFlying) {
		t.Error("Grizzly Bears has flying on turn 2, want the effect ended as the turn of player 1 would have begun")
	}
}

// TestRule611_2c_HeroicInterventionOfAnotherPlayerCoversThePermanentsTheyControl checks 611.2c, 109.5: "you" in the effect of player 1's Heroic Intervention is player 1.
func TestRule611_2c_HeroicInterventionOfAnotherPlayerCoversThePermanentsTheyControl(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mine := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	theirs := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustPassToPlayer(t, g, 1)
	mustCastWithManaInPool(t, g, 1, "Heroic Intervention", model.ColorGreen, model.ColorColorless)
	resolveStack(t, g)

	if !engine.HasKeyword(g, theirs, model.KeywordHexproof) || engine.HasKeyword(g, mine, model.KeywordHexproof) {
		t.Errorf("hexproof: player 1's creature %t, player 0's %t, want true, false",
			engine.HasKeyword(g, theirs, model.KeywordHexproof), engine.HasKeyword(g, mine, model.KeywordHexproof))
	}
}

// TestRule611_2b_AForAsLongAsConditionIsReadForThePlayerOfTheEffect checks 611.2b, 109.5: an effect of player 1 lasts for as long as they control a creature, which player 0 doesn't.
func TestRule611_2b_AForAsLongAsConditionIsReadForThePlayerOfTheEffect(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mine := model.ForAsLongAs(func(v model.View) bool {
		return len(v.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()})) > 0
	})
	engine.Create(g, bears, 1, mine, model.Continuous{Objects: model.TheseObjects{bears}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}}})
	passAll(t, g)

	wantPower(t, g, bears, 3, 3, "player 1's Grizzly Bears once the game has settled")
}

// TestAnEffectModifiesNoCardInAGraveyard checks #277: an effect modifies the permanents and spells it names, not a card of them in a graveyard.
func TestAnEffectModifiesNoCardInAGraveyard(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutInGraveyard(g, 0, "Grizzly Bears")
	card := g.Graveyard(0)[0]
	engine.Create(g, card, 0, model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{card}, Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordFlying)}}})

	if engine.HasKeyword(g, card, model.KeywordFlying) {
		t.Error("Grizzly Bears in the graveyard has flying, want none")
	}
}

// TestRule800_4a_AnEffectThatGivesControlOfNothingOutlastsItsPlayer checks 800.4a: an effect of player 1 that would give them control of a creature that has left, and has creatures unable to block,
// doesn't end as they leave: it gives them control of no object.
func TestRule800_4a_AnEffectThatGivesControlOfNothingOutlastsItsPlayer(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	gone := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.ReturnToHand(g, gone)
	attacker := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	engine.PutOntoBattlefield(g, 2, "Hill Giant")
	engine.Create(g, attacker, 1, model.UntilEndOfTurn, model.Continuous{
		Objects: model.TheseObjects{gone}, Mods: []model.Mod{model.GainControl{}},
		Rules: []model.ScopedRulesMod{{Mod: model.CantBlock{}}},
	})
	mustLose(t, g, 1)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 2})
	passAll(t, g)

	if p, ok := engine.DeclaringPlayer(g); ok {
		t.Errorf("DeclaringPlayer() = %d, true, want nobody: creatures still can't block", p)
	}
}

// TestRule502_3_AnEffectThatHoldsPastOneUntapStepIsNotUsedUpByIt checks 502.3, 611.2a: "doesn't untap" that lasts, unlike one about the next untap step only, keeps a permanent of each
// of two players tapped through each of their controller's untap steps.
func TestRule502_3_AnEffectThatHoldsPastOneUntapStepIsNotUsedUpByIt(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mine := engine.PutOntoBattlefield(g, 0, "Chromatic Lantern")
	theirs := engine.PutOntoBattlefield(g, 1, "Chromatic Lantern")
	engine.Tap(g, mine)
	engine.Tap(g, theirs)
	engine.Create(g, mine, 0, model.UntilEndOfGame, model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects{mine, theirs}, Mod: model.DoesntUntap{}}}})
	mustPassUntil(t, g, 9, model.StepUpkeep)

	for _, id := range []model.ObjectID{mine, theirs} {
		if tapped, _ := g.IsTapped(id); !tapped {
			t.Errorf("IsTapped(Chromatic Lantern %d) = false after its controller's untap steps, want true", id)
		}
	}
}

// TestRule702_18a_EveryRuleThatGivesAPlayerAKeywordAppliesToThem checks 613.10, 702.11c, 702.18a: player 1 controls Leyline of Sanctity, which gives them hexproof, then True Believer,
// which gives them shroud: they have both, so they can't target themself.
func TestRule702_18a_EveryRuleThatGivesAPlayerAKeywordAppliesToThem(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Leyline of Sanctity")
	engine.PutOntoBattlefield(g, 1, "True Believer")

	if got := mustPlayerCandidates(t, g, 1); slices.Contains(got, 1) {
		t.Errorf("the players player 1's Hope Charm can target = %v, want player 1 left out", got)
	}
}

// TestRule701_15b_OnePlayerGoadsSeveralCreatures checks 701.15b, 603.2c: Grenzo, Havoc Raiser and a Grizzly Bears both deal combat damage to player 1, so Grenzo triggers twice,
// and goads the Hill Giant, then the Typhoid Rats.
func TestRule701_15b_OnePlayerGoadsSeveralCreatures(t *testing.T) {
	t.Parallel()

	var giant, rats model.ObjectID
	goaded := 0
	g := newThreePlayerGame(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		picked := indexes(c, []model.ObjectID{giant, rats}[min(goaded, 1)])
		if picked[0] < 0 {
			return nil
		}
		goaded++
		return picked
	}})
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	giant, rats = engine.PutOntoBattlefield(g, 1, "Hill Giant"), engine.PutOntoBattlefield(g, 1, "Typhoid Rats")
	grenzo, bears := engine.PutOntoBattlefield(g, 0, "Grenzo, Havoc Raiser"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustPassUntil(t, g, 4, model.StepPrecombatMain)

	mustAttackUnblocked(t, g, model.Attack{Attacker: grenzo, Defender: 1}, model.Attack{Attacker: bears, Defender: 1})
	mustDealCombatDamage(t, g)
	resolveStack(t, g)

	if !g.IsGoaded(giant) || !g.IsGoaded(rats) {
		t.Errorf("IsGoaded(Hill Giant), IsGoaded(Typhoid Rats) = %t, %t, want true, true", g.IsGoaded(giant), g.IsGoaded(rats))
	}
}

// TestRule701_15a_OnlyACreatureIsGoaded checks 701.15a: a spell that goads every permanent of player 1 goads the Grizzly Bears and not the Forest.
// The catalog's one card that goads, Grenzo, Havoc Raiser, targets a creature, so the spell is of the test's own.
func TestRule701_15a_OnlyACreatureIsGoaded(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears, forest := engine.PutOntoBattlefield(g, 1, "Grizzly Bears"), engine.PutOntoBattlefield(g, 1, "Forest")
	mustCastTestSpell(t, g, model.Do(func(ctx model.Ctx) { ctx.Goad(bears, forest) }))
	resolveStack(t, g)

	if !g.IsGoaded(bears) || g.IsGoaded(forest) {
		t.Errorf("IsGoaded(Grizzly Bears), IsGoaded(Forest) = %t, %t, want true, false", g.IsGoaded(bears), g.IsGoaded(forest))
	}
}

// TestCreateKeepsItsOwnCopyOfTheObjectsAndPlayersItIsGiven checks #277: what a card passes to Create isn't the effect's to keep, so changing it afterwards changes no effect.
func TestCreateKeepsItsOwnCopyOfTheObjectsAndPlayersItIsGiven(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.Tap(g, bears)
	these := model.TheseObjects{bears}
	engine.Create(g, bears, 0, model.UntilEndOfGame, model.Continuous{Rules: []model.ScopedRulesMod{{Scope: these, Mod: model.DoesntUntap{}}}})
	shield := model.PreventTheNext("shield", 3, model.RecipientPlayer(0))
	engine.Create(g, bears, 0, model.UntilEndOfGame, shield)
	these[0], shield.Replacements[0].Players[0] = 0, 1
	life := g.Life(0)
	mustTapForMana(t, g, 0, engine.PutOntoBattlefield(g, 0, "Ancient Tomb"))
	mustPassUntil(t, g, 5, model.StepUpkeep)

	if tapped, _ := g.IsTapped(bears); !tapped {
		t.Error("IsTapped(Grizzly Bears) = false after its controller's untap step, want true")
	}
	if got := g.Life(0); got != life {
		t.Errorf("Life(0) = %d, want %d: the shield is still around player 0", got, life)
	}
}
