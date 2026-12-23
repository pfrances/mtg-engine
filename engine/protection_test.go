package engine_test

// Black Knight: "First strike, protection from white". Mother of Runes: "{T}: Target creature you control gains protection from the color of your choice until end of turn."

import (
	"errors"
	"strconv"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const (
	blackKnight   = "Black Knight"
	motherOfRunes = "Mother of Runes"
)

// protectionCards returns the cards this file plays with that are no fixtures.
func protectionCards() []*model.OracleCard {
	target := model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})
	return []*model.OracleCard{
		model.Instant(model.CopiableValues{
			Name:     "Swords to Plowshares",
			ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}},
			Types:    model.NewTypeSet(model.CardTypeInstant),
			Abilities: []model.Ability{model.SpellAbility{Effect: model.On(target, func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Exile(targets...)
			})}},
		}),
		model.Instant(model.CopiableValues{
			Name:     "Murder",
			ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlack: 2}},
			Types:    model.NewTypeSet(model.CardTypeInstant),
			Abilities: []model.Ability{model.SpellAbility{Effect: model.On(target, func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Destroy(targets...)
			})}},
		}),
		model.Permanent(model.CopiableValues{
			Name:     blackKnight,
			ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 2}},
			Types:    model.NewTypeSet(model.CardTypeCreature),
			Subtypes: model.ListOf("Human", "Knight"),
			Power:    2, Toughness: 2,
			Keywords:  model.NewKeywordSet(model.KeywordFirstStrike),
			Abilities: []model.Ability{model.ProtectionFrom(model.ObjectFilter{Colors: model.NewColors(model.ColorWhite)})},
		}),
		model.Permanent(model.CopiableValues{
			Name:     motherOfRunes,
			ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}},
			Types:    model.NewTypeSet(model.CardTypeCreature),
			Subtypes: model.ListOf("Human", "Cleric"),
			Power:    1, Toughness: 1,
			Abilities: []model.Ability{model.ActivatedAbility{
				Cost: model.Cost{Tap: true},
				Effect: model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}),
					func(ctx model.Ctx, targets []model.ObjectID) {
						color := ctx.ChooseColor(ctx.You(), model.Purpose{})
						ctx.Create(model.UntilEndOfTurn, model.Continuous{
							Objects: model.TheseObjects(targets),
							Mods:    []model.Mod{model.GrantAbility{Ability: model.ProtectionFrom(model.ObjectFilter{Colors: model.NewColors(color)})}},
						})
					}),
			}},
		}),
	}
}

// mustProtectionGame starts a game in player 0's main phase with the cards of this file, whose players choose with the chooser, nil being DefaultChooser.
func mustProtectionGame(t *testing.T, chooser engine.Chooser) *engine.Game {
	t.Helper()

	return mustStartAt(t, engine.Config{Catalog: mustCatalog(t, protectionCards()...), Chooser: chooser}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Library: []string{"Island", "Island"}}, {Life: 20, Library: []string{"Island", "Island"}}},
	})
}

// mustGiveProtection has Mother of Runes, which player p controls, give the creature protection from the color the game's chooser picks.
func mustGiveProtection(t *testing.T, g *engine.Game, p model.PlayerID, mother, to model.ObjectID) {
	t.Helper()

	if err := g.ActivateAbility(p, mother, 0, engine.CastChoices{Targets: oneEach(model.TargetObject(to))}); err != nil {
		t.Fatalf("ActivateAbility(%d, Mother of Runes) returned unexpected error: %v", p, err)
	}
	passAll(g)
}

// TestRule702_16b_AProtectedCreatureCantBeTargetedByASpellWithTheQuality checks 702.16b: Swords to Plowshares is white, so it can't target Black Knight,
// which has protection from white, whoever casts it; it can target Grizzly Bears.
func TestRule702_16b_AProtectedCreatureCantBeTargetedByASpellWithTheQuality(t *testing.T) {
	t.Parallel()

	for _, caster := range []model.PlayerID{0, 1} {
		t.Run(strconv.Itoa(int(caster)), func(t *testing.T) {
			t.Parallel()

			g := mustProtectionGame(t, nil)
			knight := engine.PutOntoBattlefield(g, 0, blackKnight)
			bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			if caster == 1 {
				g.PassPriority()
			}
			if !engine.HasKeyword(g, knight, model.KeywordProtection) {
				t.Errorf("HasKeyword(Black Knight, KeywordProtection) = false, want true (702.1)")
			}
			if canTarget(g, caster, "Swords to Plowshares", knight) {
				t.Errorf("Swords to Plowshares can target Black Knight, want protection from white to forbid it")
			}
			if !canTarget(g, caster, "Swords to Plowshares", bears) {
				t.Errorf("Swords to Plowshares can't target Grizzly Bears, want it to be able to")
			}
		})
	}
}

// TestRule702_16b_AProtectedCreatureCanBeTargetedByASpellWithoutTheQuality checks 702.16b: protection from white says nothing of a black spell.
func TestRule702_16b_AProtectedCreatureCanBeTargetedByASpellWithoutTheQuality(t *testing.T) {
	t.Parallel()

	g := mustProtectionGame(t, nil)
	knight := engine.PutOntoBattlefield(g, 0, blackKnight)

	if !canTarget(g, 0, "Murder", knight) {
		t.Errorf("Murder can't target Black Knight, want it to be able to: it isn't white")
	}
}

// TestRule702_16b_AbilitiesFromASourceWithTheQualityCantTarget checks 702.16b: Mother of Runes is white, so its ability can't target Black Knight,
// which its controller controls.
func TestRule702_16b_AbilitiesFromASourceWithTheQualityCantTarget(t *testing.T) {
	t.Parallel()

	g := mustProtectionGame(t, nil)
	knight := engine.PutOntoBattlefield(g, 0, blackKnight)
	mother := engine.PutOntoBattlefield(g, 0, motherOfRunes)

	err := g.ActivateAbility(0, mother, 0, engine.CastChoices{Targets: oneEach(model.TargetObject(knight))})

	if !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("ActivateAbility(0, Mother of Runes, Black Knight) error = %v, want %v", err, engine.ErrIllegalTarget)
	}
}

// TestRule702_16b_ATargetThatGainsProtectionIsIllegalAsTheSpellResolves checks 702.16b, 608.2b: player 1's Murder targets Grizzly Bears, and Mother of Runes
// gives it protection from black in response, so the spell doesn't resolve.
func TestRule702_16b_ATargetThatGainsProtectionIsIllegalAsTheSpellResolves(t *testing.T) {
	t.Parallel()

	g := mustProtectionGame(t, choosing(B))
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mother := engine.PutOntoBattlefield(g, 0, motherOfRunes)
	g.PassPriority()
	mustCastWith(t, g, 1, "Murder", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, B, B, B)
	g.PassPriority()
	mustGiveProtection(t, g, 0, mother, bears)
	resolveStack(t, g)

	if !controls(g, 0, bears) {
		t.Errorf("Grizzly Bears is gone, want Murder not to resolve: its target has protection from black")
	}
}
