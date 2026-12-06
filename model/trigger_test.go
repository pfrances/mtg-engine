package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule113_2c_ATriggeredAbilityIsAParagraphOfItsOracleText checks 113.2c: a triggered ability's text is the paragraph of its face's Oracle text it names,
// copied from it with its modes (700.2), and a card is rejected whose ability names a paragraph that isn't there, or doesn't name one though the face has its Oracle text.
func TestRule113_2c_ATriggeredAbilityIsAParagraphOfItsOracleText(t *testing.T) {
	t.Parallel()

	const oracle = "Whenever you proliferate, draw a card." // Ezuri, Stalker of Spheres, second paragraph
	ability := model.Whenever(model.You().Proliferate(), model.Do(nothing))
	ezuri := func(oracle string, a model.TriggeredAbility) *model.OracleCard {
		return model.Permanent(model.CopiableValues{Name: "Ezuri, Stalker of Spheres", Types: model.NewTypeSet(model.CardTypeCreature), Oracle: oracle, Triggered: []model.TriggeredAbility{a}})
	}
	full := "When Ezuri enters, you may pay {3}. If you do, proliferate twice.\n" + oracle

	card := ezuri(full, ability.Paragraph(2))
	if err := card.Check(); err != nil {
		t.Fatalf("Check() = %v, want nil", err)
	}
	if got := card.Front().Triggered[0].String(); got != oracle {
		t.Errorf("String() = %q, want %q", got, oracle)
	}
	modal := "Whenever you cast a spell, choose up to one —\n• Return target spell you don't control to its owner's hand.\n• Return target nonland permanent to its owner's hand." // Hullbreaker Horror
	if got := ezuri("Flash\n"+modal, ability.Paragraph(2)).Front().Triggered[0].String(); got != modal {
		t.Errorf("String() = %q, want %q: the modes are of the paragraph above them (700.2)", got, modal)
	}
	tests := []struct {
		name string
		card *model.OracleCard
	}{
		{name: "beyond_the_text", card: ezuri(full, ability.Paragraph(3))},
		{name: "before_the_first", card: ezuri(full, ability.Paragraph(0))},
		{name: "without_oracle_text", card: ezuri("", ability.Paragraph(1))},
		{name: "not_said", card: ezuri(full, ability)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := tt.card.Check(); err == nil {
				t.Error("Check() = nil, want an error")
			}
		})
	}
}
