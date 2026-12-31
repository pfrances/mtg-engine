package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func hasLifelink(t *testing.T, g *engine.Game, p model.PlayerID, name string) bool {
	t.Helper()

	return mustPermanentNamed(t, g, p, name).Keywords.Has(model.KeywordLifelink)
}

// TestIndelicateHealerGivesCreaturesLifelinkAsItEnters checks "Whenever this creature or another Klingon or Warrior you control enters,
// creatures you control gain lifelink until end of turn.": a creature of any type gains it, an opponent's doesn't.
func TestIndelicateHealerGivesCreaturesLifelinkAsItEnters(t *testing.T) {
	t.Parallel()

	s := spellStart("Indelicate Healer", []string{"Plains", "Plains", "Plains"}, engine.Permanent{Card: "Grizzly Bears"})
	s.Battlefield = append(s.Battlefield, opponents("Grizzly Bears")...)
	g := mustGameAt(t, s)

	mustCastFromHandAndResolve(t, g)

	for _, name := range []string{"Indelicate Healer", "Grizzly Bears"} {
		if !hasLifelink(t, g, 0, name) {
			t.Errorf("%s has no lifelink", name)
		}
	}
	if hasLifelink(t, g, 1, "Grizzly Bears") {
		t.Error("the opponent's Grizzly Bears has lifelink")
	}
	mustPassTo(t, g, 4, model.StepUpkeep)
	if hasLifelink(t, g, 0, "Grizzly Bears") {
		t.Error("Grizzly Bears has lifelink the next turn")
	}
}

// TestIndelicateHealerSeesAnotherKlingonOrWarriorYouControlEnter checks what else triggers it: a Klingon, a Warrior, but no other creature and none of an opponent's.
func TestIndelicateHealerSeesAnotherKlingonOrWarriorYouControlEnter(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		creature string
		lands    []string
		caster   model.PlayerID
		want     bool
	}{
		{creature: "Ferocious Colonist", lands: []string{"Mountain", "Mountain"}, want: true},
		{creature: "Professional Face-Breaker", lands: []string{"Mountain", "Mountain", "Mountain"}, want: true},
		{creature: "Grizzly Bears", lands: []string{"Forest", "Forest"}},
		{creature: "Ferocious Colonist", lands: []string{"Mountain", "Mountain"}, caster: 1},
	} {
		t.Run(tc.creature, func(t *testing.T) {
			t.Parallel()

			s := spellStart(tc.creature, nil, engine.Permanent{Card: "Indelicate Healer"})
			if tc.caster == 1 {
				s.Active = 1
				s.Players[0].Hand, s.Players[1].Hand = nil, []string{tc.creature}
			}
			for _, land := range tc.lands {
				s.Battlefield = append(s.Battlefield, engine.Permanent{Card: land, Owner: tc.caster, EnteredUnder: tc.caster})
			}
			g := mustGameAt(t, s)

			if err := g.CastSpell(tc.caster, g.Hand(tc.caster)[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell(%d, %s) returned unexpected error: %v", tc.caster, tc.creature, err)
			}
			mustResolveStack(t, g)

			if got := hasLifelink(t, g, 0, "Indelicate Healer"); got != tc.want {
				t.Errorf("Indelicate Healer has lifelink = %t, want %t", got, tc.want)
			}
		})
	}
}

// TestIndelicateHealerSeesItselfWhenItIsNoKlingon checks "this creature or another": The Borg Queen assimilates it, and it enters as a Borg and no Klingon or Warrior.
func TestIndelicateHealerSeesItselfWhenItIsNoKlingon(t *testing.T) {
	t.Parallel()

	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"The Borg Queen"}}, {Life: 20, Library: engine.NewLibrary("Island", "Indelicate Healer")}},
		Battlefield: []engine.Permanent{
			{Card: "Plains"}, {Card: "Island"}, {Card: "Swamp"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"}, {Card: "Plains"},
		},
	}
	g := mustGameAt(t, s)

	mustCastFromHandAndResolve(t, g)

	if !hasLifelink(t, g, 0, "The Borg Queen") {
		t.Error("The Borg Queen has no lifelink")
	}
}
