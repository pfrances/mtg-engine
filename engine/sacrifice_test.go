package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestVraskasFallHasEachOpponentSacrificeACreatureOrPlaneswalkerAndPoisonsThem checks Vraska's Fall and 701.21a: each opponent sacrifices a creature or planeswalker they control,
// moving it to its owner's graveyard, and gets a poison counter; an opponent without one sacrifices nothing, and its caster sacrifices nothing.
func TestVraskasFallHasEachOpponentSacrificeACreatureOrPlaneswalkerAndPoisonsThem(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	mine := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 1, "Sol Ring")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	giant := engine.PutOntoBattlefield(g, 2, "Hill Giant")
	mustCastWithManaInPool(t, g, 0, "Vraska's Fall", model.ColorBlack, model.ColorBlack, model.ColorBlack)

	passAll(t, g)

	if !controls(g, 0, mine) {
		t.Errorf("Permanents(0) = %q, want its Grizzly Bears still there", permanentNames(g, 0))
	}
	if got, want := permanentNames(g, 1), []string{"Sol Ring"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(1) = %q, want %q: it sacrificed %s, its only creature", got, want, g.Name(bears))
	}
	if got, want := names(g, g.Graveyard(2)), []string{"Hill Giant"}; !slices.Equal(got, want) || controls(g, 2, giant) {
		t.Errorf("Graveyard(2) = %q, want %q", got, want)
	}
	for p, want := range []int{0, 1, 1, 1} {
		if got := g.PoisonCounters(model.PlayerID(p)); got != want {
			t.Errorf("PoisonCounters(%d) = %d, want %d", p, got, want)
		}
	}
}

// TestRule701_21a_DefaultChooserSacrificesTheOldestPermanent checks that DefaultChooser, for an opponent of Vraska's Fall's caster who controls two creatures,
// sacrifices the one that has been on the battlefield the longest.
func TestRule701_21a_DefaultChooserSacrificesTheOldestPermanent(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 1, "Hill Giant")
	mustCastWithManaInPool(t, g, 0, "Vraska's Fall", model.ColorBlack, model.ColorBlack, model.ColorBlack)

	passAll(t, g)

	if got, want := permanentNames(g, 1), []string{"Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(1) = %q, want %q: Grizzly Bears entered first", got, want)
	}
}

// sacrificeTwoDef returns the definition of an instant, outside the catalog, reading "Each opponent sacrifices two creatures of their choice".
func sacrificeTwoDef() *model.OracleCard {
	return model.Instant(model.CopiableValues{Name: "Test Edict",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.SacrificeChosen(2, model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}, ctx.Opponents()...)
			})},
		},
	})
}

// TestRule701_21a_PlayerChoosesWhatTheySacrifice checks 701.21a: a player told to sacrifice some permanents chooses them among those they control, as many as the effect says;
// a choice of too few, or of one twice, isn't one, and [engine.DefaultChooser] chooses.
func TestRule701_21a_PlayerChoosesWhatTheySacrifice(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		chosen []int
		left   string
	}{
		"legal": {[]int{2, 0}, "Hill Giant"}, "too_few": {[]int{2}, "Giant Spider"}, "twice": {[]int{2, 2}, "Giant Spider"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var purpose model.Action
			g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
				purpose = c.Purpose.Action
				return test.chosen
			}})
			engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			for _, name := range []string{"Grizzly Bears", "Hill Giant", "Giant Spider"} {
				engine.PutOntoBattlefield(g, 1, name)
			}

			mustCastDef(t, g, sacrificeTwoDef())

			if got, want := permanentNames(g, 1), []string{test.left}; !slices.Equal(got, want) {
				t.Errorf("Permanents(1) = %q, want %q", got, want)
			}
			if purpose != model.ActionSacrifice {
				t.Errorf("purpose of the choice = %v, want %v", purpose, model.ActionSacrifice)
			}
		})
	}
}

// TestRule101_4_SacrificeChoicesInAPNAPOrderThenAllAtOnce checks 101.4, 701.21a: Vraska's Fall, cast by player 2 on player 0's turn, has its opponents
// choose what they sacrifice in APNAP order, starting with the active player, player 0, then players 1 and 3; nothing is sacrificed until all have chosen.
func TestRule101_4_SacrificeChoicesInAPNAPOrderThenAllAtOnce(t *testing.T) {
	t.Parallel()

	var players []model.PlayerID
	var permanents []int
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		players = append(players, c.Player)
		count := 0
		for q := range model.PlayerID(v.PlayerCount()) {
			count += len(v.Permanents(q))
		}
		permanents = append(permanents, count)
		return []int{0}
	}})
	for _, p := range []model.PlayerID{0, 1, 3} {
		engine.PutOntoBattlefield(g, p, "Grizzly Bears")
		engine.PutOntoBattlefield(g, p, "Hill Giant")
	}
	mustPass(t, g, 0) // player 0
	mustPass(t, g, 1) // player 1
	mustCastWithManaInPool(t, g, 2, "Vraska's Fall", model.ColorBlack, model.ColorBlack, model.ColorBlack)

	passAll(t, g)

	if want := []model.PlayerID{0, 1, 3}; !slices.Equal(players, want) {
		t.Errorf("players choosing what they sacrifice = %v, want %v", players, want)
	}
	if want := []int{6, 6, 6}; !slices.Equal(permanents, want) {
		t.Errorf("permanents on the battlefield at each choice = %v, want %v: none is sacrificed before all have chosen", permanents, want)
	}
	for _, p := range []model.PlayerID{0, 1, 3} {
		if got, want := permanentNames(g, p), []string{"Hill Giant"}; !slices.Equal(got, want) {
			t.Errorf("Permanents(%d) = %q, want %q", p, got, want)
		}
	}
}

// TestRule701_21a_ASacrificedPermanentGoesWhereItReallyGoes checks 701.21a, 614.1a, 700.4: a sacrificed Luminous Phantom is exiled instead of put into the graveyard,
// and what the sacrifice returns says so: it went to exile, and didn't die.
func TestRule701_21a_ASacrificedPermanentGoesWhereItReallyGoes(t *testing.T) {
	t.Parallel()

	var sacrificed []model.LeftZone
	edict := instant("Test Edict", model.Do(func(ctx model.Ctx) {
		sacrificed = ctx.SacrificeChosen(1, model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}, ctx.You())
	}))
	g := mustNewMainPhaseWith(t, nil, edict)
	mustDisturbVeteran(t, g)
	mustResolveStack(t, g)
	phantom := lastIn(g.Permanents(0))

	mustCastWith(t, g, 0, "Test Edict", engine.CastChoices{})
	mustResolveStack(t, g)

	if len(sacrificed) != 1 {
		t.Fatalf("sacrificed = %+v, want one permanent", sacrificed)
	}
	got := sacrificed[0]
	if got.Object != phantom || got.From != model.ZoneBattlefield || got.To != model.ZoneExile {
		t.Errorf("sacrificed = %+v, want %d from the battlefield to exile", got, phantom)
	}
	if got.Dies() {
		t.Error("sacrificed[0].Dies() = true, want false: it was exiled")
	}
	if exiled := lastIn(g.Exile()); got.Became != exiled {
		t.Errorf("sacrificed[0].Became = %d, want the card in exile, %d", got.Became, exiled)
	}
}

// TestASacrificeIsAskedAboutTheAbilityThatResolves checks that the choice of what to sacrifice names the ability that resolves ([choices.Choice.Object]),
// not the permanent whose ability it is (#277).
func TestASacrificeIsAskedAboutTheAbilityThatResolves(t *testing.T) {
	t.Parallel()

	var asked []model.ObjectID
	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionSacrifice {
			asked = append(asked, c.Object)
		}
		return nil
	}})
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Hill Giant")
	altar := mustCastDef(t, g, model.Permanent(model.CopiableValues{
		Name: "Test Altar", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: model.Do(func(ctx model.Ctx) {
				ctx.SacrificeChosen(1, model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}, ctx.You())
			})},
		},
	}))
	if err := g.ActivateAbility(0, altar, 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Test Altar, 0) returned unexpected error: %v", err)
	}
	ability := lastIn(g.Stack())

	passAll(t, g)

	if want := []model.ObjectID{ability}; !slices.Equal(asked, want) {
		t.Errorf("objects of the choices to sacrifice = %v, want %v, the ability of Test Altar, %d", asked, want, altar)
	}
}

// TestRule603_10a_AnAbilityThatTriggersOnASacrificeSeesItsOwnSourceSacrificed checks 603.10a and 603.2c: Mayhem Devil, sacrificed at once with another creature,
// triggers for each of the two.
func TestRule603_10a_AnAbilityThatTriggersOnASacrificeSeesItsOwnSourceSacrificed(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutCardOntoBattlefield(g, 0, mayhemDevil())
	engine.PutOntoBattlefield(g, 0, "Relentless Drednok")
	spell := engine.PutCardInHand(g, 0, barterInBlood())
	for _, c := range []model.Color{model.ColorBlack, model.ColorBlack, model.ColorColorless, model.ColorColorless} {
		engine.AddMana(g, 0, c)
	}
	if err := g.CastSpell(0, spell, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Barter in Blood) returned unexpected error: %v", err)
	}
	passAll(t, g)

	if got := len(g.Stack()); got != 2 {
		t.Errorf("the stack holds %d abilities, want Mayhem Devil's triggered twice", got)
	}
}

// TestRule701_21a_APermanentIsSacrificedByItsControllerWhoeverOwnsIt checks 701.21a and 603.10a: of the three creatures sacrificed at once, Juri's controller sacrifices two, itself and
// one another player owns: Juri triggers for each, and as it dies.
func TestRule701_21a_APermanentIsSacrificedByItsControllerWhoeverOwnsIt(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, juriMasterOfTheRevue(), barterInBlood())}, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Juri, Master of the Revue"}, engine.Permanent{Card: "Relentless Drednok", Owner: 1},
		engine.Permanent{Card: "Relentless Drednok", Owner: 1, EnteredUnder: 1}))
	spell := engine.PutInHand(g, 0, "Barter in Blood")[0]
	for _, c := range []model.Color{model.ColorBlack, model.ColorBlack, model.ColorColorless, model.ColorColorless} {
		engine.AddMana(g, 0, c)
	}
	if err := g.CastSpell(0, spell, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Barter in Blood) returned unexpected error: %v", err)
	}
	passAll(t, g)

	if got := len(g.Stack()); got != 3 {
		t.Errorf("the stack holds %d abilities, want one for each creature its controller sacrificed and one as Juri dies", got)
	}
}

// TestRule603_10a_AnAbilityThatTriggersOnASacrificeReadsThePermanentAsItWasOnTheBattlefield checks 603.10a: Thraximundar triggers for itself and for Short Sword,
// a creature under March of the Machines on the battlefield and no longer one in the graveyard.
func TestRule603_10a_AnAbilityThatTriggersOnASacrificeReadsThePermanentAsItWasOnTheBattlefield(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, thraximundar(), marchOfTheMachines(), shortSword(), barterInBlood())}, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Thraximundar"}, engine.Permanent{Card: "March of the Machines"}, engine.Permanent{Card: "Short Sword"}))
	spell := engine.PutInHand(g, 0, "Barter in Blood")[0]
	for _, c := range []model.Color{model.ColorBlack, model.ColorBlack, model.ColorColorless, model.ColorColorless} {
		engine.AddMana(g, 0, c)
	}
	if err := g.CastSpell(0, spell, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Barter in Blood) returned unexpected error: %v", err)
	}
	passAll(t, g)

	if got := len(g.Stack()); got != 2 {
		t.Errorf("the stack holds %d abilities, want Thraximundar's triggered twice", got)
	}
}

// TestRule701_21a_DestroyingAPermanentIsNoSacrifice checks 701.21a and 701.8a: Mayhem Devil doesn't trigger on a creature destroyed.
func TestRule701_21a_DestroyingAPermanentIsNoSacrifice(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutCardOntoBattlefield(g, 0, mayhemDevil())
	drednok := engine.PutOntoBattlefield(g, 0, "Relentless Drednok")
	spell := engine.PutCardInHand(g, 0, murder())
	for _, c := range []model.Color{model.ColorBlack, model.ColorBlack, model.ColorColorless} {
		engine.AddMana(g, 0, c)
	}
	if err := g.CastSpell(0, spell, engine.CastChoices{Targets: oneEach(model.TargetObject(drednok))}); err != nil {
		t.Fatalf("CastSpell(0, Murder) returned unexpected error: %v", err)
	}
	passAll(t, g)

	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %v after a creature was destroyed, want nothing", got)
	}
}

// mayhemDevil is Mayhem Devil: "Whenever a player sacrifices a permanent, Mayhem Devil deals 1 damage to any target.".
func mayhemDevil() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Mayhem Devil", ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlack: 1, model.ColorRed: 1}},
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Devil"), Power: 3, Toughness: 3,
		Abilities: []model.Ability{model.Whenever(model.Sacrifices(model.APlayer(), model.A(model.ObjectFilter{})),
			model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) { ctx.Damage(ctx.Source(), 1, targets...) }))},
	})
}

// barterInBlood is Barter in Blood: "Each player sacrifices two creatures of their choice.".
func barterInBlood() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name: "Barter in Blood", ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlack: 2}},
		Types: model.NewTypeSet(model.CardTypeSorcery),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			ctx.SacrificeChosen(2, model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}, ctx.Players()...)
		})}},
	})
}

// juriMasterOfTheRevue is Juri, Master of the Revue: "Whenever you sacrifice a permanent, put a +1/+1 counter on Juri." and "When Juri dies, it deals damage equal
// to its power to any target.".
func juriMasterOfTheRevue() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Juri, Master of the Revue", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1, model.ColorRed: 1}},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Human", "Shaman"),
		Power: 1, Toughness: 1,
		Abilities: []model.Ability{
			model.Whenever(model.Sacrifices(model.You(), model.A(model.ObjectFilter{})), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
			})),
			model.Whenever(model.Dies(model.This()), model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) {
				ctx.Damage(ctx.Source(), ctx.Object(ctx.Source()).Power, targets...)
			})),
		},
	})
}

// thraximundar is Thraximundar: "Haste", "Whenever Thraximundar attacks, defending player sacrifices a creature of their choice." and "Whenever a player sacrifices
// a creature, you may put a +1/+1 counter on Thraximundar.".
func thraximundar() *model.OracleCard {
	creature := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	return model.Permanent(model.CopiableValues{
		Name: "Thraximundar", ManaCost: model.ManaCost{Generic: 4, Symbols: model.Mana{model.ColorBlue: 1, model.ColorBlack: 1, model.ColorRed: 1}},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Zombie", "Assassin"),
		Power: 6, Toughness: 6, Keywords: model.NewKeywordSet(model.KeywordHaste),
		Abilities: []model.Ability{
			model.WheneverThat(model.Attacks(model.This()), model.DoThat(func(ctx model.Ctx, attacks model.List[model.AttackerDeclared]) {
				attack, _ := attacks.First()
				ctx.SacrificeChosen(1, creature, attack.Defending)
			})),
			model.Whenever(model.Sacrifices(model.APlayer(), model.A(creature)), model.Do(func(ctx model.Ctx) {
				if ctx.May(ctx.You(), model.Purpose{Action: model.ActionPutCounters, Counter: model.CounterKindPlusOnePlusOne}) {
					ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
				}
			})),
		},
	})
}

// murder is Murder: "Destroy target creature.".
func murder() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Murder", ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlack: 2}},
		Types: model.NewTypeSet(model.CardTypeInstant),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}),
			func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })}},
	})
}
