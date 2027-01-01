package engine

import (
	"errors"
	"slices"

	"mtg-engine/engine/internal/attaching"
	"mtg-engine/engine/internal/counters"
	"mtg-engine/engine/internal/doublefaced"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/libraries"
	"mtg-engine/engine/internal/lifechange"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/permanents"
	"mtg-engine/engine/internal/priority"
	"mtg-engine/engine/internal/statebased"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/engine/spellcast"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// CheckKind returns the kind of what a game's checks told ([Checks.Report]), for the tests' own report, which tells the first of each kind and counts the others.
func CheckKind(err error) string {
	switch {
	case errors.Is(err, errRecomputed):
		return "recomputed"
	case errors.Is(err, errUnsettled):
		return "unsettled"
	case errors.Is(err, ErrNotDeterministic):
		return "not deterministic"
	case errors.Is(err, ErrIllegalChoice):
		return "illegal choice"
	case errors.Is(err, ErrUnseenOption):
		return "unseen option"
	default:
		return "card data"
	}
}

// Scenario setup for the black-box tests: these put a game in a given state without playing up to it.

// setUp has the game be set up as it is about to be, by no act of a player: the acts before can't be done again from there.
func setUp(g *Game) { g.driver.journal = journal{} }

// settled has the game settle, as it does once any act changes what the layers read: a helper that puts a permanent by hand calls it, so that the game is settled as the test's acts begin.
func settled(g *Game) {
	g.world.Batch.Begin()
	g.world.End((*asks)(g))
}

// mustLookupCard returns the definition of the named card, which a test names by a constant.
func mustLookupCard(g *Game, name string) *cardtext.Entry {
	def, ok := g.catalog.lookup(name)
	if !ok {
		panic("test names a card the catalog doesn't hold: " + name) //nolint:forbidigo // a static-arg Must helper of the test bridges: a misspelt card name is a bug in the test
	}
	return def
}

// EmptyLibrary removes every card from the player's library, as if they had drawn them all earlier in the game.
func EmptyLibrary(g *Game, p model.PlayerID) {
	setUp(g)
	for _, id := range slices.Clone(g.world.Objects.Library(p)) {
		zonechange.RemoveObject(&g.world, (*asks)(g), id)
	}
}

// PutOnTopOfLibrary puts new cards the player owns on their library one at a time, so the last one given ends up on top.
func PutOnTopOfLibrary(g *Game, p model.PlayerID, cards ...string) {
	setUp(g)
	for _, name := range cards {
		zonechange.PutCard(&g.world, g.world.Objects.NewCard(mustLookupCard(g, name), p, false), model.ZoneLibrary, p)
	}
}

// ExtendCatalog returns a new catalog of the catalog's cards and those given, only the latter checked.
func ExtendCatalog(c *Catalog, cards ...*model.OracleCard) (*Catalog, error) {
	return c.with(cards...)
}

// PutCardInHand puts a new card of the definition, which the catalog needn't hold, into the player's hand, and returns the object it becomes:
// a test gives it the abilities the rule it checks needs, which no card of the catalog may have.
// It panics if the definition is malformed ([model.OracleCard.Check]), as a catalog would reject it.
func PutCardInHand(g *Game, p model.PlayerID, card *model.OracleCard) model.ObjectID {
	setUp(g)
	return zonechange.PutCard(&g.world, g.world.Objects.NewCard(mustCheck(card), p, false), model.ZoneHand, p)
}

// mustCheck returns the entry of a card a test puts into the game without the catalog, and panics if it is malformed ([model.OracleCard.Check]) or has a triggered ability
// that functions in a hand or library, as a catalog would reject it: the helpers that take one have no [testing.TB] to fail.
func mustCheck(card *model.OracleCard) *cardtext.Entry {
	if _, err := NewCatalog(card); err != nil {
		panic("malformed test card: " + err.Error()) //nolint:forbidigo // a Must helper of the tests: a malformed test card is a bug in the test
	}
	return cardtext.Compile(card)
}

// PutCommanderInCommandZone puts a new card of the definition, which the catalog needn't hold, into the player's command zone as a commander they own (903.6),
// and returns the object it becomes; see [PutCardInHand].
func PutCommanderInCommandZone(g *Game, p model.PlayerID, card *model.OracleCard) model.ObjectID {
	setUp(g)
	return zonechange.PutCard(&g.world, g.world.Objects.NewCard(mustCheck(card), p, true), model.ZoneCommand, p)
}

// PutCommanderOnTopOfLibrary puts a new commander the player owns, as the named card, on top of their library (903.3), and returns the object it becomes.
func PutCommanderOnTopOfLibrary(g *Game, p model.PlayerID, name string) model.ObjectID {
	setUp(g)
	return zonechange.PutCard(&g.world, g.world.Objects.NewCard(mustLookupCard(g, name), p, true), model.ZoneLibrary, p)
}

// PutInHand puts new cards the player owns into their hand and returns the objects they become.
func PutInHand(g *Game, p model.PlayerID, cards ...string) []model.ObjectID {
	setUp(g)
	ids := make([]model.ObjectID, 0, len(cards))
	for _, name := range cards {
		ids = append(ids, zonechange.PutCard(&g.world, g.world.Objects.NewCard(mustLookupCard(g, name), p, false), model.ZoneHand, p))
	}
	return ids
}

// NewGameWithoutOpeningHands is [NewGame] for a game whose players don't draw an opening hand nor take mulligans, which begins as the first turn does: most tests are about a rule later in the game,
// and a hand of seven cards is in their way. It is as if every player had put their opening hand back.
func NewGameWithoutOpeningHands(cfg Config, decks []Deck) (*Game, error) {
	g, err := newGame(cfg, decks)
	if err != nil {
		return nil, err
	}
	return g, g.act(beginningFirstTurn{})
}

// beginningFirstTurn is the act of [NewGameWithoutOpeningHands].
type beginningFirstTurn struct{}

func (beginningFirstTurn) do(g *Game) error {
	priority.BeginStep(&g.world, (*asks)(g), model.StepUntap)
	return nil
}

// SetFormat changes the game's format, and the life total of each player to the one the format starts them with, as if the game had started as that format
// without the check of its commanders.
func SetFormat(g *Game, f model.Format) {
	setUp(g)
	g.format = f
	for p := range g.world.Players.Count() {
		g.world.Players.StartWithLife(p, f.StartingLife(int(g.world.Players.Count())))
	}
}

// PutOntoBattlefield puts a new card the player owns onto the battlefield under their control, untapped, and returns the permanent it becomes.
func PutOntoBattlefield(g *Game, p model.PlayerID, name string) model.ObjectID {
	return PutOntoBattlefieldOwnedBy(g, p, p, name)
}

// PutOntoBattlefieldOwnedBy puts a new card the owner owns onto the battlefield, untapped, under the controller's control, and returns the permanent it becomes.
// It is as if the controller had cast the owner's card before the game began, so that no control-changing effect gives it to them (110.2)
// and they have controlled it continuously since their most recent turn began (302.6).
func PutOntoBattlefieldOwnedBy(g *Game, owner, controller model.PlayerID, name string) model.ObjectID {
	setUp(g)
	id := zonechange.PutCard(&g.world, g.world.Objects.NewCard(mustLookupCard(g, name), owner, false), model.ZoneBattlefield, controller)
	g.world.Objects.SetControlledSinceTurn(id, 0)
	g.world.Objects.SetEnteredBeforeTheGame(id)
	settled(g)
	return id
}

// PutTokenOntoBattlefield puts a token that is as the named card onto the battlefield under the player's control, as an effect would create it (111.1), and returns the permanent it is.
// TODO(#262): take the token's definition: the tests name the Treasure token here, and put it in their catalog as a card.
func PutTokenOntoBattlefield(g *Game, p model.PlayerID, name string) model.ObjectID {
	return putToken(g, p, mustLookupCard(g, name))
}

// PutTokenCopyOntoBattlefield puts a token that is a copy of the named card onto the battlefield under the player's control, with the card's copiable values
// (707.2), and returns the permanent it is.
func PutTokenCopyOntoBattlefield(g *Game, p model.PlayerID, name string) model.ObjectID {
	return putToken(g, p, cardtext.CompileCopy(mustLookupCard(g, name).Face.CopiableValues))
}

// putToken puts a token of the definition onto the battlefield under the player's control, whose entering is recorded.
func putToken(g *Game, p model.PlayerID, def *cardtext.Entry) model.ObjectID {
	setUp(g)
	c := g.world.Objects.NewCard(def, p, false)
	g.world.Objects.MarkToken(c)
	id := zonechange.PutCard(&g.world, c, model.ZoneBattlefield, p)
	g.world.Record(model.EnteredZone{Object: id, To: model.ZoneBattlefield}, (*asks)(g))
	return id
}

// PutCommanderOntoBattlefield moves the owner's commander from their command zone onto the battlefield, untapped, under the controller's control,
// and returns the permanent it becomes; see [PutOntoBattlefieldOwnedBy].
func PutCommanderOntoBattlefield(g *Game, owner, controller model.PlayerID) model.ObjectID {
	setUp(g)
	commander := g.world.Objects.CommandZone(owner)[0]
	id := zonechange.Move(&g.world, (*asks)(g), objects.ZoneChange{ID: commander, Enters: layers.ObjectState{Zone: model.ZoneBattlefield, Controller: controller}}).Became
	g.world.Objects.SetControlledSinceTurn(id, 0)
	g.world.Objects.SetEnteredBeforeTheGame(id)
	return id
}

// AddMana puts one mana of the color in the player's mana pool, as if they had activated a mana ability earlier in the step.
func AddMana(g *Game, p model.PlayerID, c model.Color) {
	setUp(g)
	var mana model.Mana
	mana[c]++
	g.world.Players.AddMana(p, mana, model.ManaTerms{}, 0)
}

// SetLife sets the player's life total, as if they had gained or lost life earlier in the game.
func SetLife(g *Game, p model.PlayerID, life int) {
	setUp(g)
	if delta := life - g.world.Players.Life(p); delta >= 0 {
		lifechange.Gain(&g.world, (*asks)(g), p, delta)
	} else {
		lifechange.Lose(&g.world, (*asks)(g), p, -delta)
	}
}

// Tap taps the permanent, as if it had been tapped earlier in the turn.
func Tap(g *Game, id model.ObjectID) {
	setUp(g)
	permanents.SetTapped(&g.world, (*asks)(g), id, true)
}

// Untap untaps the permanent, as if an effect had untapped it earlier in the turn.
func Untap(g *Game, id model.ObjectID) {
	setUp(g)
	permanents.SetTapped(&g.world, (*asks)(g), id, false)
}

// GivePoisonCounters gives the player n poison counters, as if a source with infect or toxic had dealt them damage earlier in the game.
func GivePoisonCounters(g *Game, p model.PlayerID, n int) {
	setUp(g)
	counters.AddToPlayer(&g.world, (*asks)(g), p, model.CounterKindPoison, n)
}

// GetCounters has the player get n counters of the kind through the rules that apply to them, as if a spell or ability had given them.
func GetCounters(g *Game, p model.PlayerID, kind model.CounterKind, n int) {
	setUp(g)
	counters.Give(&g.world, (*asks)(g), p, p, model.CountersOf(kind, n))
}

// PlayerCounters returns how many counters of the kind the player has.
func PlayerCounters(g *Game, p model.PlayerID, kind model.CounterKind) int {
	return g.world.Players.Counters(p).Of(kind)
}

// MarkDamage marks n damage on the permanent, as if it had been dealt to it earlier, for the next check of state-based actions to see.
func MarkDamage(g *Game, id model.ObjectID, n int) {
	setUp(g)
	g.world.Objects.MarkDamage(id, n)
}

// DealCommanderDamage records n combat damage dealt to player p by the commander, as if it had dealt it earlier in the game.
// It changes no life total: only the count toward 21 (903.10a).
func DealCommanderDamage(g *Game, p model.PlayerID, commander model.CardID, n int) {
	setUp(g)
	g.world.Players.AddCommanderDamage(p, commander, n)
}

// PutCounters puts n counters of the kind on the object, as if a spell or ability had put them there.
func PutCounters(g *Game, id model.ObjectID, kind model.CounterKind, n int) {
	setUp(g)
	counters.Add(&g.world, (*asks)(g), id, kind, n)
}

// ExilePermanent exiles the permanent, as if a spell or ability had exiled it.
func ExilePermanent(g *Game, id model.ObjectID) {
	setUp(g)
	zonechange.Move(&g.world, (*asks)(g), objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneExile}})
}

// PerformStateBasedActions performs state-based actions until none applies or the game is over (704.3, 104.1), as the game does before a player would receive priority.
func PerformStateBasedActions(g *Game) {
	_ = g.act(performingStateBasedActions{}) // it fails only while the game waits for a choice
}

// performingStateBasedActions is the act of [PerformStateBasedActions].
type performingStateBasedActions struct{}

func (performingStateBasedActions) do(g *Game) error {
	statebased.PerformUntilNone(&g.world, (*asks)(g))
	return nil
}

// ReturnFromExile returns the card from exile to the battlefield under its owner's control, as if a spell or ability had returned it, and returns the permanent it becomes.
func ReturnFromExile(g *Game, id model.ObjectID) model.ObjectID {
	setUp(g)
	return zonechange.Move(&g.world, (*asks)(g), objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneBattlefield, Controller: g.world.Objects.Owner(id)}}).Became
}

// PutInGraveyard puts a new card the player owns into their graveyard, as if it had been put there earlier in the game.
func PutInGraveyard(g *Game, p model.PlayerID, name string) {
	setUp(g)
	zonechange.PutCard(&g.world, g.world.Objects.NewCard(mustLookupCard(g, name), p, false), model.ZoneGraveyard, p)
}

// BeginUpkeep has the abilities that trigger at the beginning of player 0's upkeep trigger, forgetting those that triggered before.
func BeginUpkeep(g *Game) {
	setUp(g)
	g.triggers.ForgetBetween(&g.world, 0, g.triggers.WaitingCount())
	g.world.Record(model.StepBegan{Step: model.StepUpkeep, Active: 0}, (*asks)(g))
}

// PutIntoGraveyard moves the permanent to its owner's graveyard and returns what has the abilities that trigger on that trigger again, forgetting those that triggered before.
func PutIntoGraveyard(g *Game, id model.ObjectID) (again func()) {
	setUp(g)
	left := zonechange.Move(&g.world, (*asks)(g), objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneGraveyard}})
	return func() {
		g.triggers.ForgetBetween(&g.world, 0, g.triggers.WaitingCount())
		g.world.Batch.Begin()
		g.world.Record(left, (*asks)(g))
		g.world.Record(model.EnteredZone{Object: left.Became, Was: id, From: left.From, To: left.To}, (*asks)(g))
		g.world.End((*asks)(g))
	}
}

// Simultaneously has what the function does happen at once, as one event.
func Simultaneously(g *Game, do func()) {
	setUp(g)
	g.world.Batch.Begin()
	do()
	g.world.End((*asks)(g))
}

// Draw has the player draw a card.
func Draw(g *Game, p model.PlayerID) {
	setUp(g)
	libraries.Draw(&g.world, (*asks)(g), p, nil)
}

// ReturnToHand returns the object to its owner's hand, as if a spell or ability had returned it.
func ReturnToHand(g *Game, id model.ObjectID) {
	setUp(g)
	zonechange.Move(&g.world, (*asks)(g), objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneHand}})
}

// Resolving returns what has the named card's spell ability resolve as the ability of an object on the stack, then a player receive priority.
func Resolving(g *Game, name string) (again func()) {
	ability := spellAbilityIn(layers.ValuesAs(&mustLookupCard(g, name).Face, layers.MVOwn))
	resolve := resolvingAbility{source: g.world.Objects.Battlefield()[0], ability: ability, ids: g.world.Objects.IDs()}
	return func() { _ = g.act(resolve) }
}

// resolvingAbility is the act of [Resolving].
type resolvingAbility struct {
	source  model.ObjectID
	ability *cardtext.SpellDef
	ids     model.ObjectID // the first object made after [Resolving]
}

func (a resolvingAbility) do(g *Game) error {
	g.world.Objects.ForgetFrom(a.ids) // the object it was is forgotten, so that the game doesn't grow
	id := zonechange.PutAbility(&g.world, a.source, a.ability, 0)
	g.world.Objects.SetChoices(id, []int{0}, nil, nil)
	g.stackResolving.ResolveTop(&g.world, (*asks)(g))
	return nil
}

// CastDuring has the controller of the spell or ability resolving cast the card, without paying its mana cost, as it would direct them to (608.2g),
// with the choices of a spell without modes or targets, and without being asked whether they do.
func CastDuring(ctx model.Ctx, id model.ObjectID) {
	r, ok := ctx.(*resolution)
	if !ok {
		panic("the Ctx isn't the engine's") //nolint:forbidigo // a bug in the test
	}
	granted := r.instructed(r.you, id, model.CastPermission{Spells: model.AnySpell, Instead: model.WithoutPayingManaCost()})
	if _, err := r.g.casting.Cast(&r.g.world, (*asks)(r.g), r.you, id, granted, spellcast.Proposal{Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindWithoutPayingManaCost}}, spellcast.Announced{}); err != nil {
		panic("casting during a resolution: " + err.Error()) //nolint:forbidigo // a bug in the test
	}
}

// AtOnce has what the function does happen at once, as one event, as the spell or ability resolves.
func AtOnce(ctx model.Ctx, do func()) {
	r, ok := ctx.(*resolution)
	if !ok {
		panic("the Ctx isn't the engine's") //nolint:forbidigo // a bug in the test
	}
	r.g.world.Batch.Begin()
	do()
	r.g.world.End((*asks)(r.g))
}

// KeepEvery has the game keep itself every so many acts.
func KeepEvery(g *Game, acts int) { g.driver.actsKept = acts }

// ColorIdentity returns the color identity of the named card (903.4).
func ColorIdentity(g *Game, name string) model.Colors { return mustLookupCard(g, name).ColorIdentity }

// ColorIdentityOfObject returns the color identity kept for what represents the object, none for what is no card (903.4, 108.2b).
func ColorIdentityOfObject(g *Game, id model.ObjectID) model.Colors {
	return g.world.Objects.Entry(id).ColorIdentity
}

// HasKeyword reports whether the object has the keyword, as the layers make it.
func HasKeyword(g *Game, id model.ObjectID, k model.Keyword) bool { return read(g, id).Keywords.Has(k) }

// PutCardOntoBattlefield puts a new card of the definition, which the catalog needn't hold, onto the battlefield under the player's control,
// and returns the permanent it becomes; see [PutCardInHand].
func PutCardOntoBattlefield(g *Game, p model.PlayerID, card *model.OracleCard) model.ObjectID {
	setUp(g)
	id := zonechange.PutCard(&g.world, g.world.Objects.NewCard(mustCheck(card), p, false), model.ZoneBattlefield, p)
	g.world.Objects.SetControlledSinceTurn(id, 0)
	g.world.Objects.SetEnteredBeforeTheGame(id)
	settled(g)
	return id
}

// GiveUntilEndOfTurn has the object gain the keywords until end of turn, as the resolution of a spell would (613.1f).
func GiveUntilEndOfTurn(g *Game, id model.ObjectID, keywords model.KeywordSet) {
	setUp(g)
	g.world.Effects.Create(&g.world, (*asks)(g), id, g.controller(id), model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{id}, Mods: []model.Mod{model.AddKeywords{Keywords: keywords}}})
}

// ManaValue returns the object's mana value (202.3), as a card sees it.
func ManaValue(g *Game, id model.ObjectID) int { return read(g, id).ManaValue }

// AllowFromGraveyard gives player p, for the turn, "You may cast spells from your graveyard" for the spells the filter covers:
// a rule a test needs that no card of the catalog has.
func AllowFromGraveyard(g *Game, p model.PlayerID, spells model.CastFilter) {
	setUp(g)
	g.world.Effects.Create(&g.world, (*asks)(g), 0, p, model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{From: model.ZoneGraveyard, Spells: spells}}}})
}

// CanBegin returns why player p can't begin to cast the card now, in any way (601.3), or nil if they can: what [Game.Actions] lists its casts from.
func CanBegin(g *Game, p model.PlayerID, id model.ObjectID) error {
	_, err := g.casting.CanBegin(&g.world, (*asks)(g), p, id, nil)
	return err
}

// HasType reports whether the object has the card type, as the layers make it.
func HasType(g *Game, id model.ObjectID, t model.CardType) bool { return read(g, id).Types.Has(t) }

// Colors returns the object's colors (105.2), as a card sees it.
func Colors(g *Game, id model.ObjectID) model.Colors { return read(g, id).Colors }

// HasSubtype reports whether the object has the subtype, as the layers make it.
func HasSubtype(g *Game, id model.ObjectID, subtype string) bool {
	return read(g, id).Subtypes.Has(subtype)
}

// read returns the object as [Game.Object] reads it, of which HasKeyword, ManaValue, HasType, Colors and HasSubtype read one attribute each until the tests read it themselves (#248).
func read(g *Game, id model.ObjectID) Object {
	o, _ := g.Object(id)
	return o
}

// ObjectAsSeen returns the object as a card sees it, through its owner's view: what [model.View.Object] returns.
func ObjectAsSeen(g *Game, id model.ObjectID) model.Object {
	return g.view(id, g.world.Objects.Owner(id)).Object(id)
}

// Attach has a spell or ability attach the Aura or Equipment to the object (701.3a), and reports whether it moved.
func Attach(g *Game, id, to model.ObjectID) bool {
	setUp(g)
	return attaching.Attach(&g.world, (*asks)(g), id, to)
}

// ForceAttachedTo has the permanent attached to the object, though it can't be: no game of the catalog has one attached to a phased-out permanent
// that leaves in the check of state-based actions that finds it.
func ForceAttachedTo(g *Game, id, to model.ObjectID) {
	setUp(g)
	g.world.Objects.SetAttachedTo(id, to)
	g.world.Layers.Changed()
	settled(g)
}

// TransformPermanent transforms the permanent, as if a spell or ability had, and returns the permanents that did.
func TransformPermanent(g *Game, id model.ObjectID) []model.ObjectID {
	setUp(g)
	var transformed []model.ObjectID
	_ = g.act(transforming{permanent: id, transformed: &transformed})
	return transformed
}

// transforming is the act of [TransformPermanent], which tells in transformed the permanents that did.
type transforming struct {
	permanent   model.ObjectID
	transformed *[]model.ObjectID
}

func (a transforming) do(g *Game) error {
	*a.transformed = nil // an act may be done again to be checked (Checks.Replay)
	if doublefaced.Transform(&g.world, (*asks)(g), a.permanent) {
		*a.transformed = []model.ObjectID{a.permanent}
	}
	priority.Retain(&g.world, (*asks)(g)) // the abilities that triggered go on the stack
	return nil
}

// Create has a spell or ability of the object, whose controller is player you, create the continuous effect, as a resolution would ([model.Ctx.Create]).
// It is a setup, by no act of a player: see [setUp].
func Create(g *Game, source model.ObjectID, you model.PlayerID, until model.Duration, c model.Continuous) {
	setUp(g)
	g.world.Effects.Create(&g.world, (*asks)(g), source, you, until, c)
}

// BecomeCopy has an ability of the permanent make it become a copy of the other until the point, as a resolution would ([model.Ctx.BecomeCopy]).
// It is a setup, by no act of a player: see [setUp].
func BecomeCopy(g *Game, until model.Duration, permanent, of model.ObjectID) {
	setUp(g)
	r := &resolution{view: *g.viewOf(permanent), object: permanent}
	r.BecomeCopy(until, permanent, of, nil)
}

// EffectsAbout returns how many of the continuous effects a game stores have the object among their objects, in the scope of one of their rules (611.2c), or among the Affected of one of their replacement effects:
// the store is the only vantage point on a claim that it keeps no effect about an object that has ceased to exist (400.7).
func EffectsAbout(g *Game, id model.ObjectID) int {
	about := map[cardtext.EffectID]bool{}
	for i := range g.world.Effects.Count() {
		if e := g.world.Effects.Layered(i); slices.Contains(e.Objects, id) {
			about[e.ID] = true
		}
	}
	for i := range g.world.Effects.Count() {
		e, _ := g.world.Effects.RulesEffect(i)
		for _, r := range e.Mods {
			if these, ok := r.Scope.(model.TheseObjects); ok && slices.Contains(these, id) {
				about[e.Ref.Effect] = true
			}
		}
	}
	for _, r := range g.world.Effects.AppendReplacements(nil) {
		if slices.Contains(r.Affected, id) {
			about[r.InForce.From] = true
		}
	}
	return len(about)
}

// written is a fingerprint writer that keeps the numbers a mechanic writes, by the part whose line they are on: what a test reads of the state the mechanic keeps.
type written struct {
	part string
	nums map[string][]int
}

func newWritten() *written { return &written{nums: map[string][]int{}} }

func (w *written) Num(n int)                                  { w.nums[w.part] = append(w.nums[w.part], n) }
func (w *written) Line(part string)                           { w.part = part }
func (w *written) LineOf(part string, _ int)                  { w.part = part }
func (*written) Flag(bool)                                    {}
func (*written) SeenBy(model.ObjectID, model.PlayerID)        {}
func (*written) ObjectIDs([]model.ObjectID)                   {}
func (*written) Scope(model.Scope)                            {}
func (*written) Object(*model.Object)                         {}
func (*written) Parts(*cardtext.Parts)                        {}
func (*written) Rules([]model.ScopedRulesMod)                 {}
func (*written) ScopedReplacements([]model.ScopedReplacement) {}

// ManaAbilityKeys returns how many mana abilities the object has, and how many distinct instances (cardtext.AbilityKey) they are (113.2c, 607.5).
func ManaAbilityKeys(g *Game, id model.ObjectID) (total, distinct int) {
	keys := map[cardtext.AbilityKey]bool{}
	for _, ab := range g.characteristics(id).Abilities {
		if _, ok := ab.Def.(*cardtext.ManaDef); ok {
			total++
			keys[ab.Key] = true
		}
	}
	return total, len(keys)
}

// AbilityAt returns the name of the ability of the index among those of the object, as [Action.Ability] has it; the zero one, which names none, past them.
func AbilityAt(g *Game, id model.ObjectID, i int) model.AbilityID {
	if _, ok := g.Object(id); !ok {
		return model.AbilityID{}
	}
	abilities := g.characteristics(id).Abilities
	if i < 0 || i >= len(abilities) {
		return model.AbilityID{}
	}
	return abilities[i].ID()
}

// AbilityIndex returns the index among the abilities of the object of the one named.
func AbilityIndex(g *Game, id model.ObjectID, ability model.AbilityID) int {
	c := g.characteristics(id)
	return c.AbilityIndex(ability)
}
