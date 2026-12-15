package engine

import (
	"fmt"
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestStackResolvingDoesAsTheGameDid checks #277: the resolution of the stack does what the old Game methods it replaces do,
// on each state of the corpus and on stacks built of the spells and abilities that resolve each way. It goes with the old code.
func TestStackResolvingDoesAsTheGameDid(t *testing.T) {
	t.Parallel()

	states := slices.Concat(mustCorpus(t), mustResolvingStates(t))
	for _, s := range states {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			if diff := mustCompare(t, s, oldResolving.calls, newResolving.calls); diff != "" {
				t.Errorf("%s: the old and the new resolution of the stack differ (-old +new):\n%s", s.name, diff)
			}
		})
	}
}

// TestStackResolvingWritesAsTheGameDid checks #277: the resolution of the stack writes whether a spell or ability is resolving in the fingerprint as the game did.
func TestStackResolvingWritesAsTheGameDid(t *testing.T) {
	t.Parallel()

	for _, resolving := range []bool{false, true} {
		g := &Game{resolving: resolving}
		old := writer{g: g}
		old.flag(g.resolving)
		tip := writer{g: g}
		g.stackResolving.fingerprint((*mechanicWriter)(&tip))
		if string(tip.b) != string(old.b) {
			t.Errorf("resolving %t is written %q, want %q", resolving, tip.b, old.b)
		}
	}
}

// resolvingCode is one side of the comparison: the old Game methods, or the resolution of the stack through its port.
type resolvingCode struct {
	resolveTop     func(g *Game)
	canBeCountered func(g *Game, id ObjectID) bool
}

var oldResolving = resolvingCode{ //nolint:gochecknoglobals // a read-only table of the test
	resolveTop:     (*Game).resolveTop,
	canBeCountered: (*Game).canBeCountered,
}

var newResolving = resolvingCode{ //nolint:gochecknoglobals // a read-only table of the test
	resolveTop: func(g *Game) { g.stackResolving.resolveTop((*stackResolvingPort)(g)) },
	canBeCountered: func(g *Game, id ObjectID) bool {
		return g.stackResolving.canBeCountered((*stackResolvingPort)(g), id)
	},
}

// calls tells for each object of the game whether it can be countered, then resolves the stack's objects one after the other, from the top,
// telling after each what the game has come to and whether a spell or ability is resolving, which it tells at each choice asked too, as the Chooser sees the game then.
func (code resolvingCode) calls(g *Game) any {
	var came []string
	for id := range g.objects.IDs() {
		came = append(came, fmt.Sprintf("%d can be countered: %t", id, code.canBeCountered(g, id)))
	}
	asking := g.chooser
	g.chooser = watching{asking, func(g *Game) { came = append(came, fmt.Sprintf("asked, resolving %t", g.resolving)) }}
	defer func() { g.chooser = asking }()
	for i := 0; len(g.objects.Stack()) > 0 && i < 20; i++ {
		code.resolveTop(g)
		came = append(came, fmt.Sprintf("resolved %d, resolving %t", i, g.resolving), string(g.fingerprint(nil)))
	}
	return came
}

// watching is a chooser that has the game seen at each choice, which it leaves to the chooser it wraps.
type watching struct {
	Chooser

	see func(g *Game)
}

func (w watching) Choose(g *Game, c Choice) (chosen []int, now bool) {
	w.see(g)
	return w.Chooser.Choose(g, c)
}

// mustResolvingStates returns stacks built of the spells and abilities that resolve each way: a creature spell a rule says can't be countered (101.2), one that can't be countered (113.6g),
// a warped one (702.185a), Auras with their target and without (608.3b-c), bestowed ones with theirs and without (702.103e), an instant without its target (608.2b),
// an Adventure (716.3d), a modal spell (700.2), and a triggered ability whose intervening "if" clause holds and doesn't as it resolves (608.2a, 603.4).
func mustResolvingStates(t *testing.T) []state {
	t.Helper()

	var states []state
	add := func(name string, g *Game) {
		states = append(states, state{name: "resolving_" + name, game: g, playedOn: map[string]bool{}})
	}
	cast := func(g *Game, name string, choices CastChoices) ObjectID { // player 0's
		t.Helper()
		id := PutInHand(g, 0, name)[0]
		if err := g.CastSpell(0, id, choices); err != nil {
			t.Fatalf("CastSpell(%s) returned unexpected error: %v", name, err)
		}
		return g.objects.Stack()[len(g.objects.Stack())-1]
	}
	target := func(id ObjectID) [][]Target { return [][]Target{{{Object: id}}} }

	every := mustCorpusGame(t, DefaultChooser{}, 2)
	PutOntoBattlefield(every, 0, "Vedalken Orrery")
	spinner := PutOntoBattlefield(every, 0, "Destiny Spinner")
	for range 10 {
		for _, c := range []Color{ColorWhite, ColorBlue, ColorBlack, ColorRed, ColorGreen} {
			AddMana(every, 0, c)
		}
	}
	var bears []ObjectID
	for range 6 {
		bears = append(bears, PutOntoBattlefield(every, 1, "Grizzly Bears"))
	}
	cast(every, "Grizzly Bears", CastChoices{})
	cast(every, "Timeline Culler", CastChoices{Way: CastWay{AlternativeCost: model.AlternativeCostKindWarp}})
	cast(every, "Control Magic", CastChoices{Targets: target(bears[0])})
	cast(every, "Control Magic", CastChoices{Targets: target(bears[1])})
	bestow := CastChoices{Way: CastWay{AlternativeCost: model.AlternativeCostKindBestow}}
	bestow.Targets = target(bears[2])
	cast(every, "Nyxborn Rollicker", bestow)
	bestow.Targets = target(bears[3])
	cast(every, "Nyxborn Rollicker", bestow)
	cast(every, "Path to Exile", CastChoices{Targets: target(bears[4])})
	cast(every, "Bonecrusher Giant", CastChoices{Way: CastWay{Form: model.FormAdventure}, Targets: [][]Target{{{Player: 1}}}})
	cast(every, "Hope Charm", CastChoices{Modes: []int{0}, Targets: target(bears[5])})
	cast(every, "Hullbreaker Horror", CastChoices{})
	for _, gone := range []ObjectID{bears[1], bears[3], bears[4]} {
		ExilePermanent(every, gone)
	}
	add("every_kind_of_spell", every.Clone())

	// The same with Destiny Spinner under player 1's control, whose "you control" the spells of player 0 aren't, so that only Hullbreaker Horror's own restriction keeps it from being countered.
	ExilePermanent(every, spinner)
	PutOntoBattlefield(every, 1, "Destiny Spinner")
	add("every_kind_of_spell_Destiny_Spinner_player_1s", every)

	// Player 1's warped and Adventure spells, whose delayed trigger and permission are theirs (702.185a, 716.3d).
	theirs := mustCorpusGame(t, DefaultChooser{}, 2)
	for range 4 {
		for _, c := range []Color{ColorWhite, ColorBlue, ColorBlack, ColorRed, ColorGreen} {
			AddMana(theirs, 1, c)
		}
	}
	mustCastBefore(t, theirs, 1, PutInHand(theirs, 1, "Timeline Culler")[0], CastChoices{Way: CastWay{AlternativeCost: model.AlternativeCostKindWarp}})
	mustCastBefore(t, theirs, 1, PutInHand(theirs, 1, "Bonecrusher Giant")[0], CastChoices{Way: CastWay{Form: model.FormAdventure}, Targets: [][]Target{{{Player: 0}}}})
	add("player_1s_warped_and_Adventure_spells", theirs)

	// Walking Ballista cast for X 2, whose X the permanent doesn't keep (107.3m), and Vraska, Betrayal's Sting with its Phyrexian mana paid with life,
	// which compleated has it enter with fewer loyalty counters (702.150a).
	permanents := mustCorpusGame(t, DefaultChooser{}, 2)
	for range 4 {
		AddMana(permanents, 0, ColorGreen)
	}
	cast(permanents, "Walking Ballista", CastChoices{X: 2})
	for range 4 {
		AddMana(permanents, 0, ColorWhite)
	}
	AddMana(permanents, 0, ColorBlack)
	mustCastBefore(t, permanents, 0, PutInHand(permanents, 0, "Vraska, Betrayal's Sting")[0], CastChoices{})
	if life := permanents.players.Life(0); life != 18 {
		t.Fatalf("player 0 has %d life after casting Vraska, want 18", life)
	}
	add("permanents_cast_with_X_and_with_life", permanents)

	// Bloodbraid Elf's cascade trigger, which exiles a Forest, then casts Path to Exile on Venerated Rotpriest as it resolves: no player receives priority then (608.2g),
	// so Rotpriest's trigger waits until the Forest is on the bottom of the library.
	cascading := mustCorpusGame(t, DefaultChooser{}, 2)
	PutOntoBattlefield(cascading, 1, "Venerated Rotpriest")
	PutOnTopOfLibrary(cascading, 0, "Path to Exile")
	PutOnTopOfLibrary(cascading, 0, "Forest")
	AddMana(cascading, 0, ColorRed)
	for range 3 {
		AddMana(cascading, 0, ColorGreen)
	}
	if top := cast(cascading, "Bloodbraid Elf", CastChoices{}); !cascading.objects.IsAbility(top) {
		t.Fatalf("the top of the stack built for Bloodbraid Elf's cascade is %s", cascading.Name(top))
	}
	add("a_cascade_trigger", cascading)

	// Stomp with its only target illegal, which doesn't make damage unpreventable and goes to the graveyard (608.2b); and Brokers Confluence phasing out three creatures,
	// one of them still there but with hexproof, so no longer a legal target.
	illegal := mustCorpusGame(t, DefaultChooser{}, 2)
	for range 4 {
		for _, c := range []Color{ColorWhite, ColorBlue, ColorRed, ColorGreen} {
			AddMana(illegal, 0, c)
		}
	}
	var targets []ObjectID
	for range 4 {
		targets = append(targets, PutOntoBattlefield(illegal, 1, "Grizzly Bears"))
	}
	cast(illegal, "Bonecrusher Giant", CastChoices{Way: CastWay{Form: model.FormAdventure}, Targets: target(targets[0])})
	cast(illegal, "Brokers Confluence", CastChoices{Modes: []int{1, 1, 1}, Targets: [][]Target{{{Object: targets[1]}}, {{Object: targets[2]}}, {{Object: targets[3]}}}})
	for _, id := range []ObjectID{targets[0], targets[1]} {
		Create(illegal, id, 1, model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{id}, Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordHexproof)}}})
	}
	add("targets_that_became_illegal", illegal)

	// Dizzying Swoop, an Adventure with up to two targets, with none chosen, and with one of its two become illegal: each resolves, so is exiled (608.2b, 716.3d).
	swooping := mustCorpusGame(t, DefaultChooser{}, 2)
	for range 4 {
		AddMana(swooping, 0, ColorWhite)
	}
	one, other := PutOntoBattlefield(swooping, 1, "Grizzly Bears"), PutOntoBattlefield(swooping, 1, "Grizzly Bears")
	cast(swooping, "Ardenvale Tactician", CastChoices{Way: CastWay{Form: model.FormAdventure}, Targets: [][]Target{{}}})
	cast(swooping, "Ardenvale Tactician", CastChoices{Way: CastWay{Form: model.FormAdventure}, Targets: [][]Target{{{Object: one}, {Object: other}}}})
	ExilePermanent(swooping, one)
	add("an_Adventure_with_some_or_no_legal_target", swooping)

	// Venerated Rotpriest's trigger, which targets an opponent, on the stack above the Path to Exile that targets Rotpriest (603.3d).
	triggered := mustCorpusGame(t, DefaultChooser{}, 2)
	rotpriest := PutOntoBattlefield(triggered, 1, "Venerated Rotpriest")
	AddMana(triggered, 0, ColorWhite)
	if top := cast(triggered, "Path to Exile", CastChoices{Targets: target(rotpriest)}); !triggered.objects.IsAbility(top) {
		t.Fatalf("the top of the stack built for Venerated Rotpriest's trigger is %s", triggered.Name(top))
	}
	add("a_triggered_ability_with_a_target", triggered)

	// The ability of Drana, Kalastria Bloodchief, activated for X 2 with a target (602.2b).
	activated := mustCorpusGame(t, DefaultChooser{}, 2)
	drana := PutOntoBattlefield(activated, 0, "Drana, Kalastria Bloodchief")
	for range 4 {
		AddMana(activated, 0, ColorBlack)
	}
	if err := activated.ActivateAbility(0, drana, 0, CastChoices{X: 2, Targets: target(PutOntoBattlefield(activated, 1, "Serra Angel"))}); err != nil {
		t.Fatalf("ActivateAbility(Drana) returned unexpected error: %v", err)
	}
	add("an_activated_ability_with_a_target", activated)

	// Earthbind's trigger on the stack, whose "if" clause reads whether the creature Earthbind enchants has flying, and the same once Earthbind is gone.
	earthbound := mustCorpusGame(t, DefaultChooser{}, 2)
	angel := PutOntoBattlefield(earthbound, 1, "Serra Angel")
	AddMana(earthbound, 0, ColorRed)
	earthbind := cast(earthbound, "Earthbind", CastChoices{Targets: target(angel)})
	for slices.Contains(earthbound.objects.Stack(), earthbind) {
		earthbound.PassPriority()
	}
	if len(earthbound.objects.Stack()) != 1 || !earthbound.objects.IsAbility(earthbound.objects.Stack()[0]) {
		t.Fatalf("the stack built for Earthbind's trigger is %v", earthbound.objects.Stack())
	}
	add("a_trigger_whose_if_clause_holds", earthbound)
	grounded := earthbound.Clone()
	Create(grounded, angel, 1, model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{angel}, Mods: []model.Mod{model.LoseKeywords{Keywords: model.NewKeywordSet(model.KeywordFlying)}}})
	add("a_trigger_whose_if_clause_no_longer_holds", grounded)

	return states
}
