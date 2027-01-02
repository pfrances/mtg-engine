package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule702_16e_APlayersProtectionPreventsTheDamageOfSourcesWithTheQuality checks 702.16b, 702.16e and 702.16j: the protection is of the players it names from the
// sources with the quality, every source for "protection from everything".
func TestRule702_16e_APlayersProtectionPreventsTheDamageOfSourcesWithTheQuality(t *testing.T) {
	t.Parallel()

	creatures := model.PlayerProtectionFrom(model.You(), model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})
	everything := model.ProtectionFromEverything(model.You())
	view := board{objects: map[model.ObjectID]model.Object{2: {Types: model.NewTypeSet(model.CardTypeCreature)}, 3: {Types: model.NewTypeSet(model.CardTypeInstant)}}}
	for _, tt := range []struct {
		name   string
		effect model.Continuous
		source model.ObjectID
		to     model.Recipient
		want   bool
	}{
		{name: "from_a_creature", effect: creatures, source: 2, to: model.RecipientPlayer(0), want: true},
		{name: "from_an_instant", effect: creatures, source: 3, to: model.RecipientPlayer(0)},
		{name: "to_another_player", effect: creatures, source: 2, to: model.RecipientPlayer(1)},
		{name: "to_a_permanent", effect: creatures, source: 2, to: model.RecipientObject(4)},
		{name: "everything_from_an_instant", effect: everything, source: 3, to: model.RecipientPlayer(0), want: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			prevent, ok := tt.effect.Replacements[0].Effect.(model.Replacement[model.ProposedDamage])
			if !ok {
				t.Fatalf("replacement effect of %T, want one of damage", tt.effect.Replacements[0].Effect)
			}
			damage := model.ProposedDamage{Source: tt.source, To: tt.to, Amount: 3}
			got := prevent.Applies(view, damage)
			if got != tt.want {
				t.Errorf("Applies() = %t, want %t", got, tt.want)
			}
			if got && prevent.Modify(asking{}, damage).Amount != 0 {
				t.Error("Modify() leaves damage, want it all prevented")
			}
			if p, isPlayer := tt.to.Player(); isPlayer {
				protection, ok := tt.effect.Rules[0].Mod.(model.PlayerProtection)
				if !ok || protection.Protects(view, p, tt.source) != tt.want {
					t.Errorf("the rule protects player %d from object %d = %t, want %t", p, tt.source, !tt.want, tt.want)
				}
			}
		})
	}
}
