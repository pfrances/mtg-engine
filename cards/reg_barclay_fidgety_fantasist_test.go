package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRegBarclayCopiesAnotherCreatureAsAHastyIllusionForTheTurn checks "Whenever you draw your second card each turn, create a token that's a copy of another target
// creature you control, except it isn't legendary, it's an Illusion artifact in addition to its other types, and it has haste. Exile that token at the beginning of the
// next end step.": the exceptions are its copiable values (707.9a-b), so the legendary creature copied stays beside the token (704.5j).
func TestRegBarclayCopiesAnotherCreatureAsAHastyIllusionForTheTurn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Night's Whisper"}, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island")},
		},
		Battlefield: []engine.Permanent{
			{Card: "Swamp"}, {Card: "Swamp"},
			{Card: "Reg Barclay, Fidgety Fantasist"}, {Card: "Kurn, Son of Mogh"},
		},
	})
	mustCastFromHandAndResolve(t, g)

	permanents := g.Permanents(0)
	token, _ := g.Object(permanents[len(permanents)-1])
	kurn, _ := g.Object(permanents[len(permanents)-2])
	if !token.Token || token.Name != "Kurn, Son of Mogh" || kurn.Name != token.Name {
		t.Fatalf("Permanents(0) = %q, want Kurn and a token copy of it", names(g, permanents))
	}
	if token.Supertypes.Has(model.SupertypeLegendary) || !token.Types.Has(model.CardTypeArtifact) || !token.Types.Has(model.CardTypeCreature) ||
		!token.Subtypes.Has("Illusion") || !token.Subtypes.Has("Klingon") || !token.Keywords.Has(model.KeywordHaste) {
		t.Errorf("the token is %v %v %v %v, want a nonlegendary Illusion artifact creature with its own types and haste", token.Supertypes, token.Types, token.Subtypes, token.Keywords)
	}

	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)
	for _, id := range g.Permanents(0) {
		if o, _ := g.Object(id); o.Token {
			t.Errorf("Permanents(0) = %q at the end step, want the token exiled", names(g, g.Permanents(0)))
		}
	}
}
