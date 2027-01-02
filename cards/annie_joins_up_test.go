package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestAnnieJoinsUpDealsFiveDamageAsItEnters: Annie Joins Up's enters ability deals 5 damage to a creature or planeswalker an opponent controls, and to none of yours.
func TestAnnieJoinsUpDealsFiveDamageAsItEnters(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Annie Joins Up"},
		append(opponents("Wall of Omens"), with(forests(2), "Mountain", "Plains", "Wall of Omens")...)...))

	mustCastFromHandAndResolve(t, g)

	if got := countNamed(g, 1, "Wall of Omens"); got != 0 {
		t.Errorf("player 1 has %d Wall of Omens, want 0 after 5 damage", got)
	}
	if got := countNamed(g, 0, "Wall of Omens"); got != 1 {
		t.Errorf("player 0 has %d Wall of Omens, want 1", got)
	}
}

// TestAnnieJoinsUpDealsItsDamageToACreatureOrAPlaneswalker checks the 5 of it on a creature that survives them, and "or planeswalker".
func TestAnnieJoinsUpDealsItsDamageToACreatureOrAPlaneswalker(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		theirs engine.Permanent
		left   func(o engine.Object) int
		want   int
	}{
		{
			name:   "a creature",
			theirs: engine.Permanent{Card: "Hill Giant", Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 3)},
			left:   func(o engine.Object) int { return o.Damage },
			want:   5,
		},
		{
			name:   "a planeswalker",
			theirs: engine.Permanent{Card: "Vraska, Betrayal's Sting", Counters: model.CountersOf(model.CounterKindLoyalty, 6)},
			left:   func(o engine.Object) int { return o.Counters.Of(model.CounterKindLoyalty) },
			want:   1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			tc.theirs.Owner, tc.theirs.EnteredUnder = 1, 1
			g := mustGameAt(t, mainPhase([]string{"Annie Joins Up"}, append(with(forests(2), "Mountain", "Plains"), tc.theirs)...))

			mustCastFromHandAndResolve(t, g)

			if got := tc.left(mustPermanentNamed(t, g, 1, tc.theirs.Card)); got != tc.want {
				t.Errorf("%s has %d, want %d", tc.theirs.Card, got, tc.want)
			}
		})
	}
}

// TestAnnieJoinsUpHasTheTriggeredAbilitiesOfYourLegendaryCreaturesTriggerAnAdditionalTime: Linvala, the Preserver gains 5 life as it enters for each time
// the ability triggers, and Inspiring Overseer, which is not legendary, 1.
func TestAnnieJoinsUpHasTheTriggeredAbilitiesOfYourLegendaryCreaturesTriggerAnAdditionalTime(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		annie []engine.Permanent
		cast  string
		want  int
	}{
		{"a legendary creature of yours", permanentsNamed("Annie Joins Up"), "Linvala, the Preserver", 30},
		{"a creature that is not legendary", permanentsNamed("Annie Joins Up"), "Inspiring Overseer", 21},
		{"the Annie Joins Up of another player", opponents("Annie Joins Up"), "Linvala, the Preserver", 25},
		{"no Annie Joins Up", nil, "Linvala, the Preserver", 25},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase([]string{tc.cast}, append(lands("Plains", 6), tc.annie...)...)
			s.Players[1].Life = 40
			g := mustGameAt(t, s)

			mustCastFromHandAndResolve(t, g)

			if got := lifeOfEach(g)[0]; got != tc.want {
				t.Errorf("Life(0) = %d, want %d", got, tc.want)
			}
		})
	}
}

// TestAnnieJoinsUpLeavingWithTheLegendaryCreatureStillHasItsAbilityTriggerAnAdditionalTime: Nevinyrral's Disk destroys both at once, and Atsushi, the Blazing Sky's
// dies ability looks back to when Annie Joins Up was there (603.10a); the opponent's Annie Joins Up leaving with it does nothing for it.
func TestAnnieJoinsUpLeavingWithTheLegendaryCreatureStillHasItsAbilityTriggerAnAdditionalTime(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		perms []engine.Permanent
		want  int
	}{
		{"yours", permanentsNamed("Nevinyrral's Disk", "Forest", "Annie Joins Up", "Atsushi, the Blazing Sky"), 2},
		{"an opponent's", append(permanentsNamed("Nevinyrral's Disk", "Forest", "Atsushi, the Blazing Sky"), opponents("Annie Joins Up")...), 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, mainPhase(nil, tc.perms...))

			mustActivate(t, g, "Nevinyrral's Disk", 1, engine.CastChoices{})
			passRound(g)

			if got := len(g.Stack()); got != tc.want {
				t.Errorf("len(Stack()) = %d %v, want %d", got, names(g, g.Stack()), tc.want)
			}
		})
	}
}
