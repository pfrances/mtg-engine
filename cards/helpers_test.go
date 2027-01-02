package cards_test

import (
	"slices"
	"sync"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// sharedCatalog builds the catalog of every card once for all the tests: nothing modifies a catalog once it is built.
var sharedCatalog = sync.OnceValues(func() (*engine.Catalog, error) { return engine.NewCatalog(cards.All()...) }) //nolint:gochecknoglobals // a read-only lookup table, built once

// mustGameAt starts a game of the cards of the catalog at the state, with every check of the engine.
func mustGameAt(t *testing.T, s engine.Start) *engine.Game {
	t.Helper()

	return mustGameChoosingAt(t, nil, s)
}

// mustGameChoosingAt is [mustGameAt] for a game whose players choose with the chooser, nil being [engine.DefaultChooser].
func mustGameChoosingAt(t *testing.T, chooser engine.Chooser, s engine.Start) *engine.Game {
	t.Helper()

	return mustGameOfFormatAt(t, model.FormatNoCommander, chooser, s)
}

// mustGameOfFormatAt is [mustGameChoosingAt] for a game of the format.
func mustGameOfFormatAt(t *testing.T, format model.Format, chooser engine.Chooser, s engine.Start) *engine.Game {
	t.Helper()

	return mustGameConfiguredAt(t, engine.Config{Format: format, Chooser: chooser}, s)
}

// mustGameConfiguredAt is [mustGameAt] for a game configured as given, but for its catalog and checks, which are the helper's.
func mustGameConfiguredAt(t *testing.T, cfg engine.Config, s engine.Start) *engine.Game {
	t.Helper()

	catalog, err := sharedCatalog()
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	cfg.Catalog = catalog
	cfg.Checks = engine.Checks{Replay: true, Cards: true, Choices: true, RecomputeEvery: 1, Report: func(err error) { t.Error(err) }}
	g, err := engine.NewGameAt(cfg, s)
	if err != nil {
		t.Fatalf("NewGameAt(%+v) returned unexpected error: %v", s, err)
	}
	return g
}

// landsPlayedThisTurn has the active player try to play each card of their hand as a land, and returns how many the game accepted.
func landsPlayedThisTurn(g *engine.Game) int {
	n := 0
	for _, id := range g.Hand(g.ActivePlayer()) {
		if _, err := g.PlayLand(g.ActivePlayer(), id); err == nil {
			n++
		}
	}
	return n
}

// tappedPermanents is how many permanents player 0 controls are tapped.
func tappedPermanents(g *engine.Game) int {
	n := 0
	for _, id := range g.Permanents(0) {
		if o, _ := g.Object(id); o.Tapped {
			n++
		}
	}
	return n
}

// names returns the names of the objects, in their order.
func names(g *engine.Game, ids []model.ObjectID) []string {
	var out []string
	for _, id := range ids {
		out = append(out, nameOf(g, id))
	}
	return out
}

// mustResolveStack has the players pass priority until the stack is empty.
func mustResolveStack(t *testing.T, g *engine.Game) {
	t.Helper()

	for range 20 {
		if len(g.Stack()) == 0 {
			return
		}
		g.PassPriority()
	}
	t.Fatalf("the stack still holds %v after 20 passes", names(g, g.Stack()))
}

// targetNames returns the names of the permanents the card of the active player's hand can target as it is cast.
func targetNames(g *engine.Game, card model.ObjectID) []string {
	var out []string
	for _, m := range g.CastOptions(g.ActivePlayer(), card, engine.CastChoices{}).Modes {
		for _, t := range m.Targets {
			for _, c := range t.Candidates {
				out = append(out, nameOf(g, c.Object))
			}
		}
	}
	return out
}

// searchStart is a start of player 0's main phase with the card in their hand, the mana to cast it on the battlefield and the library given, from the bottom up.
func searchStart(card string, library ...string) engine.Start {
	return engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{card}, Library: engine.NewLibrary(library...)},
			{Life: 20, Library: engine.NewLibrary("Island")},
		},
		Battlefield: []engine.Permanent{{Card: "Forest"}, {Card: "Forest"}, {Card: "Forest"}},
	}
}

// mustCastFromHandAndResolve has player 0 cast the card of their hand, paying with the lands they control, and everyone pass until the stack is empty:
// it and what it triggers have resolved.
func mustCastFromHandAndResolve(t *testing.T, g *engine.Game) {
	t.Helper()

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, %s) returned unexpected error: %v", mustObject(t, g, g.Hand(0)[0]).Name, err)
	}
	mustResolveStack(t, g)
}

// mustAttackWithFirstAndResolve has player 0 attack player 1 with their first permanent this turn, and resolves what that triggers.
func mustAttackWithFirstAndResolve(t *testing.T, g *engine.Game) {
	t.Helper()

	attacker := g.Permanents(0)[0]
	mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: attacker, Defender: 1}}); err != nil {
		t.Fatalf("DeclareAttackers(0, %s) returned unexpected error: %v", mustObject(t, g, attacker).Name, err)
	}
	mustResolveStack(t, g)
}

// mustConnectWithFirst attacks player 1 with the first permanent, unblocked, and resolves what its combat damage triggers.
func mustConnectWithFirst(t *testing.T, g *engine.Game) {
	t.Helper()

	mustAttackWithFirstAndResolve(t, g)
	passRound(g) // declare attackers
	passRound(g) // declare blockers
	mustResolveStack(t, g)
}

// passRound has every player still in the game pass priority once.
func passRound(g *engine.Game) {
	for p := range model.PlayerID(g.PlayerCount()) {
		if player, _ := g.Player(p); !player.Lost {
			g.PassPriority()
		}
	}
}

// mustAttackedGame is a game in which player 0's creatures, stated first, have attacked player 1, who has creatures of their own, up to the declare blockers step.
func mustAttackedGame(t *testing.T, attackers, blockers []string) (g *engine.Game, attacking, defending []model.ObjectID) {
	t.Helper()

	s := engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20}, {Life: 20}}}
	for _, name := range attackers {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name})
	}
	for _, name := range blockers {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name, Owner: 1, EnteredUnder: 1})
	}
	g = mustGameAt(t, s)
	passRound(g) // precombat main
	passRound(g) // beginning of combat
	attacking, defending = g.Permanents(0), g.Permanents(1)
	attacks := make([]model.Attack, len(attacking))
	for i, id := range attacking {
		attacks[i] = model.Attack{Attacker: id, Defender: 1}
	}
	if err := g.DeclareAttackers(0, attacks); err != nil {
		t.Fatalf("DeclareAttackers(0, %+v) returned unexpected error: %v", attacks, err)
	}
	passRound(g)
	return g, attacking, defending
}

// mustDeclareAttackers has player 0 declare the attacks.
func mustDeclareAttackers(t *testing.T, g *engine.Game, attacks ...model.Attack) {
	t.Helper()

	mustDeclareAttackersOf(t, g, 0, attacks...)
}

// mustDeclareAttackersOf has the player declare the attacks.
func mustDeclareAttackersOf(t *testing.T, g *engine.Game, p model.PlayerID, attacks ...model.Attack) {
	t.Helper()

	if err := g.DeclareAttackers(p, attacks); err != nil {
		t.Fatalf("DeclareAttackers(%d, %+v) returned unexpected error: %v", p, attacks, err)
	}
}

// mustDeclareBlockers has player 1 declare the blocks.
func mustDeclareBlockers(t *testing.T, g *engine.Game, blocks ...model.Block) {
	t.Helper()

	if err := g.DeclareBlockers(1, blocks); err != nil {
		t.Fatalf("DeclareBlockers(1, %+v) returned unexpected error: %v", blocks, err)
	}
}

// mustPassTo has the players pass priority, declaring no attacker and no blocker, until the step of the turn.
func mustPassTo(t *testing.T, g *engine.Game, turn int, step model.Step) {
	t.Helper()

	for range 200 {
		if g.Turn() == turn && g.Step() == step {
			return
		}
		var err error
		switch q, _ := g.Question(); q.Kind {
		case engine.QuestionKindAttackers:
			err = g.DeclareAttackers(q.Player, nil)
		case engine.QuestionKindBlockers:
			err = g.DeclareBlockers(q.Player, nil)
		case engine.QuestionKindPriority, engine.QuestionKindChoice:
			g.PassPriority()
		}
		if err != nil {
			t.Fatalf("declaring nothing: %v", err)
		}
	}
	t.Fatalf("Turn(), Step() = %d, %v, want %d, %v", g.Turn(), g.Step(), turn, step)
}

// carefulStudyStart is a start of player 0's main phase in which they control the permanents and hold Careful Study, the mana to cast it among them:
// the second of the two cards it has them draw is their second of the turn.
func carefulStudyStart(permanents ...string) engine.Start {
	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Careful Study"}, Library: engine.NewLibrary("Forest", "Forest", "Forest")},
			{Life: 20, Library: engine.NewLibrary("Forest", "Forest", "Forest")},
		},
		Battlefield: []engine.Permanent{{Card: "Island"}},
	}
	for _, name := range permanents {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name})
	}
	return s
}

// mustObject returns what [engine.Game.Object] reads of the object, which the game has had.
func mustObject(t *testing.T, g *engine.Game, id model.ObjectID) engine.Object {
	t.Helper()

	o, ok := g.Object(id)
	if !ok {
		t.Fatalf("Object(%d) ok = false, want the object", id)
	}
	return o
}

// mustPlayer returns what [engine.Game.Player] reads of the player, who is one of the game.
func mustPlayer(t *testing.T, g *engine.Game, p model.PlayerID) engine.Player {
	t.Helper()

	player, ok := g.Player(p)
	if !ok {
		t.Fatalf("Player(%d) ok = false, want a player of the game", p)
	}
	return player
}

// objectReader is a game, or what a player sees of it.
type objectReader interface {
	Object(id model.ObjectID) (o engine.Object, ok bool)
}

// nameOf returns the name of the object, "" for an ID no object has had or one the player doesn't see: for a [engine.Chooser] and a helper, which have no test to fail.
func nameOf(g objectReader, id model.ObjectID) string {
	o, _ := g.Object(id)
	return o.Name
}

// mustPermanent returns what [engine.Game.Object] reads of the permanent, which is on the battlefield and not phased out.
func mustPermanent(t *testing.T, g *engine.Game, id model.ObjectID) engine.Object {
	t.Helper()

	o := mustObject(t, g, id)
	if o.Zone != model.ZoneBattlefield || o.PhasedOut || o.CeasedToExist {
		t.Fatalf("Object(%d) = %+v, want a permanent on the battlefield, not phased out", id, o)
	}
	return o
}

// mustPermanentNamed returns the permanent of the name the player controls, the first if several.
func mustPermanentNamed(t *testing.T, g *engine.Game, p model.PlayerID, name string) engine.Object {
	t.Helper()

	for _, id := range g.Permanents(p) {
		if o, ok := g.Object(id); ok && o.Name == name {
			return o
		}
	}
	t.Fatalf("Permanents(%d) = %v, want one named %s", p, names(g, g.Permanents(p)), name)
	return engine.Object{}
}

// allTargets chooses as many targets as may be, and as [engine.DefaultChooser] does otherwise.
type allTargets struct{}

func (allTargets) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionTarget {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	chosen := make([]int, c.Most)
	for i := range chosen {
		chosen[i] = i
	}
	return chosen, true
}

// mustHitWith is a game in which player 0, with two cards in their library, has attacked player 1 with their creatures, which were not blocked,
// up to the end of combat, everything it triggered resolved.
func mustHitWith(t *testing.T, chooser engine.Chooser, creatures ...string) *engine.Game {
	t.Helper()

	s := engine.Start{Turn: 3, Step: model.StepPrecombatMain, Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island", "Island")}, {Life: 20}}}
	for _, name := range creatures {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name})
	}
	g := mustGameChoosingAt(t, chooser, s)
	passRound(g) // precombat main
	passRound(g) // beginning of combat
	var attacks []model.Attack
	for _, id := range g.Permanents(0) {
		attacks = append(attacks, model.Attack{Attacker: id, Defender: 1})
	}
	if err := g.DeclareAttackers(0, attacks); err != nil {
		t.Fatalf("DeclareAttackers(0, %+v) returned unexpected error: %v", attacks, err)
	}
	mustPassTo(t, g, 3, model.StepEndOfCombat)
	return g
}

// tappedOf returns whether each permanent of the name player 0 controls is tapped, in the order of their permanents.
func tappedOf(t *testing.T, g *engine.Game, name string) []bool {
	t.Helper()

	var tapped []bool
	for _, id := range g.Permanents(0) {
		if o, ok := g.Object(id); ok && o.Name == name {
			tapped = append(tapped, o.Tapped)
		}
	}
	return tapped
}

// attacks is a Chooser that has a creature attack the player, when it is asked whom the creature attacks.
type attacks model.PlayerID

func (a attacks) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionChooseAttacked {
		return allTargets{}.Choose(v, c)
	}
	return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool {
		return o.Kind == choices.OptionKindPlayer && o.Player == model.PlayerID(a)
	})}, true
}

// mustAnimatedArtifactsGame is the game at the start, whose catalog has the test's Probe Animator, an enchantment that makes each artifact a 3/3 creature, which
// no catalog card does: a Spacecraft is then a creature without the charge counters its striations ask.
func mustAnimatedArtifactsGame(t *testing.T, start engine.Start) *engine.Game {
	t.Helper()

	animator := model.Permanent(model.CopiableValues{
		Name: "Probe Animator", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact)}},
			Mods:    []model.Mod{model.AddTypes{Types: model.NewTypeSet(model.CardTypeCreature)}, model.SetPT{PT: model.Fixed(model.PT{Power: 3, Toughness: 3})}},
		}}},
	})
	return mustGameWith(t, start, animator)
}

// mustGameWith is [mustGameAt] for a game whose catalog has the test's own cards beside those of the catalog.
func mustGameWith(t *testing.T, start engine.Start, extra ...*model.OracleCard) *engine.Game {
	t.Helper()

	return mustGameChoosingWith(t, nil, start, extra...)
}

// mustGameChoosingWith is [mustGameWith] for a game whose players choose with the chooser, nil being [engine.DefaultChooser].
func mustGameChoosingWith(t *testing.T, chooser engine.Chooser, start engine.Start, extra ...*model.OracleCard) *engine.Game {
	t.Helper()

	catalog, err := engine.NewCatalog(append(cards.All(), extra...)...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	g, err := engine.NewGameAt(engine.Config{
		Format: model.FormatNoCommander, Catalog: catalog, Chooser: chooser,
		Checks: engine.Checks{Replay: true, Cards: true, Choices: true, RecomputeEvery: 1, Report: func(err error) { t.Error(err) }},
	}, start)
	if err != nil {
		t.Fatalf("NewGameAt() returned unexpected error: %v", err)
	}
	return g
}

// targeting chooses the targets the objects of its names are, one of each name, and as [engine.DefaultChooser] does otherwise.
type targeting []string

func (names targeting) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionTarget {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	var chosen []int
	for _, name := range names {
		i := slices.IndexFunc(c.Options, func(o choices.Option) bool {
			return o.Kind == choices.OptionKindObject && nameOf(v, o.Object) == name
		})
		if i >= 0 && len(chosen) < c.Most {
			chosen = append(chosen, i)
		}
	}
	return chosen, true
}

// countNamed returns how many permanents of the name the player controls.
func countNamed(g *engine.Game, p model.PlayerID, name string) int {
	n := 0
	for _, got := range names(g, g.Permanents(p)) {
		if got == name {
			n++
		}
	}
	return n
}

func wantStunCounters(t *testing.T, g *engine.Game, id model.ObjectID, want int) {
	t.Helper()

	o, _ := g.Object(id)
	if got := o.Counters.Of(model.CounterKindStun); got != want {
		t.Errorf("stun counters on object %d = %d, want %d", id, got, want)
	}
}

// seenName is the name the player sees on the exiled card of the owner, "" for a card they can't look at.
func seenName(g *engine.Game, player, owner model.PlayerID) string {
	for _, id := range g.Exile() {
		if o, ok := g.ViewOf(player).Object(id); ok && o.Owner == owner {
			return o.Name
		}
	}
	return ""
}

// mustExiledOf is the exiled card of the owner.
func mustExiledOf(t *testing.T, g *engine.Game, owner model.PlayerID) model.ObjectID {
	t.Helper()

	for _, id := range g.Exile() {
		if mustObject(t, g, id).Owner == owner {
			return id
		}
	}
	t.Fatalf("Exile() holds no card of player %d", owner)
	return 0
}
