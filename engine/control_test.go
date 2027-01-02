package engine_test

// Continuous effects can change the controller of a permanent (613.1b); the owner never changes (108.3).

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// gainControlWithCharm has player p cast Archmage's Charm for its third mode, "Gain control of target nonland permanent with mana value 1 or less".
func gainControlWithCharm(t *testing.T, g *engine.Game, p model.PlayerID, target model.ObjectID) {
	t.Helper()

	blue := model.ColorBlue
	mustCastWith(t, g, p, "Archmage's Charm", engine.CastChoices{Modes: []int{2}, Targets: oneEach(model.TargetObject(target))}, blue, blue, blue)
}

// TestRule613_1b_ArchmagesCharmGainsControlOfANonlandPermanentWithManaValueOneOrLess checks 613.1b, 115.1: the mode targets a nonland permanent with mana value 1 or less,
// and its resolution gives its caster control of it, which lasts (611.2a).
func TestRule613_1b_ArchmagesCharmGainsControlOfANonlandPermanentWithManaValueOneOrLess(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	ring := engine.PutOntoBattlefield(g, 1, "Sol Ring")
	engine.PutOntoBattlefield(g, 1, "Arcane Signet")
	engine.PutOntoBattlefield(g, 1, "Island")
	charm := engine.PutInHand(g, 0, "Archmage's Charm")[0]

	// With nothing on the stack, the first mode, which counters a spell, has no target.
	if modes := g.CastOptions(0, charm, engine.CastChoices{}).Modes; len(modes) != 2 || modes[1].Mode != 2 || !slices.Equal(modes[1].Targets[0].Candidates, []model.Target{model.TargetObject(ring)}) {
		t.Errorf("modes that can be chosen = %+v, want the third, whose only target is Sol Ring", modes)
	}
	gainControlWithCharm(t, g, 0, ring)
	passAll(t, g)

	if !controls(g, 0, ring) || controls(g, 1, ring) {
		t.Errorf("Permanents(0) = %q, Permanents(1) = %q, want Sol Ring player 0's", permanentNames(g, 0), permanentNames(g, 1))
	}
	if got, ok := g.Controller(ring); !ok || got != 0 {
		t.Errorf("Controller(Sol Ring) = %d, %v, want 0, true", got, ok)
	}
	mustPassUntil(t, g, 2, model.StepPrecombatMain)
	if !controls(g, 0, ring) {
		t.Errorf("Permanents(0) = %q, want Sol Ring still theirs on the next turn: its effect has no duration", permanentNames(g, 0))
	}
}

// TestRule613_7_ControlEffectsApplyInTimestampOrder checks 613.7: of two effects that give control of a permanent, the one that began later decides who controls it.
func TestRule613_7_ControlEffectsApplyInTimestampOrder(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	ring := engine.PutOntoBattlefield(g, 2, "Sol Ring")
	gainControlWithCharm(t, g, 0, ring) // resolves second
	mustPass(t, g, 0)
	gainControlWithCharm(t, g, 1, ring) // resolves first
	passAll(t, g)
	if !controls(g, 1, ring) {
		t.Fatalf("after the first Archmage's Charm resolves, Permanents(1) = %q, want Sol Ring", permanentNames(g, 1))
	}
	passAll(t, g)
	if !controls(g, 0, ring) || controls(g, 1, ring) {
		t.Errorf("after the second Archmage's Charm resolves, Permanents(0) = %q, Permanents(1) = %q, want Sol Ring player 0's", permanentNames(g, 0), permanentNames(g, 1))
	}
}

// TestRule302_6_ACreatureThatChangesControllerCantAttackUntilItsNewControllersNextTurn checks 302.6, 508.1a: a creature whose control changed hasn't been under
// its new controller's control since their most recent turn began, so it can't attack that turn, and can on their next one.
func TestRule302_6_ACreatureThatChangesControllerCantAttackUntilItsNewControllersNextTurn(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	rats := engine.PutOntoBattlefield(g, 1, "Typhoid Rats")
	gainControlWithCharm(t, g, 0, rats)
	passAll(t, g)
	mustReachDeclareAttackers(t, g)
	if p, ok := engine.DeclaringPlayer(g); ok {
		t.Fatalf("DeclaringPlayer() = %d, true, want none: no creature can attack, the one just gained is summoning sick", p)
	}
	mustPassUntil(t, g, 5, model.StepPrecombatMain)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: rats, Defender: 1})
}

// TestRule302_6_APermanentThatIsntACreatureTapsForManaAtOnceUnderItsNewController checks 302.6, 605.3b: the rule is about creatures, so Sol Ring taps for mana as soon as
// its new controller has it, and its mana goes to their pool.
func TestRule302_6_APermanentThatIsntACreatureTapsForManaAtOnceUnderItsNewController(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	ring := engine.PutOntoBattlefield(g, 1, "Sol Ring")
	gainControlWithCharm(t, g, 0, ring)
	passAll(t, g)

	mustTapForMana(t, g, 0, ring)
	if got := g.ManaInPool(0, model.ColorColorless); got != 2 {
		t.Errorf("colorless mana in player 0's pool = %d, want 2", got)
	}
	if got := g.ManaInPool(1, model.ColorColorless); got != 0 {
		t.Errorf("colorless mana in player 1's pool = %d, want 0", got)
	}
}

// TestRule400_3_APermanentAnotherPlayerControlsGoesToItsOwnersGraveyard checks 108.3, 400.3: control doesn't change who owns a permanent, so a creature destroyed under its thief's
// control goes to its owner's graveyard.
func TestRule400_3_APermanentAnotherPlayerControlsGoesToItsOwnersGraveyard(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	rats := engine.PutOntoBattlefield(g, 1, "Typhoid Rats")
	gainControlWithCharm(t, g, 0, rats)
	passAll(t, g)
	if !controls(g, 0, rats) {
		t.Fatalf("Permanents(0) = %q, want Typhoid Rats stolen", permanentNames(g, 0))
	}
	mustCastWith(t, g, 0, "Heartless Act", engine.CastChoices{Modes: []int{0}, Targets: oneEach(model.TargetObject(rats))}, model.ColorBlack, model.ColorBlack)
	passAll(t, g)

	if got := names(g, g.Graveyard(1)); !slices.Equal(got, []string{"Typhoid Rats"}) {
		t.Errorf("Graveyard(1) = %q, want Typhoid Rats, its owner's", got)
	}
	if got := names(g, g.Graveyard(0)); slices.Contains(got, "Typhoid Rats") {
		t.Errorf("Graveyard(0) = %q, want no Typhoid Rats", got)
	}
}

// TestRule506_4_AnAttackerThatChangesControllerIsRemovedFromCombat checks 506.4: a permanent that changes controllers is removed from combat, so the attacking
// creature a player gains control of deals no combat damage.
func TestRule506_4_AnAttackerThatChangesControllerIsRemovedFromCombat(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	rats := engine.PutOntoBattlefield(g, 0, "Typhoid Rats")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: rats, Defender: 1})
	mustPass(t, g, 0)
	gainControlWithCharm(t, g, 1, rats)
	passAll(t, g)
	if !controls(g, 1, rats) {
		t.Fatalf("Permanents(1) = %q, want Typhoid Rats stolen", permanentNames(g, 1))
	}
	mustPassUntil(t, g, 1, model.StepEndOfCombat)

	if got := g.Life(1); got != 40 {
		t.Errorf("Life(1) = %d, want 40: Typhoid Rats left combat and dealt no combat damage", got)
	}
}

// TestRule506_4_ABlockerThatChangesControllerIsRemovedFromCombat checks 506.4, 509.1h: a blocking creature that changes controllers is removed from combat, so it
// deals no combat damage, and the creature it blocked remains blocked and deals none either.
func TestRule506_4_ABlockerThatChangesControllerIsRemovedFromCombat(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	rats := engine.PutOntoBattlefield(g, 1, "Typhoid Rats")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: rats, Attacker: bears})
	gainControlWithCharm(t, g, 0, rats)
	passAll(t, g)
	if !controls(g, 0, rats) {
		t.Fatalf("Permanents(0) = %q, want Typhoid Rats stolen", permanentNames(g, 0))
	}
	mustPassUntil(t, g, 1, model.StepEndOfCombat)

	if !controls(g, 0, bears) {
		t.Errorf("Permanents(0) = %q, want Grizzly Bears alive: Typhoid Rats left combat, so its deathtouch damage was never dealt", permanentNames(g, 0))
	}
	if got := g.Life(1); got != 40 {
		t.Errorf("Life(1) = %d, want 40: Grizzly Bears stays blocked", got)
	}
}

// TestRule800_4a_ControlEffectsGivingControlToAPlayerWhoLeftEnd checks 800.4a: when a player leaves the game, the continuous effects that give them control of
// objects end, so the Sol Ring they stole goes back to its owner instead of being exiled with the permanents they control.
func TestRule800_4a_ControlEffectsGivingControlToAPlayerWhoLeftEnd(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	ring := engine.PutOntoBattlefield(g, 1, "Sol Ring")
	gainControlWithCharm(t, g, 0, ring)
	passAll(t, g)
	if !controls(g, 0, ring) {
		t.Fatalf("Permanents(0) = %q, want Sol Ring stolen", permanentNames(g, 0))
	}
	engine.SetLife(g, 0, 0)
	mustPass(t, g, 0) // player 0 loses as state-based actions are checked

	if !g.HasLost(0) {
		t.Fatalf("HasLost(0) at 0 life = false, want true")
	}
	if !controls(g, 1, ring) {
		t.Errorf("Permanents(1) = %q, want Sol Ring back with its owner", permanentNames(g, 1))
	}
}

// TestRule115_1_ArchmagesCharmCantTargetAPermanentWithManaValueTwoOrAnyLand checks 115.1, 601.2c: the third mode targets a nonland permanent with mana value 1 or less,
// so it can't be cast at a Grizzly Bears, whose mana value is 2, or at a land, even an artifact one.
func TestRule115_1_ArchmagesCharmCantTargetAPermanentWithManaValueTwoOrAnyLand(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"Grizzly Bears", "Seat of the Synod"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			target := engine.PutOntoBattlefield(g, 1, name)
			charm := engine.PutInHand(g, 0, "Archmage's Charm")[0]
			for range 3 {
				engine.AddMana(g, 0, model.ColorBlue)
			}
			choices := engine.CastChoices{Modes: []int{2}, Targets: oneEach(model.TargetObject(target))}
			if err := g.CastSpell(0, charm, choices); err == nil {
				t.Errorf("CastSpell(0, Archmage's Charm, %+v) = nil, want an error: %s isn't a legal target", choices, name)
			}
		})
	}
}

// TestRule608_2b_ArchmagesCharmDoesNothingOnceItsTargetIsIllegal checks 608.2b: the spell's only target is gone as it resolves, so it doesn't resolve and its
// controller gains control of nothing.
func TestRule608_2b_ArchmagesCharmDoesNothingOnceItsTargetIsIllegal(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	rats := engine.PutOntoBattlefield(g, 1, "Typhoid Rats")
	gainControlWithCharm(t, g, 0, rats)
	mustPass(t, g, 0)
	mustCastWith(t, g, 1, "Heartless Act", engine.CastChoices{Modes: []int{0}, Targets: oneEach(model.TargetObject(rats))}, model.ColorBlack, model.ColorBlack)
	passAll(t, g)
	passAll(t, g)

	if got := names(g, g.Graveyard(1)); !slices.Contains(got, "Typhoid Rats") {
		t.Fatalf("Graveyard(1) = %q, want Typhoid Rats destroyed by Heartless Act", got)
	}
	if got := permanentNames(g, 0); len(got) != 0 {
		t.Errorf("Permanents(0) = %q, want none", got)
	}
	if got := names(g, g.Graveyard(0)); !slices.Contains(got, "Archmage's Charm") || len(g.Stack()) != 0 {
		t.Errorf("Graveyard(0) = %q, Stack() = %q, want Archmage's Charm in the graveyard and an empty stack", got, names(g, g.Stack()))
	}
}

// TestRule603_10a_ACreatureItsOwnerDoesntControlDiesUnderItsController checks 603.10a, 608.2h: a creature that dies under the control of the player who stole it is a creature that
// player controlled as it died, so Zulaport Cutthroat, which they own, triggers, and not for its owner.
func TestRule603_10a_ACreatureItsOwnerDoesntControlDiesUnderItsController(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	rats := engine.PutOntoBattlefield(g, 1, "Typhoid Rats")
	gainControlWithCharm(t, g, 0, rats)
	passAll(t, g)
	mustCastWith(t, g, 0, "Heartless Act", engine.CastChoices{Modes: []int{0}, Targets: oneEach(model.TargetObject(rats))}, model.ColorBlack, model.ColorBlack)
	passAll(t, g) // Heartless Act resolves: Typhoid Rats dies, and Zulaport Cutthroat triggers
	passAll(t, g)

	if got := g.Life(0); got != 41 {
		t.Errorf("Life(0) = %d, want 41: Zulaport Cutthroat triggered for the creature its controller stole", got)
	}
	if got := g.Life(1); got != 39 {
		t.Errorf("Life(1) = %d, want 39", got)
	}
}

// TestRule613_1b_AStaticAbilityServesThePlayerWhoGainedControlOfItsPermanent checks 613.1b, 604.2: "you" in the static ability of Galerider Sliver is the player who controls it as layer 2
// has made it, so it gives flying to the Slivers that player controls, itself included.
func TestRule613_1b_AStaticAbilityServesThePlayerWhoGainedControlOfItsPermanent(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	sliver := engine.PutOntoBattlefield(g, 1, "Galerider Sliver")
	gainControlWithCharm(t, g, 0, sliver)
	passAll(t, g)

	if !engine.HasKeyword(g, sliver, model.KeywordFlying) {
		t.Errorf("Galerider Sliver has flying = false, want true: it's a Sliver its new controller controls")
	}
}

// TestRule302_6_ACreatureWhoseControlChangesTwiceInATurnIsSummoningSick checks 302.6: a creature whose controller changes twice in a turn hasn't been under its final
// controller's control since their most recent turn began, even if they are its owner.
func TestRule302_6_ACreatureWhoseControlChangesTwiceInATurnIsSummoningSick(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	rats := engine.PutOntoBattlefield(g, 0, "Typhoid Rats")
	mustPass(t, g, 0)
	gainControlWithCharm(t, g, 1, rats)
	passAll(t, g)
	gainControlWithCharm(t, g, 0, rats)
	passAll(t, g)
	if !controls(g, 0, rats) {
		t.Fatalf("Permanents(0) = %q, want Typhoid Rats taken back", permanentNames(g, 0))
	}
	mustReachDeclareAttackers(t, g)

	if p, ok := engine.DeclaringPlayer(g); ok {
		t.Errorf("DeclaringPlayer() = %d, true, want none: Typhoid Rats came back under player 0's control this turn", p)
	}
}

// TestRule613_1b_ACardSeesTheControllerLayer2Made checks 613.1b: the controller of an object as a card sees it, through [model.View.Object], is the one layer 2 made.
func TestRule613_1b_ACardSeesTheControllerLayer2Made(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	castActOfTreason(t, g, 0, bears)
	passAll(t, g)

	if got := engine.ObjectAsSeen(g, bears).Controller; got != 0 {
		t.Errorf("Object(Grizzly Bears).Controller = %d, want 0, the thief", got)
	}
}

// TestRule613_1b_ControlMagicGivesItsControllerTheCreature checks 613.1b, 109.5, 303.4: Control Magic, cast on player 1's Grizzly Bears, is "You control enchanted creature",
// a static ability of the Aura, so its controller, player 0, controls the Bears for as long as it is attached.
func TestRule613_1b_ControlMagicGivesItsControllerTheCreature(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	blue := model.ColorBlue
	mustCastWith(t, g, 0, "Control Magic", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, blue, blue, blue, blue)

	passAll(t, g)

	if !controls(g, 0, bears) || controls(g, 1, bears) {
		t.Errorf("Permanents(0) = %q, Permanents(1) = %q, want Grizzly Bears player 0's", permanentNames(g, 0), permanentNames(g, 1))
	}
	if got, ok := g.Controller(bears); !ok || got != 0 {
		t.Errorf("Controller(Grizzly Bears) = %d, %v, want 0, true", got, ok)
	}
}

// mustNewGameOfThreePlayersInMainPhase starts a game of three players, each with a library of Islands, in player 0's first precombat main phase.
func mustNewGameOfThreePlayersInMainPhase(t *testing.T) *engine.Game {
	t.Helper()

	decks := make([]engine.Deck, 3)
	for p := range decks {
		decks[p].Library = []string{"Island", "Island", "Island", "Island", "Island"}
	}
	g := mustNewGameFrom(t, engine.Config{}, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	return g
}

// TestRule613_8a_ConfiscateOnControlMagicTakesTheCreatureToo checks 613.8a(b), 613.7, 109.5: in a game of three players, player 0's Control Magic enchants player 1's Grizzly Bears,
// then player 2's Confiscate enchants Control Magic. Control Magic's effect is the earlier, but what it does depends on who controls Control Magic ("you"), which Confiscate's
// changes, so Confiscate's applies first: player 2 controls Control Magic and, through it, the Bears.
func TestRule613_8a_ConfiscateOnControlMagicTakesTheCreatureToo(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	controlMagic := engine.PutOntoBattlefield(g, 0, "Control Magic")
	mustAttach(t, g, controlMagic, bears)
	if !controls(g, 0, bears) {
		t.Fatalf("Permanents(0) = %q, want Grizzly Bears under player 0 once Control Magic enchants them", permanentNames(g, 0))
	}
	confiscate := engine.PutOntoBattlefield(g, 2, "Confiscate")

	mustAttach(t, g, confiscate, controlMagic)

	if !controls(g, 2, controlMagic) || !controls(g, 2, bears) {
		t.Errorf("Permanents(2) = %q, want Control Magic and Grizzly Bears, which it gives its controller", permanentNames(g, 2))
	}
}

// TestRule108_4a_ACardLeavingTheBattlefieldIsProposedAsItsOwners checks 108.4a, 400.3, 614.1a: a replacement effect that exiles what would be put into a graveyard as
// player 1's applies to a creature of player 1 that player 0 controls, which in the graveyard is its owner's.
func TestRule108_4a_ACardLeavingTheBattlefieldIsProposedAsItsOwners(t *testing.T) {
	t.Parallel()

	mourner := model.Permanent(model.CopiableValues{
		Name: "Test Mourner", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text: "If a card of player 1 would be put into a graveyard, exile it instead.",
				Applies: func(_ model.View, m model.ProposedZoneChange) bool {
					return m.To == model.ZoneGraveyard && m.Controller == 1
				},
				Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.To = model.ZoneExile
					return m
				},
			}}}}},
		},
	})
	cfg, decks := testConfig(t, mourner)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, "Test Mourner")
	theirs := engine.PutOntoBattlefield(g, 1, bears)
	engine.Attach(g, engine.PutOntoBattlefield(g, 0, "Control Magic"), theirs)

	engine.PutIntoGraveyard(g, theirs)

	if got, want := names(g, g.Exile()), []string{bears}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
}

// TestRule608_2h_AurasOnAurasLeavingTogetherAreKnownAsTheyWere checks 608.2h, 613.1b, 613.8a(b), 800.4a: Confiscate A enchants Confiscate B, both player 0's, who leaves with them.
// Player 2's Aura Graft has taken B and moved it onto their Grizzly Bears, and player 1's Confiscate C then takes A. A's effect waits for C's, which changes
// who "you" is in it, so it applies after Aura Graft's: player 1 controls both A and B, and each is last known so. Knowing A first changes nothing of what is computed
// for B: had A entered under player 1, its effect would wait for none and apply before Aura Graft's, which would leave B to player 2.
func TestRule608_2h_AurasOnAurasLeavingTogetherAreKnownAsTheyWere(t *testing.T) {
	t.Parallel()

	g := mustNewGameOfThreePlayersInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 2, "Grizzly Bears") // where Aura Graft moves B: the first permanent it can enchant
	a := engine.PutOntoBattlefield(g, 0, "Confiscate")
	b := engine.PutOntoBattlefield(g, 0, "Confiscate")
	mustAttach(t, g, b, engine.PutOntoBattlefield(g, 1, "Hill Giant"))
	mustAttach(t, g, a, b)
	mustPass(t, g, 0)
	mustPass(t, g, 1)
	castAuraGraft(t, g, 2, b)
	mustResolveStack(t, g)
	if to := g.AttachedTo(b); to != bears {
		t.Fatalf("AttachedTo(B) = %s, want the Grizzly Bears", g.Name(to))
	}
	mustAttach(t, g, engine.PutOntoBattlefield(g, 1, "Confiscate"), a)
	if !controls(g, 1, a) || !controls(g, 1, b) {
		t.Fatalf("Permanents(1) = %q, want Confiscate A and B", permanentNames(g, 1))
	}

	mustLose(t, g, 0)

	for name, id := range map[string]model.ObjectID{"A": a, "B": b} {
		if o := mustObject(t, g, id); o.Controller != 1 {
			t.Errorf("Object(Confiscate %s as it was) controller = %d, want 1", name, o.Controller)
		}
	}
}
