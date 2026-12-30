package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// grenzoExiles returns a game in which player 0's Grenzo, Havoc Raiser has dealt combat damage to player 1 on turn 1, and its controller chose its second mode,
// which exiled the top card of player 1's library, the card of that name: player 0 has priority in their postcombat main phase, with no mana.
func grenzoExiles(t *testing.T, name string) *engine.Game {
	t.Helper()

	g := mustNewGameInMainPhaseWith(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionChooseMode {
			return []int{1}
		}
		return nil
	}})
	grenzo := engine.PutOntoBattlefield(g, 0, "Grenzo, Havoc Raiser")
	engine.PutOnTopOfLibrary(g, 1, name)
	mustAttackUnblocked(t, g, model.Attack{Attacker: grenzo, Defender: 1})
	mustDealCombatDamage(t, g)
	mustResolveStack(t, g)
	mustPassUntil(t, g, 1, model.StepPostcombatMain)
	priorityToPlayer0(t, g)
	return g
}

// TestRule609_4b_GrenzosExiledCardIsCastWithManaOfAnotherColor checks 609.4b, 601.3: the Grizzly Bears Grenzo, Havoc Raiser exiled may be cast this turn by its controller,
// spending mana as though it were mana of any color: a red mana and a colorless one pay its {1}{G}, whose cost is still {1}{G} (609.4b: the cost doesn't change).
func TestRule609_4b_GrenzosExiledCardIsCastWithManaOfAnotherColor(t *testing.T) {
	t.Parallel()

	g := grenzoExiles(t, "Grizzly Bears")
	exiled := castOffer{Way: spellcast.Way{From: model.ZoneExile}, Via: "Grenzo, Havoc Raiser", Cost: manaCost(1, G)}
	wantOffers(t, g, "Grizzly Bears", exiled)
	engine.AddMana(g, 0, R)
	engine.AddMana(g, 0, model.ColorColorless)
	exiled.Payable = true
	wantOffers(t, g, "Grizzly Bears", exiled) // {R}{C} pays {1}{G} (609.4b)
	mustCastID(t, g, 0, lastIn(g.Exile()), engine.CastChoices{})
	if got := g.Name(lastIn(g.Stack())); got != "Grizzly Bears" {
		t.Errorf("top of Stack() = %s, want Grizzly Bears", got)
	}
}

// TestRule609_4b_ManaOfAnyColorDoesntPayColorlessMana checks 609.4b, 107.4c: Grenzo, Havoc Raiser exiles Spatial Contortion, whose {C} only colorless mana pays:
// mana spent as though it were of any color is still colored, so a red and a green mana don't pay {1}{C}, and with a colorless one too they do.
func TestRule609_4b_ManaOfAnyColorDoesntPayColorlessMana(t *testing.T) {
	t.Parallel()

	g := grenzoExiles(t, "Spatial Contortion")
	engine.AddMana(g, 0, R)
	engine.AddMana(g, 0, G)
	exiled := castOffer{Way: spellcast.Way{From: model.ZoneExile}, Via: "Grenzo, Havoc Raiser", Cost: manaCost(1, model.ColorColorless)}
	wantOffers(t, g, "Spatial Contortion", exiled)
	engine.AddMana(g, 0, model.ColorColorless)
	exiled.Payable = true
	wantOffers(t, g, "Spatial Contortion", exiled)
}
