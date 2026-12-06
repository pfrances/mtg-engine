package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const testTokenMaker = "Test Token Maker"

// tokenMaker is a test sorcery that creates the tokens, n of them at once, and records what it sees of them as it goes on.
func tokenMaker(token *model.OracleCard, n int, created *[]model.Object) *model.OracleCard {
	return model.Sorcery(model.CopiableValues{Name: testTokenMaker}, model.Do(func(ctx model.Ctx) {
		*created = nil // an act may be done again to be checked (Config.Verify)
		for _, id := range ctx.CreateTokens(token, n) {
			*created = append(*created, ctx.Object(id))
		}
	}))
}

func testToken(name string, replacements ...model.Replacement) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: name, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1, Replacements: replacements,
	})
}

// TestRule111_2_ATokenEntersTheBattlefieldUnderItsCreatorsControl checks 111.1, 111.2, 110.1: the tokens a spell creates are permanents on the battlefield,
// owned and controlled by the player who creates them, with the characteristics the effect defines (111.3).
func TestRule111_2_ATokenEntersTheBattlefieldUnderItsCreatorsControl(t *testing.T) {
	t.Parallel()

	var created []model.Object
	g := mustNewGameFrom(t, testConfig(t, tokenMaker(testToken("Test Token"), 2, &created)))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)

	mustCastWith(t, g, 0, testTokenMaker, engine.CastChoices{})
	passAll(g)

	if got, want := permanentNames(g, 0), []string{"Test Token", "Test Token"}; !slices.Equal(got, want) {
		t.Fatalf("Permanents(0) = %q, want %q", got, want)
	}
	if len(created) != 2 {
		t.Fatalf("tokens created = %d, want 2", len(created))
	}
	for _, o := range created {
		if !o.Token || o.Kind != model.ObjectKindPermanent || o.Zone != model.ZoneBattlefield || o.Owner != 0 || o.Controller != 0 || o.Power != 1 || o.Toughness != 1 || o.Tapped {
			t.Errorf("token = %+v, want an untapped 1/1 token permanent player 0 owns and controls", o)
		}
	}
}
