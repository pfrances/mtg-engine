package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// bestowed is the choice to cast a card bestowed (702.103a), at the target.
func bestowed(target model.ObjectID) engine.CastChoices {
	return engine.CastChoices{Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindBestow}, Targets: oneEach(model.TargetObject(target))}
}

// wantBestowedForm checks that the object is an enchantment, and either a Satyr creature or, bestowed, an Aura (702.103b), as the layers make it.
func wantBestowedForm(t *testing.T, g *engine.Game, id model.ObjectID, creature bool) {
	t.Helper()

	if got := engine.HasType(g, id, model.CardTypeCreature); got != creature {
		t.Errorf("HasType(%s, creature) = %t, want %t", g.Name(id), got, creature)
	}
	if got := engine.HasType(g, id, model.CardTypeEnchantment); !got {
		t.Errorf("HasType(%s, enchantment) = false, want true", g.Name(id))
	}
	if got := engine.HasSubtype(g, id, model.SubtypeAura); got == creature {
		t.Errorf("HasSubtype(%s, Aura) = %t, want %t", g.Name(id), got, !creature)
	}
	if got := engine.HasSubtype(g, id, "Satyr"); got != creature {
		t.Errorf("HasSubtype(%s, Satyr) = %t, want %t", g.Name(id), got, creature)
	}
}

// TestRule702_103a_BestowIsAnAlternativeCost checks 702.103a, 118.9: a card with bestow may be cast for its mana cost or bestowed, for its bestow cost.
func TestRule702_103a_BestowIsAnAlternativeCost(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutInHand(g, 0, "Nyxborn Rollicker")

	wantOffers(t, g, "Nyxborn Rollicker",
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(0, R)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, AlternativeCost: model.AlternativeCostKindBestow}, Cost: manaCost(1, R)},
	)
}

// TestRule702_103b_ABestowedSpellIsAnAuraThatEntersAttached checks 702.103b, 303.4a, 608.3c: cast bestowed, the spell is an Aura enchantment, not a creature,
// which must target a creature, and resolves into an Aura attached to it, whose "enchanted creature" gets +1/+1.
func TestRule702_103b_ABestowedSpellIsAnAuraThatEntersAttached(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	card := engine.PutInHand(g, 0, "Nyxborn Rollicker")[0]
	engine.AddMana(g, 0, R)
	engine.AddMana(g, 0, R)
	if err := g.CastSpell(0, card, engine.CastChoices{Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindBestow}}); !errors.Is(err, engine.ErrWrongNumberOfTargets) {
		t.Errorf("CastSpell(0, Nyxborn Rollicker bestowed) without a target = %v, want %v", err, engine.ErrWrongNumberOfTargets)
	}
	if err := g.CastSpell(0, card, bestowed(bears)); err != nil {
		t.Fatalf("CastSpell(0, Nyxborn Rollicker bestowed) returned unexpected error: %v", err)
	}
	spell := g.Stack()[0]
	wantBestowedForm(t, g, spell, false)

	mustResolveStack(t, g)
	aura := g.Permanents(0)[1]
	wantBestowedForm(t, g, aura, false)
	if got := g.AttachedTo(aura); got != bears {
		t.Errorf("AttachedTo(Nyxborn Rollicker) = %d, want Grizzly Bears (%d)", got, bears)
	}
	if p, tough := g.Power(bears), g.Toughness(bears); p != 3 || tough != 3 {
		t.Errorf("enchanted Grizzly Bears is %d/%d, want 3/3", p, tough)
	}
}

// TestRule702_103d_OnlyTheBestowedSpellIsEvaluated checks 702.103d, 601.2f: cast bestowed, the spell is evaluated as the Aura it would be:
// Thalia's tax on noncreature spells applies to it and not to the creature, and Garruk's Horde, which permits creature spells only, doesn't permit it.
func TestRule702_103d_OnlyTheBestowedSpellIsEvaluated(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Thalia, Guardian of Thraben")
	engine.PutInHand(g, 0, "Nyxborn Rollicker")
	wantOffers(t, g, "Nyxborn Rollicker",
		castOffer{Way: spellcast.Way{From: model.ZoneHand}, Cost: manaCost(0, R)},
		castOffer{Way: spellcast.Way{From: model.ZoneHand, AlternativeCost: model.AlternativeCostKindBestow}, Cost: manaCost(2, R)},
	)

	g = mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Garruk's Horde")
	engine.PutOnTopOfLibrary(g, 0, "Nyxborn Rollicker")
	wantOffers(t, g, "Nyxborn Rollicker", castOffer{Way: spellcast.Way{From: model.ZoneLibrary}, Via: "Garruk's Horde", Cost: manaCost(0, R)})
}

// TestRule702_103e_ABestowedSpellWithAnIllegalTargetResolvesAsACreature checks 702.103e, 608.3b: the bestowed spell whose target left ceases to be bestowed
// and resolves as an enchantment creature spell, rather than not resolving.
func TestRule702_103e_ABestowedSpellWithAnIllegalTargetResolvesAsACreature(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustCastWith(t, g, 0, "Nyxborn Rollicker", bestowed(bears), R, R)
	engine.ExilePermanent(g, bears)
	mustResolveStack(t, g)

	if got := names(g, g.Permanents(0)); !slices.Equal(got, []string{"Nyxborn Rollicker"}) {
		t.Fatalf("Permanents(0) = %v, want Nyxborn Rollicker", got)
	}
	rollicker := g.Permanents(0)[0]
	wantBestowedForm(t, g, rollicker, true)
	if p, tough := g.Power(rollicker), g.Toughness(rollicker); p != 1 || tough != 1 {
		t.Errorf("Nyxborn Rollicker is %d/%d, want 1/1", p, tough)
	}
}

// TestRule702_103f_ABestowedAuraUnattachedBecomesACreature checks 702.103f, 704.5m: once the enchanted creature leaves, the bestowed Aura becomes unattached
// and ceases to be bestowed, an enchantment creature that stays on the battlefield.
func TestRule702_103f_ABestowedAuraUnattachedBecomesACreature(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustCastWith(t, g, 0, "Nyxborn Rollicker", bestowed(bears), R, R)
	mustResolveStack(t, g)
	engine.ExilePermanent(g, bears)
	engine.PerformStateBasedActions(g)

	if got := names(g, g.Permanents(0)); !slices.Equal(got, []string{"Nyxborn Rollicker"}) {
		t.Fatalf("Permanents(0) = %v, want Nyxborn Rollicker", got)
	}
	rollicker := g.Permanents(0)[0]
	wantBestowedForm(t, g, rollicker, true)
	if got := g.AttachedTo(rollicker); got != 0 {
		t.Errorf("AttachedTo(Nyxborn Rollicker) = %d, want 0", got)
	}
	if p, tough := g.Power(rollicker), g.Toughness(rollicker); p != 1 || tough != 1 {
		t.Errorf("Nyxborn Rollicker is %d/%d, want 1/1", p, tough)
	}
}

// TestRule702_103b_TheTargetsOfTheBestowedWayAreListed checks 702.103b, 601.2c: a client lists the targets of the card cast bestowed, the creatures,
// which casting it as itself has none of, then casts it at one of them.
func TestRule702_103b_TheTargetsOfTheBestowedWayAreListed(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Island")
	card := engine.PutInHand(g, 0, "Nyxborn Rollicker")[0]
	engine.AddMana(g, 0, R)
	engine.AddMana(g, 0, R)

	if got := g.CastOptions(0, card, engine.CastChoices{}).Modes; len(got) != 1 || len(got[0].Targets) != 0 {
		t.Errorf("CastOptions(0, Nyxborn Rollicker, as itself).Modes = %+v, want one mode without targets", got)
	}
	way := spellcast.Way{AlternativeCost: model.AlternativeCostKindBestow}
	modes := g.CastOptions(0, card, engine.CastChoices{Way: way}).Modes
	if len(modes) != 1 || len(modes[0].Targets) != 1 || !slices.Equal(modes[0].Targets[0].Candidates, []model.Target{model.TargetObject(bears)}) {
		t.Fatalf("CastOptions(0, Nyxborn Rollicker, bestowed).Modes = %+v, want one target among the creatures only", modes)
	}
	choices := engine.CastChoices{Way: way, Targets: [][]model.Target{modes[0].Targets[0].Candidates[:1]}}
	if err := g.CastSpell(0, card, choices); err != nil {
		t.Fatalf("CastSpell(0, Nyxborn Rollicker bestowed) at the target listed returned unexpected error: %v", err)
	}
	if got := g.Targets(g.Stack()[0]); !slices.Equal(got, []model.Target{model.TargetObject(bears)}) {
		t.Errorf("Targets(Nyxborn Rollicker) = %v, want Grizzly Bears", got)
	}
}

// TestRule702_103f_AnUnbestowedPermanentStillHadItsBestowCostPaid checks 400.7d, 702.103e-f: the bestowed Aura remembers its bestow cost was paid,
// and so does the permanent once it ceases to be bestowed, attached or not: it stops being bestowed, but what was paid to cast it stays paid.
func TestRule702_103f_AnUnbestowedPermanentStillHadItsBestowCostPaid(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustCastWith(t, g, 0, "Nyxborn Rollicker", bestowed(bears), R, R)
	mustResolveStack(t, g)
	aura := g.Permanents(0)[1]
	wantAlternativeCost(t, g, aura, model.AlternativeCostKindBestow)
	engine.ExilePermanent(g, bears)
	engine.PerformStateBasedActions(g)
	wantBestowedForm(t, g, aura, true)
	wantAlternativeCost(t, g, aura, model.AlternativeCostKindBestow)

	g = mustNewGameInMainPhase(t)
	bears = engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustCastWith(t, g, 0, "Nyxborn Rollicker", bestowed(bears), R, R)
	engine.ExilePermanent(g, bears)
	mustResolveStack(t, g)
	creature := g.Permanents(0)[0]
	wantBestowedForm(t, g, creature, true)
	wantAlternativeCost(t, g, creature, model.AlternativeCostKindBestow)
}
