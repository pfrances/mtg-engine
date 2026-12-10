package engine

import (
	"fmt"
	"slices"
	"testing"

	"mtg-engine/model"
)

func init() { //nolint:gochecknoinits // the seam must be set before any test builds a game
	testHookLayerCache, testHookSummary, testHookAlone, testHookTogether = sampledLayerCache, sampledSummary, sampledAlone, sampledTogether
}

// CheckLayerCacheEvery has one read in every from each of the game's caches of what the layers read, its table and its summary, checked rather than each one,
// in the game and in the clones made of it from then on ([cacheChecks]). A cache left stale stays so, read after read, until the next change it is told of,
// so a sample of the reads finds most stale caches at a fraction of the cost: the daily simulation, whose games of four players would spend most of their time
// computing tables again, calls it; the regression game and the other tests don't. The game it was last kept as is told too, as a choice waited for
// has the game be that one again and do its acts again from there ([Game.Answer]).
func CheckLayerCacheEvery(g *Game, every int) {
	g.derived.checks = cacheChecks{every: every}
	if k := g.journal.kept; k != nil {
		k.game.derived.checks = g.derived.checks
	}
}

// sampledLayerCache checks the table read from the cache if the game's [cacheChecks] sample the read.
func sampledLayerCache(g *Game, cached []layeredRow) {
	if c := &g.derived.checks; c.sampled(&c.tables) {
		checkLayerCache(g, cached)
	}
}

// sampledSummary checks the summary read from the cache if the game's [cacheChecks] sample the read.
func sampledSummary(g *Game, cached summary) {
	if c := &g.derived.checks; c.sampled(&c.summaries) {
		checkSummary(g, cached)
	}
}

// sampledAlone checks the characteristics computed alone if the game's [cacheChecks] sample the read.
func sampledAlone(g *Game, id ObjectID, st objectState, alone characteristics) {
	if c := &g.derived.checks; c.sampled(&c.alone) {
		checkAlone(g, id, st, alone)
	}
}

// sampledTogether checks the characteristics read together if the game's [cacheChecks] sample the read.
func sampledTogether(g *Game, id ObjectID, together characteristics) {
	if c := &g.derived.checks; c.sampled(&c.together) {
		checkTogether(g, id, together)
	}
}

// sampled counts a read from a cache in reads, the count of that cache's, and reports whether it is checked.
func (c *cacheChecks) sampled(reads *int) bool {
	*reads++
	return c.every <= 1 || *reads%c.every == 0
}

// checkLayerCache checks the table of the battlefield read from the cache against the table computed again: a change to the game that the cache
// isn't told of ([Game.layersChanged]), or a static ability's filter that reads what the cache doesn't follow, leaves them different.
func checkLayerCache(g *Game, cached []layeredRow) {
	fresh := g.table(nil, g.ownState)
	if len(fresh) != len(cached) {
		panic(fmt.Sprintf("the cached battlefield has %d rows, want %d", len(cached), len(fresh))) //nolint:forbidigo // a stale cache is a bug the tests must stop on
	}
	for i, r := range fresh {
		if c := cached[i]; c.id != r.id || c.st.controller != r.st.controller || !sameCharacteristics(*c.c, *r.c) {
			panic(fmt.Sprintf("the cached characteristics of object %d (%s) are %+v, want %+v", r.id, r.c.name, *c.c, *r.c)) //nolint:forbidigo // as above
		}
		if listed, want := r.c.keywords&listedKeywords, abilitiesKeywords(r.c); listed != want {
			panic(fmt.Sprintf("the keywords of object %d (%s) index %b of its abilities' keywords, want %b", r.id, r.c.name, listed, want)) //nolint:forbidigo // as above
		}
	}
}

// checkSummary checks the summary of the generation, read from its cache, against the summary deduced again: the same changes that would leave the table stale leave it stale too.
func checkSummary(g *Game, cached summary) {
	if fresh := g.summarize(); cached != fresh {
		panic(fmt.Sprintf("the summary is %+v, want %+v", cached, fresh)) //nolint:forbidigo // a stale summary is a bug the tests must stop on
	}
}

// checkAlone checks the characteristics of the object computed alone in the state against its row of the table computed with the whole battlefield (613.1):
// a static ability of a permanent that reaches the object's zone, which the summary doesn't count ([face].layeredReach), leaves them different.
func checkAlone(g *Game, id ObjectID, st objectState, alone characteristics) {
	if r := rowOf(g.tableIn(id, st), id); !sameCharacteristics(alone, *r.c) {
		panic(fmt.Sprintf("the characteristics of object %d (%s) computed alone in zone %v are %+v, want %+v", id, r.c.name, st.zone, alone, *r.c)) //nolint:forbidigo // a wrong fast path is a bug the tests must stop on
	}
}

// checkTogether checks the characteristics of the object read from the table it shares with the others leaving together against its row of the table computed for it alone:
// a static ability that reads, in a zone other than the battlefield, the objects of that zone other than its own leaves them different.
func checkTogether(g *Game, id ObjectID, together characteristics) {
	if r := rowOf(g.tableIn(id, g.ownState(id)), id); !sameCharacteristics(together, *r.c) {
		panic(fmt.Sprintf("the characteristics of object %d (%s) read together are %+v, want %+v", id, r.c.name, together, *r.c)) //nolint:forbidigo // a wrong shared table is a bug the tests must stop on
	}
}

// listedKeywords are the keywords each instance of which is an ability of its own ([model.Keyword.Listed]). The tests rebuild the set from Listed, as model's own is unexported.
var listedKeywords = func() KeywordSet { //nolint:gochecknoglobals // a read-only table of the tests, built once
	var s KeywordSet
	for k := range Keyword(64) {
		if k.Listed() {
			s |= model.NewKeywordSet(k)
		}
	}
	return s
}()

// abilitiesKeywords returns the keywords the object's abilities are: those its index of keywords holds a listed keyword for, and only those.
func abilitiesKeywords(c *characteristics) KeywordSet {
	var s KeywordSet
	for _, h := range c.abilities {
		s |= keywordsOf(h.def)
	}
	return s
}

// sameCharacteristics reports whether two objects have the same characteristics: the same abilities, by what they do and which instance each is, which a layer that grants one
// gives the same in every table, and their enchant abilities the same filter, a [face]'s or a layered effect's, or none.
func sameCharacteristics(a, b characteristics) bool {
	return slices.Equal(a.abilities, b.abilities) && slices.Equal(slices.Collect(a.subtypes.All), slices.Collect(b.subtypes.All)) &&
		a.name == b.name && a.cost == b.cost && a.supertypes == b.supertypes && a.types == b.types && a.keywords == b.keywords &&
		a.restrictions == b.restrictions && a.power == b.power && a.toughness == b.toughness && a.colorIndicator == b.colorIndicator &&
		a.enchant == b.enchant
}

// UncheckedLayerCache has the tables of the battlefield and the summaries read from their caches, and the characteristics computed alone or together, not be checked against those computed again, until the benchmark ends:
// it measures the cache, not the check. Tests running in parallel would see it, so only a benchmark calls it.
func UncheckedLayerCache(b *testing.B) {
	b.Helper()
	testHookLayerCache, testHookSummary, testHookAlone, testHookTogether = nil, nil, nil, nil
	b.Cleanup(func() {
		testHookLayerCache, testHookSummary, testHookAlone, testHookTogether = sampledLayerCache, sampledSummary, sampledAlone, sampledTogether
	})
}

// Scenario setup for the black-box tests: these put a game in a given state without playing up to it.

// setUp has the game be set up as it is about to be, by no act of a player: the acts before can't be done again from there.
func setUp(g *Game) { g.journal = journal{} }

// settled has the game settle, as it does once any act changes what the layers read: a helper that puts a permanent by hand calls it, so that the game is settled as the test's acts begin.
func settled(g *Game) {
	g.beginSimultaneous()
	g.endSimultaneous()
}

// mustLookupCard returns the definition of the named card, which a test names by a constant.
func mustLookupCard(g *Game, name string) *entry {
	def, ok := g.catalog.lookup(name)
	if !ok {
		panic("test names a card the catalog doesn't hold: " + name) //nolint:forbidigo // a static-arg Must helper of the test bridges: a misspelt card name is a bug in the test
	}
	return def
}

// Library returns the objects in the player's library, from the bottom up: the last one is on top.
func Library(g *Game, p PlayerID) []ObjectID { return slices.Clone(g.players[p].library) }

// EmptyLibrary removes every card from the player's library, as if they had drawn them all earlier in the game.
func EmptyLibrary(g *Game, p PlayerID) {
	setUp(g)
	for _, id := range slices.Clone(g.players[p].library) {
		g.removeObject(id)
	}
}

// PutOnTopOfLibrary puts new cards the player owns on their library one at a time, so the last one given ends up on top.
func PutOnTopOfLibrary(g *Game, p PlayerID, cards ...string) {
	setUp(g)
	for _, name := range cards {
		g.putCard(g.newCard(mustLookupCard(g, name), p, false), zoneLibrary, p)
	}
}

// PutCardInHand puts a new card of the definition, which the catalog needn't hold, into the player's hand, and returns the object it becomes:
// a test gives it the abilities the rule it checks needs, which no card of the catalog may have.
// It panics if the definition is malformed ([model.OracleCard.Check]), as a catalog would reject it.
func PutCardInHand(g *Game, p PlayerID, card *model.OracleCard) ObjectID {
	setUp(g)
	return g.putCard(g.newCard(mustCheck(card), p, false), zoneHand, p)
}

// mustCheck returns the entry of a card a test puts into the game without the catalog, and panics if it is malformed ([model.OracleCard.Check]) or has a triggered ability
// that functions in a hand or library, as a catalog would reject it: the helpers that take one have no [testing.TB] to fail.
func mustCheck(card *model.OracleCard) *entry {
	if _, err := NewCatalog(card); err != nil {
		panic("malformed test card: " + err.Error()) //nolint:forbidigo // a Must helper of the tests: a malformed test card is a bug in the test
	}
	return newEntry(card)
}

// PutCommanderInCommandZone puts a new card of the definition, which the catalog needn't hold, into the player's command zone as a commander they own (903.6),
// and returns the object it becomes; see [PutCardInHand].
func PutCommanderInCommandZone(g *Game, p PlayerID, card *model.OracleCard) ObjectID {
	setUp(g)
	return g.putCard(g.newCard(mustCheck(card), p, true), zoneCommand, p)
}

// PutCommanderOnTopOfLibrary puts a new commander the player owns, as the named card, on top of their library (903.3), and returns the object it becomes.
func PutCommanderOnTopOfLibrary(g *Game, p PlayerID, name string) ObjectID {
	setUp(g)
	return g.putCard(g.newCard(mustLookupCard(g, name), p, true), zoneLibrary, p)
}

// PutInHand puts new cards the player owns into their hand and returns the objects they become.
func PutInHand(g *Game, p PlayerID, cards ...string) []ObjectID {
	setUp(g)
	ids := make([]ObjectID, 0, len(cards))
	for _, name := range cards {
		ids = append(ids, g.putCard(g.newCard(mustLookupCard(g, name), p, false), zoneHand, p))
	}
	return ids
}

// NewGameWithoutOpeningHands is [NewGame] for a game whose players don't draw an opening hand nor take mulligans, which begins as the first turn does: most tests are about a rule later in the game,
// and a hand of seven cards is in their way. It is as if every player had put their opening hand back.
func NewGameWithoutOpeningHands(cfg Config) (*Game, error) {
	g, err := newGame(cfg)
	if err != nil {
		return nil, err
	}
	return g, g.act(func(g *Game) error {
		g.beginStep(StepUntap)
		return nil
	})
}

// SetFormat changes the game's format, and the life total of each player to the one the format starts them with, as if the game had started as that format
// without the check of its commanders.
func SetFormat(g *Game, f Format) {
	setUp(g)
	g.format = f
	for p := range g.players {
		g.players[p].life = f.startingLife(len(g.players))
	}
}

// PutOntoBattlefield puts a new card the player owns onto the battlefield under their control, untapped, and returns the permanent it becomes.
func PutOntoBattlefield(g *Game, p PlayerID, name string) ObjectID {
	return PutOntoBattlefieldOwnedBy(g, p, p, name)
}

// PutOntoBattlefieldOwnedBy puts a new card the owner owns onto the battlefield, untapped, under the controller's control, and returns the permanent it becomes.
// It is as if the controller had cast the owner's card before the game began, so that no control-changing effect gives it to them (110.2)
// and they have controlled it continuously since their most recent turn began (302.6).
func PutOntoBattlefieldOwnedBy(g *Game, owner, controller PlayerID, name string) ObjectID {
	setUp(g)
	id := g.putCard(g.newCard(mustLookupCard(g, name), owner, false), zoneBattlefield, controller)
	g.objects[id].enteredTurn = 0
	settled(g)
	return id
}

// PutTokenOntoBattlefield puts a token that is as the named card onto the battlefield under the player's control, as an effect would create it (111.1), and returns the permanent it is.
func PutTokenOntoBattlefield(g *Game, p PlayerID, name string) ObjectID {
	setUp(g)
	c := g.newCard(mustLookupCard(g, name), p, false)
	g.cards[c].token = true
	id := g.putCard(c, zoneBattlefield, p)
	g.record(model.EnteredZone{Object: id, To: zoneBattlefield})
	return id
}

// PutCommanderOntoBattlefield moves the owner's commander from their command zone onto the battlefield, untapped, under the controller's control,
// and returns the permanent it becomes; see [PutOntoBattlefieldOwnedBy].
func PutCommanderOntoBattlefield(g *Game, owner, controller PlayerID) ObjectID {
	setUp(g)
	commander := g.players[owner].commandZone[0]
	id := g.move(zoneMove{id: commander, enters: objectState{zone: zoneBattlefield, controller: controller}}).Became
	g.objects[id].enteredTurn = 0
	return id
}

// AddMana puts one mana of the color in the player's mana pool, as if they had activated a mana ability earlier in the step.
func AddMana(g *Game, p PlayerID, c Color) {
	setUp(g)
	g.players[p].pool[c]++
}

// SetLife sets the player's life total, as if they had gained or lost life earlier in the game.
func SetLife(g *Game, p PlayerID, life int) {
	setUp(g)
	if delta := life - g.players[p].life; delta >= 0 {
		g.gainLife(p, delta)
	} else {
		g.loseLife(p, -delta)
	}
}

// Tap taps the permanent, as if it had been tapped earlier in the turn.
func Tap(g *Game, id ObjectID) {
	setUp(g)
	g.setTapped(id, true)
}

// Untap untaps the permanent, as if an effect had untapped it earlier in the turn.
func Untap(g *Game, id ObjectID) {
	setUp(g)
	g.setTapped(id, false)
}

// GivePoisonCounters gives the player n poison counters, as if a source with infect or toxic had dealt them damage earlier in the game.
func GivePoisonCounters(g *Game, p PlayerID, n int) {
	setUp(g)
	g.addPlayerCounters(p, CounterKindPoison, n)
}

// GetCounters has the player get n counters of the kind through the rules that apply to them, as if a spell or ability had given them.
func GetCounters(g *Game, p PlayerID, kind CounterKind, n int) {
	setUp(g)
	g.giveCounters(p, p, model.CountersOf(kind, n))
}

// PlayerCounters returns how many counters of the kind the player has.
func PlayerCounters(g *Game, p PlayerID, kind CounterKind) int {
	return g.players[p].counters.Of(kind)
}

// DealCommanderDamage records n combat damage dealt to player p by the commander, as if it had dealt it earlier in the game.
// It changes no life total: only the count toward 21 (903.10a).
func DealCommanderDamage(g *Game, p PlayerID, commander CardID, n int) {
	setUp(g)
	g.players[p].addCommanderDamage(commander, n)
}

// PutCounters puts n counters of the kind on the object, as if a spell or ability had put them there.
func PutCounters(g *Game, id ObjectID, kind CounterKind, n int) {
	setUp(g)
	g.addCounters(id, kind, n)
}

// ExilePermanent exiles the permanent, as if a spell or ability had exiled it.
func ExilePermanent(g *Game, id ObjectID) {
	setUp(g)
	g.move(zoneMove{id: id, enters: objectState{zone: zoneExile}})
}

// PerformStateBasedActions checks state-based actions once and performs those that apply (704.3), as the game does before a player would receive priority.
func PerformStateBasedActions(g *Game) {
	_ = g.act(func(g *Game) error { // it fails only while the game waits for a choice
		g.performStateBasedActions()
		return nil
	})
}

// ReturnFromExile returns the card from exile to the battlefield under its owner's control, as if a spell or ability had returned it, and returns the permanent it becomes.
func ReturnFromExile(g *Game, id ObjectID) ObjectID {
	setUp(g)
	return g.move(zoneMove{id: id, enters: objectState{zone: zoneBattlefield, controller: g.owner(id)}}).Became
}

// PutInGraveyard puts a new card the player owns into their graveyard, as if it had been put there earlier in the game.
func PutInGraveyard(g *Game, p PlayerID, name string) {
	setUp(g)
	g.putCard(g.newCard(mustLookupCard(g, name), p, false), zoneGraveyard, p)
}

// BeginUpkeep has the abilities that trigger at the beginning of player 0's upkeep trigger, forgetting those that triggered before.
func BeginUpkeep(g *Game) {
	setUp(g)
	g.pending = g.pending[:0]
	g.record(model.StepBegan{Step: StepUpkeep, Active: 0})
}

// PutIntoGraveyard moves the permanent to its owner's graveyard and returns what has the abilities that trigger on that trigger again, forgetting those that triggered before.
func PutIntoGraveyard(g *Game, id ObjectID) (again func()) {
	setUp(g)
	left := g.move(zoneMove{id: id, enters: objectState{zone: zoneGraveyard}})
	return func() {
		g.pending = g.pending[:0]
		g.beginSimultaneous()
		g.record(left)
		g.record(model.EnteredZone{Object: left.Became, Was: id, From: left.From, To: left.To})
		g.endSimultaneous()
	}
}

// Simultaneously has what the function does happen at once, as one event.
func Simultaneously(g *Game, do func()) {
	setUp(g)
	g.beginSimultaneous()
	do()
	g.endSimultaneous()
}

// Draw has the player draw a card.
func Draw(g *Game, p PlayerID) {
	setUp(g)
	g.draw(p)
}

// ReturnToHand returns the object to its owner's hand, as if a spell or ability had returned it.
func ReturnToHand(g *Game, id ObjectID) {
	setUp(g)
	g.move(zoneMove{id: id, enters: objectState{zone: zoneHand}})
}

// Resolving returns what has the named card's spell ability resolve as the ability of an object on the stack, then a player receive priority.
func Resolving(g *Game, name string) (again func()) {
	ability := spellAbilityIn(valuesAs(&mustLookupCard(g, name).face, mvOwn))
	source, n := g.battlefield[0], len(g.objects)
	resolve := func(g *Game) error { //nolint:unparam // an act
		g.objects = g.objects[:n] // the object it was is forgotten, so that the game doesn't grow
		id := g.putAbility(source, ability, 0)
		g.objects[id].modes = []int{0}
		g.resolveTop()
		return nil
	}
	return func() { _ = g.act(resolve) }
}

// CastDuring has the controller of the spell or ability resolving cast the card, without paying its mana cost, as it would direct them to (608.2g),
// with the choices of a spell without modes or targets, and without being asked whether they do.
func CastDuring(ctx model.Ctx, id ObjectID) {
	r, ok := ctx.(*resolution)
	if !ok {
		panic("the Ctx isn't the engine's") //nolint:forbidigo // a bug in the test
	}
	mode := castMode{duringResolution: true, granted: r.freeCast(id, model.AtLeast(0))}
	if err := r.g.castSpell(r.you, id, CastChoices{Way: CastWay{AlternativeCost: model.AlternativeCostKindWithoutPayingManaCost}}, mode); err != nil {
		panic("casting during a resolution: " + err.Error()) //nolint:forbidigo // a bug in the test
	}
}

// AtOnce has what the function does happen at once, as one event, as the spell or ability resolves.
func AtOnce(ctx model.Ctx, do func()) {
	r, ok := ctx.(*resolution)
	if !ok {
		panic("the Ctx isn't the engine's") //nolint:forbidigo // a bug in the test
	}
	r.g.beginSimultaneous()
	do()
	r.g.endSimultaneous()
}

// KeepEvery has the game keep itself every so many acts.
func KeepEvery(g *Game, acts int) { g.actsKept = acts }

// Fingerprint says all the game has come to.
func Fingerprint(g *Game) string { return string(g.fingerprint(nil)) }

// CostLife returns the life the cost has its controller pay with X at 0.
func CostLife(c Cost) int { return c.life(0) }

// ColorIdentity returns the color identity of the named card (903.4).
func ColorIdentity(g *Game, name string) model.Colors { return mustLookupCard(g, name).ColorIdentity() }

// HasKeyword reports whether the object has the keyword, as the layers make it.
func HasKeyword(g *Game, id ObjectID, k Keyword) bool { return read(g, id).Keywords.Has(k) }

// PutCardOntoBattlefield puts a new card of the definition, which the catalog needn't hold, onto the battlefield under the player's control,
// and returns the permanent it becomes; see [PutCardInHand].
func PutCardOntoBattlefield(g *Game, p PlayerID, card *model.OracleCard) ObjectID {
	setUp(g)
	id := g.putCard(g.newCard(mustCheck(card), p, false), zoneBattlefield, p)
	g.objects[id].enteredTurn = 0
	settled(g)
	return id
}

// GiveUntilEndOfTurn has the object gain the keywords until end of turn, as the resolution of a spell would (613.1f).
func GiveUntilEndOfTurn(g *Game, id ObjectID, keywords KeywordSet) {
	setUp(g)
	g.create(id, g.controller(id), model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{id}, Mods: []model.Mod{model.AddKeywords{Keywords: keywords}}})
}

// ManaValue returns the object's mana value (202.3), as a card sees it.
func ManaValue(g *Game, id ObjectID) int { return read(g, id).ManaValue }

// AllowFromGraveyard gives player p, for the turn, "You may cast spells from your graveyard" for the spells the filter covers:
// a rule a test needs that no card of the catalog has.
func AllowFromGraveyard(g *Game, p PlayerID, spells model.CastFilter) {
	setUp(g)
	g.create(0, p, model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{From: zoneGraveyard, Spells: spells}}}})
}

// CanBegin returns why player p can't begin to cast the card now, in any way (601.3), or nil if they can: what [Game.Actions] lists its casts from.
func CanBegin(g *Game, p PlayerID, id ObjectID) error {
	_, err := g.canBegin(newCastCtx(p, id))
	return err
}

// HasType reports whether the object has the card type, as the layers make it.
func HasType(g *Game, id ObjectID, t CardType) bool { return read(g, id).Types.Has(t) }

// Colors returns the object's colors (105.2), as a card sees it.
func Colors(g *Game, id ObjectID) model.Colors { return read(g, id).Colors }

// HasSubtype reports whether the object has the subtype, as the layers make it.
func HasSubtype(g *Game, id ObjectID, subtype string) bool { return read(g, id).Subtypes.Has(subtype) }

// read returns the object as [Game.Object] reads it, of which HasKeyword, ManaValue, HasType, Colors and HasSubtype read one attribute each until the tests read it themselves (#248).
func read(g *Game, id ObjectID) Object {
	o, _ := g.Object(id)
	return o
}

// ObjectAsSeen returns the object as a card sees it, through its owner's view: what [model.View.Object] returns.
func ObjectAsSeen(g *Game, id ObjectID) model.Object { return g.view(id, g.owner(id)).Object(id) }

// Attach has a spell or ability attach the Aura or Equipment to the object (701.3a), and reports whether it moved.
func Attach(g *Game, id, to ObjectID) bool {
	setUp(g)
	return g.attach(id, to)
}

// TransformPermanent transforms the permanent, as if a spell or ability had, and returns the permanents that did.
func TransformPermanent(g *Game, id ObjectID) []ObjectID {
	setUp(g)
	var transformed []ObjectID
	_ = g.act(func(g *Game) error {
		transformed = nil // an act may be done again to be checked (Config.Verify)
		if g.transform(id) {
			transformed = []ObjectID{id}
		}
		g.retainPriority() // the abilities that triggered go on the stack
		return nil
	})
	return transformed
}

// CommanderName returns the name of the card.
func CommanderName(g *Game, c CardID) string { return g.cards[c].entry.Name }

// Create has a spell or ability of the object, whose controller is player you, create the continuous effect, as a resolution would ([model.Ctx.Create]).
// It is a setup, by no act of a player: see [setUp].
func Create(g *Game, source ObjectID, you PlayerID, until model.Duration, c model.Continuous) {
	setUp(g)
	g.create(source, you, until, c)
}

// EffectsAbout returns how many of the continuous effects a game stores have the object among their objects, in the scope of one of their rules (611.2c), or among the Affected of one of their replacement effects:
// the store is the only vantage point on a claim that it keeps no effect about an object that has ceased to exist (400.7).
func EffectsAbout(g *Game, id ObjectID) int {
	n := 0
	for _, e := range g.effects {
		about := slices.Contains(e.objects, id)
		for _, r := range e.rules {
			if these, ok := r.Scope.(model.TheseObjects); ok && slices.Contains(these, id) {
				about = true
			}
		}
		for _, r := range e.replacements {
			if slices.Contains(r.Affected, id) {
				about = true
			}
		}
		if about {
			n++
		}
	}
	return n
}

// Goads returns the players of the goaded designations the game stores for the object, one for each entry, so that a duplicate shows (701.15d):
// a second goad by the same player ends at the same moment as the first, so no answer of the game tells the entry from its twin.
func Goads(g *Game, id ObjectID) []PlayerID {
	var by []PlayerID
	for _, d := range g.designations {
		if d.kind == designationGoaded && d.holder == id {
			by = append(by, d.by)
		}
	}
	return by
}

// ManaAbilityKeys returns how many mana abilities the object has, and how many distinct instances (abilityKey) they are (113.2c, 607.5).
func ManaAbilityKeys(g *Game, id ObjectID) (total, distinct int) {
	keys := map[abilityKey]bool{}
	for _, h := range g.characteristics(id).abilities {
		if _, ok := h.def.(*manaDef); ok {
			total++
			keys[h.key] = true
		}
	}
	return total, len(keys)
}

// ActivationOptions returns what player p can choose as they activate the ability of the index among the permanent's abilities, as [Game.CastOptions] does for a spell (602.2b, 601.2b-c)
// with the value of X in choices: its modes with their targets, and what they can name for its cost, the permanents to tap or to sacrifice (118.3, 701.21a).
// It returns none for an index that isn't an activated ability. The agent of simulation_test.go chooses with it; a simulator in a package of its own would have it in the API (#199).
func ActivationOptions(g *Game, p PlayerID, id ObjectID, ability int, choices CastChoices) Options {
	a := activatedAt(g.characteristics(id), ability)
	if a == nil {
		return Options{}
	}
	v := g.view(id, p)
	v.x = choices.X
	o := g.options(a.announcement(nil), v, 0)
	o.Paid = slices.Concat(g.tapCandidates(p, id, a.cost), g.sacrificeCandidates(p, id, a.cost))
	return o
}

// CostHasX reports whether the cost has X in it, as the player may choose its value (107.3a).
func CostHasX(c Cost) bool { return c.hasX() }

// Blocks returns the blocks player p may declare, each an untapped creature they control on a creature attacking them that the restrictions in force let it block (509.1a-b),
// in the order of the attacks, as [Game.blockError] allows them one by one. A declaration of some of them must still give each attacker as many blockers as it needs (702.111b).
// The agent of simulation_test.go chooses among them; a simulator in a package of its own would have it in the API (#199).
func Blocks(g *Game, p PlayerID) []Block {
	in := g.combatRulesInForce()
	var blocks []Block
	for _, a := range g.combat.attacks {
		if a.Defender != p {
			continue
		}
		for _, id := range g.permanentsControlledBy(p) {
			if b := (Block{Blocker: id, Attacker: a.Attacker}); g.blockError(&in, p, b) == nil {
				blocks = append(blocks, b)
			}
		}
	}
	return blocks
}
