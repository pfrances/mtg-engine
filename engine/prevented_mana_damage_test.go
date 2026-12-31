package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// TestRule615_7_AShieldLeavesItsPreventedDamageToTheValuesOfX checks 601.2g-h, 615.7: under Shieldmate's Blessing, the next 3 damage of Ancient Tomb
// is prevented, so it takes none of the life Toxic Deluge's X pays.
func TestRule615_7_AShieldLeavesItsPreventedDamageToTheValuesOfX(t *testing.T) {
	t.Parallel()

	g := mustShieldedStart(t, mustCatalog(t), []string{"Toxic Deluge"}, []string{"Swamp", "Ancient Tomb"})
	engine.SetLife(g, 0, 4)

	mustCastDelugeForAtMost(t, g, 4)
	if got := g.Life(0); got != 0 {
		t.Errorf("Life(0) = %d, want 0", got)
	}
}

// TestRule615_7_AShieldPreventsNoMoreThanItsAmountForAllTheManaAbilities checks 601.2g-h, 615.7: of the 4 damage of two Ancient Tombs, Shieldmate's Blessing
// prevents 3 in all, not 3 of each, so 1 is left to take of the life Toxic Deluge's X pays.
func TestRule615_7_AShieldPreventsNoMoreThanItsAmountForAllTheManaAbilities(t *testing.T) {
	t.Parallel()

	g := mustShieldedStart(t, mustCatalog(t, taxingEverySpell(2)), []string{"Toxic Deluge"}, []string{"Swamp", "Ancient Tomb", "Ancient Tomb"})
	engine.PutOntoBattlefield(g, 0, "Test Tax")
	engine.SetLife(g, 0, 4)

	mustCastDelugeForAtMost(t, g, 3)
	if got := g.Life(0); got != 0 {
		t.Errorf("Life(0) = %d, want 0", got)
	}
}

// TestRule615_7_TheShieldsAroundAPlayerPreventTheirAmountsTogether checks 601.2g-h, 615.7: two Shieldmate's Blessings prevent the 6 damage of three Ancient Tombs,
// so none of it takes of the life Toxic Deluge's X pays.
func TestRule615_7_TheShieldsAroundAPlayerPreventTheirAmountsTogether(t *testing.T) {
	t.Parallel()

	g := mustShieldedStart(t, mustCatalog(t, taxingEverySpell(4)), []string{"Toxic Deluge"}, []string{"Swamp", "Ancient Tomb", "Ancient Tomb", "Ancient Tomb"})
	mustShield(t, g)
	engine.PutOntoBattlefield(g, 0, "Test Tax")
	engine.SetLife(g, 0, 4)

	mustCastDelugeForAtMost(t, g, 4)
}

// TestRule615_12_AShieldLeavesAllTheDamageThatCantBePreventedToTheValuesOfX checks 615.12: after Stomp, Shieldmate's Blessing prevents none of Ancient Tomb's damage.
func TestRule615_12_AShieldLeavesAllTheDamageThatCantBePreventedToTheValuesOfX(t *testing.T) {
	t.Parallel()

	g := mustShieldedStart(t, mustCatalog(t, bonecrusherGiant()), []string{"Toxic Deluge"}, []string{"Swamp", "Ancient Tomb"})
	stomp := engine.CastChoices{Way: spellcast.Way{From: model.ZoneHand, Form: model.FormAdventure}, Targets: [][]model.Target{{model.TargetPlayer(1)}}}
	mustCastWith(t, g, 0, "Bonecrusher Giant", stomp, model.ColorRed, model.ColorRed)
	resolveStack(t, g)
	engine.SetLife(g, 0, 4)

	mustCastDelugeForAtMost(t, g, 2)
}

// TestRule615_7_DamageAShieldPreventsLeavesTheLifeAManaAbilitysCostPays checks 119.4, 601.2g-h, 615.7: under Shieldmate's Blessing at 2 life, a player pays
// {1}{G} with Ancient Tomb, whose 2 damage is prevented, and then Spire of Industry, which costs them 1 life.
func TestRule615_7_DamageAShieldPreventsLeavesTheLifeAManaAbilitysCostPays(t *testing.T) {
	t.Parallel()

	g := mustPerformStart(t, mustCatalog(t), activating("Ancient Tomb", "Spire of Industry"),
		[]string{"Grizzly Bears"}, []string{"Ancient Tomb", "Spire of Industry", porcelainLegionnaire}, nil)
	mustShield(t, g)
	engine.SetLife(g, 0, 2)

	mustPerform(t, g, mustListed(t, g, engine.ActionKindCast, inHand(t, g, 0, "Grizzly Bears")))

	if got := g.Life(0); got != 1 {
		t.Errorf("Life(0) = %d, want 1", got)
	}
}

// TestRule615_7_AManaAbilityWhoseDamageIsPreventedComesBeforeASacrifice checks 601.2g, 615.7: at 2 life under Shieldmate's Blessing, Ancient Tomb no longer
// takes the game, so it is offered before a Treasure, which is sacrificed for its mana.
func TestRule615_7_AManaAbilityWhoseDamageIsPreventedComesBeforeASacrifice(t *testing.T) {
	t.Parallel()

	g := mustShieldedStart(t, mustCatalog(t, model.TreasureToken()), []string{"Grizzly Bears"}, []string{"Ancient Tomb", "Forest"})
	treasure := engine.PutTokenOntoBattlefield(g, 0, treasureName)
	engine.SetLife(g, 0, 2)

	if err := g.CastSpell(0, inHand(t, g, 0, "Grizzly Bears"), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Grizzly Bears) returned unexpected error: %v", err)
	}

	if !slices.Contains(g.Permanents(0), treasure) {
		t.Errorf("Permanents(0) = %q, want the Treasure kept", names(g, g.Permanents(0)))
	}
}

// TestRule615_1_DamageAllOfWhichIsPreventedTakesNoneOfTheValuesOfX checks 601.2g-h, 615.1, 702.16e: Serra's Emissary with land chosen gives its controller
// protection from lands, so none of Ancient Tomb's damage is dealt to them.
func TestRule615_1_DamageAllOfWhichIsPreventedTakesNoneOfTheValuesOfX(t *testing.T) {
	t.Parallel()

	chooser := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionChooseCardType {
			return nil
		}
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Text == model.CardTypeLand.String() })}
	}}
	g := mustPerformStart(t, mustCatalog(t), chooser, []string{"Toxic Deluge"}, []string{"Swamp", "Ancient Tomb"}, nil)
	mustCastWith(t, g, 0, "Serra's Emissary", engine.CastChoices{}, slices.Repeat([]model.Color{model.ColorWhite}, 7)...)
	resolveStack(t, g)
	engine.SetLife(g, 0, 1)

	mustCastDelugeForAtMost(t, g, 1)
}

// taxingEverySpell returns the artifact "Test Tax", with which every spell costs that much more, so that its mana asks more lands.
func taxingEverySpell(generic int) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Test Tax", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostMore(generic, func(model.View, model.AnnouncedCasting) bool { return true })}}}}},
	})
}

// mustCastDelugeForAtMost checks that the values of X of Toxic Deluge in hand go from 0 to most, then casts it with most.
func mustCastDelugeForAtMost(t *testing.T, g *engine.Game, most int) {
	t.Helper()

	deluge := inHand(t, g, 0, "Toxic Deluge")
	var want []int
	for x := range most + 1 {
		want = append(want, x)
	}
	if got := g.CastOptions(0, deluge, engine.CastChoices{}).X; !slices.Equal(got, want) {
		t.Errorf("CastOptions(0, Toxic Deluge).X = %v, want %v", got, want)
	}
	if err := g.CastSpell(0, deluge, engine.CastChoices{X: most + 1}); !errors.Is(err, engine.ErrNotEnoughLife) {
		t.Errorf("CastSpell(0, Toxic Deluge, X=%d) error = %v, want %v", most+1, err, engine.ErrNotEnoughLife)
	}
	if err := g.CastSpell(0, deluge, engine.CastChoices{X: most}); err != nil {
		t.Fatalf("CastSpell(0, Toxic Deluge, X=%d) returned unexpected error: %v", most, err)
	}
}

// mustShieldedStart starts as [mustXStart] does, with Shieldmate's Blessing cast on player 0 and resolved.
func mustShieldedStart(t *testing.T, catalog *engine.Catalog, hand, mine []string) *engine.Game {
	t.Helper()

	g := mustXStart(t, catalog, hand, mine, nil)
	mustShield(t, g)
	return g
}

// mustShield has player 0 cast Shieldmate's Blessing on themself, and it resolves.
func mustShield(t *testing.T, g *engine.Game) {
	t.Helper()

	mustCastWith(t, g, 0, "Shieldmate's Blessing", engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(0)}}}, model.ColorWhite)
	resolveStack(t, g)
}
