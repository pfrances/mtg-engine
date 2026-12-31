package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule120_4a_ExcessDamageIsWhatIsBeyondLethalDamage checks 120.4a: beyond what toughness leaves after the damage marked (120.6) to a creature, 1 with
// deathtouch (702.2c), and beyond its loyalty to a planeswalker. Player 0's creature deals 5 damage to a permanent of player 1, who is dealt the excess.
func TestRule120_4a_ExcessDamageIsWhatIsBeyondLethalDamage(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		source string
		target string
		marked int
		// counters are those the target has.
		counters model.Counters
		life     int
	}{
		{name: "creature", source: "Grizzly Bears", target: "Hill Giant", life: 18},
		{name: "damaged_creature", source: "Grizzly Bears", target: "Hill Giant", marked: 2, life: 16},
		{name: "deathtouch", source: "Typhoid Rats", target: "Hill Giant", life: 16},
		{name: "planeswalker", source: "Grizzly Bears", target: "Liliana, the Last Hope", counters: model.CountersOf(model.CounterKindLoyalty, 3), life: 18},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var source, target model.ObjectID
			strike := instant("Strike", model.Do(func(ctx model.Ctx) {
				ctx.DamageWithExcess(source, 5, target, model.RecipientPlayer(1))
			}))
			cfg, _ := testConfig(t, strike)
			permanent := engine.Permanent{Card: tc.target, Owner: 1, EnteredUnder: 1, Damage: tc.marked, Counters: tc.counters}
			g := mustStartAt(t, cfg, startAt(model.StepPrecombatMain, engine.Permanent{Card: tc.source}, permanent))
			source, target = g.Permanents(0)[0], g.Permanents(1)[0]

			mustCastWith(t, g, 0, "Strike", engine.CastChoices{})
			resolveStack(t, g)

			if got, _ := g.Player(1); got.Life != tc.life {
				t.Errorf("player 1's life = %d, want %d", got.Life, tc.life)
			}
		})
	}
}
