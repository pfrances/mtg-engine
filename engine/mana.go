package engine

import (
	"errors"
	"fmt"
	"slices"

	"mtg-engine/model"
)

// colorSet is a set of colors (105.1); its zero value is the empty set.
type colorSet uint8

// colorsWhere returns the set of the five colors (105.1) the predicate holds for; colorless isn't one (105.2c).
func colorsWhere(f func(Color) bool) colorSet {
	var s colorSet
	for c := ColorWhite; c <= ColorGreen; c++ {
		if f(c) {
			s |= 1 << c
		}
	}
	return s
}

// allFiveColors returns the set of the five colors (105.1).
func allFiveColors() colorSet { return colorsWhere(func(Color) bool { return true }) }

// has reports whether the set holds the color, one of the five.
func (s colorSet) has(c Color) bool { return s&(1<<c) != 0 }

// ErrNotEnoughMana is returned when a player casts a spell or activates an ability whose mana cost the mana in their pool and what their mana abilities add can't pay (118.3, 601.2g).
var ErrNotEnoughMana = errors.New("not enough mana to pay the cost")

// ErrNoPriority is returned when a player without priority casts a spell (117.1) or activates a mana ability (605.3a).
var ErrNoPriority = errors.New("player doesn't have priority")

// ErrNoSuchPermanent is returned when an action names a permanent the player doesn't control.
var ErrNoSuchPermanent = errors.New("no such permanent under the player's control")

// ErrNoManaAbility is returned when a player taps for mana a permanent that has no "{T}: Add ..." mana ability (605.1a).
var ErrNoManaAbility = errors.New("permanent has no mana ability")

// ErrNoColorChosen is returned when a player activates a mana ability that adds mana of a color they choose without choosing one (605.3b).
var ErrNoColorChosen = errors.New("no color chosen for the mana")

// ErrColorCantBeAdded is returned when a player chooses a type of mana that the mana ability they activate can't add, such as colorless for one that adds mana of any color (106.1a).
var ErrColorCantBeAdded = errors.New("the ability can't add mana of that type")

// ErrTapped is returned when a {T} cost names a permanent that's already tapped (107.5).
var ErrTapped = errors.New("permanent is already tapped")

// ErrSummoningSick is returned when a player activates the {T} ability of a creature they haven't controlled continuously since their most recent turn began (302.6).
var ErrSummoningSick = errors.New("creature hasn't been under its controller's control since their most recent turn began")

// ManaChoice names the mana ability a player activates and holds the choices they make as it resolves (605.3b);
// its zero value activates the first ability and makes no other choice, which is all a basic land needs.
type ManaChoice struct {
	// Ability is the index, among the permanent's abilities as they are now, static ones included, of the mana ability the player activates; 0, the first, is a basic land's only one.
	Ability int
	// Color is the color the player chooses for an ability that adds one mana of a color of their choice,
	// such as Birds of Paradise's "{T}: Add one mana of any color" or Arcane Signet's "{T}: Add one mana of any color in your commander's color identity" (903.4);
	// an ability that makes no choice ignores it.
	Color Color
}

// TapForMana activates the "{T}: Add ..." mana ability of a permanent the player controls that the choice names (305.6, 605.1a), with the choices it needs:
// it taps the permanent and adds the mana to the player's pool at once (605.3b). To pay for a spell or an ability the player needn't tap first: casting or activating it
// activates the mana abilities its cost needs (601.2g), as this does, except those that deal damage or sacrifice their permanent, which the player activates with this beforehand.
func (g *Game) TapForMana(p PlayerID, id ObjectID, choice ManaChoice) error {
	return g.act(func(g *Game) error { return g.tapForMana(p, id, choice) })
}

func (g *Game) tapForMana(p PlayerID, id ObjectID, choice ManaChoice) error {
	if err := g.checkManaSource(p, id); err != nil {
		return fmt.Errorf("tapping %s for mana: %w", g.label(id), err)
	}
	ability := manaAt(g.characteristics(id), choice.Ability)
	if ability == nil {
		return fmt.Errorf("tapping %s for mana: %w", g.Name(id), ErrNoManaAbility)
	}
	if ability.Cost.Tap {
		if err := g.checkTap(id); err != nil {
			return fmt.Errorf("tapping %s for mana: %w", g.Name(id), err)
		}
	}
	mana, err := g.manaAdded(p, ability, choice)
	if err != nil {
		return fmt.Errorf("tapping %s for mana: %w", g.Name(id), err)
	}
	g.activateManaAbility(p, id, mana, ability)
	g.retainPriority() // 117.3c
	return nil
}

// manaAt returns the mana ability that is the one of the index among the abilities of an object with the characteristics (605.1a); nil if that one isn't, or there is none.
// The index is valid as long as the abilities are the same, within one decision.
func manaAt(c characteristics, i int) *manaDef {
	if i < 0 || i >= len(c.abilities) {
		return nil
	}
	a, _ := c.abilities[i].def.(*manaDef)
	return a
}

// manaAdded returns the mana the ability adds for player p with the choice they made, or why the choice is illegal.
func (g *Game) manaAdded(p PlayerID, ability *manaDef, choice ManaChoice) (Mana, error) {
	switch ability.Kind {
	case model.ManaAbilityKindFixed:
		return ability.Mana, nil
	case model.ManaAbilityKindCommanderIdentity:
		if len(g.Commanders(p)) == 0 {
			return Mana{}, nil // 903.4f: without a commander, the ability adds nothing
		}
		mana, err := oneOf(g.commanderIdentityColors(p), choice.Color)
		if errors.Is(err, ErrColorCantBeAdded) {
			return Mana{}, ErrColorNotInIdentity
		}
		return mana, err
	case model.ManaAbilityKindAnyColor:
		return oneOf(allFiveColors(), choice.Color)
	case model.ManaAbilityKindOpponentLandColor:
		var colors colorSet
		for _, id := range g.battlefield {
			if g.controller(id) != p && g.characteristics(id).types.Has(CardTypeLand) {
				colors |= g.colorsCouldProduce(id)
			}
		}
		if colors == 0 {
			return Mana{}, nil // 106.7: no land could produce a color, so the ability adds nothing
		}
		return oneOf(colors, choice.Color)
	}
	return Mana{}, nil
}

// oneOf returns one mana of the chosen color, for an ability that adds one mana of a color among those of the set (605.3b), or why the choice is illegal.
func oneOf(colors colorSet, chosen Color) (Mana, error) {
	if chosen == 0 {
		return Mana{}, ErrNoColorChosen
	}
	if chosen < ColorWhite || chosen > ColorGreen || !colors.has(chosen) {
		return Mana{}, ErrColorCantBeAdded // 105.2c: colorless isn't a color
	}
	var mana Mana
	mana[chosen] = 1
	return mana, nil
}

// colorsCouldProduce returns the colors of mana the permanent's mana abilities could add, whatever their costs and whether they can be activated now (106.7).
// An ability that adds mana of a color another land could produce is left out, as no land of the catalog has one.
func (g *Game) colorsCouldProduce(id ObjectID) colorSet {
	var colors colorSet
	for _, h := range g.characteristics(id).abilities {
		a, ok := h.def.(*manaDef)
		if !ok {
			continue
		}
		switch a.Kind {
		case model.ManaAbilityKindFixed:
			colors |= colorsWhere(func(c Color) bool { return a.Mana[c] > 0 })
		case model.ManaAbilityKindAnyColor:
			colors |= allFiveColors()
		case model.ManaAbilityKindCommanderIdentity:
			colors |= g.commanderIdentityColors(g.controller(id))
		case model.ManaAbilityKindOpponentLandColor:
		}
	}
	return colors
}

// commanderIdentityColors returns the colors of player p's commanders' color identity (903.4), empty without a commander (903.4f).
func (g *Game) commanderIdentityColors(p PlayerID) colorSet {
	var commanders []model.CopiableValues
	for _, commander := range g.Commanders(p) {
		commanders = append(commanders, g.cards[commander].entry.CopiableValues)
	}
	identity := model.CommanderColorIdentity(commanders...)
	return colorsWhere(identity.Has)
}

// checkManaSource returns why player p can't activate a mana ability of the permanent, if they can't.
func (g *Game) checkManaSource(p PlayerID, id ObjectID) error {
	if err := g.checkInGame(p); err != nil {
		return err
	}
	if !g.hasPriority(p) {
		return ErrNoPriority // 605.3a
	}
	if g.permanentControlledBy(p, id) == nil {
		return ErrNoSuchPermanent
	}
	if rules := g.activationRulesNow(p); !rules.allows(id) {
		return ErrCantActivate // 602.5, 605.3
	}
	return nil
}

// activateManaAbility taps the permanent player p controls if the ability's cost says so, sacrifices it if the cost says so (701.21a), and adds the mana to their pool (605.3b),
// as the permanent deals them the damage, if any; tapping it is an event abilities trigger on (603.2). It is the one way a mana ability is activated, by the player or to pay a cost (601.2g):
// the caller gives priority back, as a player who pays doesn't receive it until what they pay for is cast or activated.
func (g *Game) activateManaAbility(p PlayerID, id ObjectID, mana Mana, ability *manaDef) {
	g.beginSimultaneous() // it is tapped and the event is recorded as one
	if ability.Cost.Tap {
		g.setTapped(id, true)
	}
	g.players[p].pool.Add(mana)
	g.record(model.TappedForMana{Permanent: id, Player: p})
	g.endSimultaneous()
	if ability.Cost.SacrificeSelf {
		g.sacrificeAsCost(id)
	}
	g.dealDamage([]model.ProposedDamage{{Source: id, Amount: ability.Damage, To: model.RecipientPlayer(p)}})
}

// ManaInPool returns how much mana of the color is in the player's mana pool; 0 for an ID no player has.
func (g *Game) ManaInPool(p PlayerID, c Color) int {
	if !g.isPlayer(p) {
		return 0
	}
	return g.players[p].pool[c]
}

// manaSource is a permanent the game could tap for mana to pay a cost for its controller (601.2g), with what each way of activating its mana abilities adds.
type manaSource struct {
	id      ObjectID
	options []manaOption
}

// manaOption is one way of activating a mana ability: the ability, the color chosen for one that adds mana of a color of its controller's choice, and the mana it adds (605.3b).
type manaOption struct {
	ability int
	color   Color
	mana    Mana
}

// irreversible reports whether the mana ability has an effect the game can't take back: damage, such as Ancient Tomb's, or sacrificing its permanent, such as a Treasure's.
// The game never activates one for a cast that may turn out illegal (see [Game.manaAvailable]), but does for a payment as a spell or ability resolves (see [Game.payDuringResolution]).
func irreversible(a *manaDef) bool { return a.Damage > 0 || a.Cost.SacrificeSelf }

// manaAvailable returns the permanents player p controls that the game could tap for mana to pay a cost for them as they cast a spell or activate an ability (601.2g):
// [Game.manaSources] without the irreversible abilities. Neither damage, such as Ancient Tomb's, nor a sacrifice, such as a Treasure's, can be undone, so the game never activates
// such an ability for a cast that may turn out illegal (see [Game.activateManaAbilities]), and the player activates it themselves with priority.
func (g *Game) manaAvailable(p PlayerID) []manaSource { return g.manaSources(p, false) }

// manaSources returns the permanents player p controls that the game could tap for mana to pay a cost for them (601.2g, 605.3a): those that can be tapped for mana,
// with each way of activating their mana abilities, the [irreversible] ones only if irreversibleToo.
func (g *Game) manaSources(p PlayerID, irreversibleToo bool) []manaSource {
	rules := g.activationRulesNow(p)
	return g.manaSourcesWith(p, irreversibleToo, &rules)
}

// manaSourcesWith is [Game.manaSources] with the rules about player p's activations, which a caller that has walked the rules in force already has:
// a permanent whose mana abilities a rule keeps player p from activating is none (602.5, 605.3).
func (g *Game) manaSourcesWith(p PlayerID, irreversibleToo bool, rules *activationRules) []manaSource {
	var sources []manaSource
	for _, id := range g.permanentsControlledBy(p) {
		if !g.canTapForMana(id) || !rules.allows(id) {
			continue
		}
		var options []manaOption
		for i, h := range g.characteristics(id).abilities {
			a, ok := h.def.(*manaDef)
			if !ok || !irreversibleToo && irreversible(a) { // a reversible one taps its permanent: [model.ManaAbility]'s Check; the catalog's irreversible ones do too
				continue
			}
			for color := Color(0); color <= ColorColorless; color++ {
				mana, err := g.manaAdded(p, a, ManaChoice{Ability: i, Color: color})
				if err != nil {
					continue
				}
				options = append(options, manaOption{ability: i, color: color, mana: mana})
				if a.Kind == model.ManaAbilityKindFixed {
					break // it makes no choice of color
				}
			}
		}
		if len(options) > 0 {
			sources = append(sources, manaSource{id: id, options: options})
		}
	}
	return sources
}

// canTapForMana reports whether the permanent can be tapped to activate one of its mana abilities: see [Game.checkTap].
func (g *Game) canTapForMana(id ObjectID) bool { return g.checkTap(id) == nil }

// checkTap returns why the permanent can't be tapped to pay a {T} cost, if it can't: it is already tapped (107.5),
// or it is a creature its controller hasn't controlled continuously since their most recent turn began (302.6).
func (g *Game) checkTap(id ObjectID) error {
	if g.objects[id].tapped {
		return ErrTapped
	}
	if g.isSummoningSick(id) {
		return ErrSummoningSick
	}
	return nil
}

// canPayWith reports whether the mana in the pool, with one way of activating each of the sources at most, pays the cost, X already a number (118.3, 107.3a):
// whether some choice of the colors of the sources pays every mana symbol, and the generic mana with what is left.
func canPayWith(pool Mana, cost ManaCost, sources []manaSource) bool {
	need := unpaid(cost, pool)
	if need == (ManaCost{}) {
		return true
	}
	type state struct {
		source int
		need   ManaCost
	}
	failed := map[state]bool{} // what is left to pay, which the sources from that one on can't pay
	var pays func(i int, need ManaCost) bool
	pays = func(i int, need ManaCost) bool {
		if need == (ManaCost{}) {
			return true
		}
		if i == len(sources) || failed[state{i, need}] {
			return false
		}
		for _, o := range sources[i].options { // mana added never makes a cost harder to pay, so each source is used
			if pays(i+1, unpaid(need, o.mana)) {
				return true
			}
		}
		failed[state{i, need}] = true
		return false
	}
	return pays(0, need)
}

// canPayPhyrexian reports whether a player who can pay that much life can pay the cost, with X at x, whose Phyrexian mana symbols each get paid with mana of its color or 2 life (107.4f):
// the mana as [canPayWith] says, and the life of the symbols paid with it, with the life the cost already has them pay, being at most the life they can pay (119.4).
// A cost without such a symbol is paid the one way it has. A life total at or below 0 pays no life but 0.
func canPayPhyrexian(pool Mana, c Cost, x, life int, sources []manaSource) bool {
	for color, n := range c.Mana.Phyrexian {
		if n > 0 {
			return canPayPhyrexian(pool, c.payingWithMana(Color(color)), x, life, sources) || canPayPhyrexian(pool, c.payingWithLife(Color(color)), x, life, sources)
		}
	}
	due := c.life(x)
	return (due <= 0 || life >= due) && canPayWith(pool, c.Mana.WithX(x), sources)
}

// payingWithMana returns the cost with one of its Phyrexian mana symbols of the color paid with one mana of that color (107.4f), or with any mana if the cost can be so paid (609.4b).
func (c Cost) payingWithMana(color Color) Cost {
	c.Mana.Phyrexian[color]--
	if c.spend.AnyManaPays(color) {
		c.Mana.Generic++
	} else {
		c.Mana.Symbols[color]++
	}
	return c
}

// spentAsThough returns the cost as its controller pays it when they may spend mana so (609.4b): each mana symbol any mana may then pay is paid as generic mana is,
// and a Phyrexian one paid with mana will be too ([Cost.payingWithMana]). It is what the payment reads, from the check that the player can afford it to the mana they pay;
// the cost itself doesn't change (609.4b), which [Action.Cost] and [Game.CastCost] show. Only the symbols [model.SpendAsThough.AnyManaPays] names are converted:
// never {S} (107.4h), and a restriction on how mana may be spent would still apply to the generic mana (Mycosynth Lattice's ruling of 2004-12-01).
func (c Cost) spentAsThough(s model.SpendAsThough) Cost {
	if s == 0 {
		return c
	}
	for color, n := range c.Mana.Symbols {
		if n > 0 && s.AnyManaPays(Color(color)) {
			c.Mana.Generic += n
			c.Mana.Symbols[color] = 0
		}
	}
	c.spend = s
	return c
}

// payingWithLife returns the cost with one of its Phyrexian mana symbols of the color paid with 2 life (107.4f).
func (c Cost) payingWithLife(color Color) Cost {
	c.Mana.Phyrexian[color]--
	c.phyrexianLife += phyrexianLife
	return c
}

// announcePhyrexian has player p announce, for each Phyrexian mana symbol of the cost, whether they intend to pay 2 life or one mana of its color (601.2b, 602.2b, 107.4f),
// before the total cost is determined (601.2f) and paid (601.2h), and returns the cost as they announced it: the mana as colored mana symbols, the life with the life the cost has them pay.
// Both ways are offered for every symbol, whatever the player can pay: an announcement the player can't pay is an illegal one (601.2h), which [Game.checkCost] finds.
// Mana comes first when the player can pay the cost that way, and life first otherwise, so that the [DefaultChooser] announces the legal way if there is one.
// The sources are the mana abilities the player may still activate to pay (601.2g).
func (g *Game) announcePhyrexian(p PlayerID, id ObjectID, c Cost, x int, sources []manaSource) Cost {
	if c.Mana.Phyrexian == (Mana{}) {
		return c
	}
	pool, life := g.players[p].pool, g.payableLife(p)
	for color := ColorWhite; color <= ColorGreen; color++ {
		for c.Mana.Phyrexian[color] > 0 {
			withMana, withLife := c.payingWithMana(color), c.payingWithLife(color)
			options := []Option{{Kind: OptionKindMana, Color: color}, {Kind: OptionKindNumber, Number: phyrexianLife}}
			if !canPayPhyrexian(pool, withMana, x, life, sources) {
				slices.Reverse(options)
			}
			chosen := g.choose(Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionPayPhyrexian}, Options: options, Least: 1, Most: 1})
			c = withMana
			if chosen[0].Kind == OptionKindNumber {
				c = withLife
			}
		}
	}
	return c
}

// phyrexianLife is the life that pays a Phyrexian mana symbol instead of mana (107.4f).
const phyrexianLife = 2

// unpaid returns what is left of the cost once the mana pays what it can: each mana symbol with mana of its type, then the generic mana with the rest (107.4).
func unpaid(cost ManaCost, mana Mana) ManaCost {
	rest := 0
	for color, n := range mana {
		paid := min(n, cost.Symbols[color])
		cost.Symbols[color] -= paid
		rest += n - paid
	}
	cost.Generic = max(cost.Generic-rest, 0)
	return cost
}

// helpfulMana returns the ways a player could activate a mana ability of the sources, among those the game could activate for them (see [Game.manaSources]),
// whose mana brings the pool closer to paying the cost and leaves the rest of it payable with the other sources.
func (g *Game) helpfulMana(cost ManaCost, pool Mana, sources []manaSource) []Option {
	var options []Option
	for i, s := range sources {
		others := slices.Delete(slices.Clone(sources), i, i+1)
		for _, o := range s.options {
			after := withMana(pool, o.mana)
			if shortfall(cost, pool) <= shortfall(cost, after) || !canPayWith(after, cost, others) {
				continue
			}
			options = append(options, Option{Kind: OptionKindObject, Object: s.id, Number: o.ability, Color: o.color})
		}
	}
	return options
}

// checkAffordable returns the [CastError] with which the cost is refused as soon as it is known, before any choice is waited for, when the player can't pay it any way:
// with the mana in their pool and the mana abilities they could activate, as [Game.canAfford] counts them (601.2g-h).
func (g *Game) checkAffordable(p PlayerID, id ObjectID, cost Cost, x int) error {
	return g.checkCostAtStage(p, id, cost, x, withoutTapped(g.manaAvailable(p), id, cost))
}

// payWithManaAbilities has player p pay for the object, a spell or an ability with this cost, with the value x announced for X (601.2b, 601.2g-h): they announce the Phyrexian mana symbols,
// then activate mana abilities while the mana in their pool doesn't pay the cost, and the cost is checked. It returns the cost as announced, and, if they can't pay it,
// the reason as a [CastError]. It is the one payment of a spell cast with priority or as another resolves, of an activated ability, and of a cost an effect asks for as it resolves
// ([Game.payDuringResolution]); the caller then pays the cost returned ([Game.payCost]).
// Only a payment that is never undone, the one during a resolution, has irreversibleToo: the player may activate [irreversible] mana abilities for it, and the mana abilities activated
// stay activated if they can't pay. For any other, a cast or an activation that may turn out illegal, the game is as it was before they activated any mana ability if they can't pay.
// The caller has checked that the cost is affordable ([Game.checkAffordable]), before any choice is waited for; the ways announced for Phyrexian mana, or what the player chose, can still make it unpayable.
func (g *Game) payWithManaAbilities(p PlayerID, id ObjectID, cost Cost, x int, irreversibleToo bool) (Cost, error) {
	cost = g.announcePhyrexian(p, id, cost, x, withoutTapped(g.manaSources(p, irreversibleToo), id, cost))
	undo := g.activateManaAbilities(p, id, cost, x, irreversibleToo)
	if err := g.checkCostAtStage(p, id, cost, x, nil); err != nil {
		if !irreversibleToo {
			undo()
		}
		return cost, err
	}
	return cost, nil
}

// activateManaAbilities has player p, as the Chooser does for them, activate mana abilities (601.2g) of permanents they control while the mana in their pool doesn't pay the cost,
// each only if the mana it adds brings them closer to paying it, and returns what undoes it: a cast that turns out illegal returns the game to the moment before it was proposed
// (601.2e, 734), so the permanents tapped are untapped, the pool is as it was, and the abilities that triggered on their tapping (603.2) are gone.
// Mana abilities don't use the stack (605.3b), and no player receives priority: what triggered waits until they do. A triggered mana ability would resolve at once instead (605.4a),
// but the catalog has none.
// An [irreversible] ability can't have its effect undone: the player is offered one only if irreversibleToo, for a payment that is never undone ([Game.payDuringResolution]).
// The permanent whose ability the cost taps isn't offered ([withoutTapped]).
func (g *Game) activateManaAbilities(p PlayerID, spell ObjectID, cost Cost, x int, irreversibleToo bool) (undo func()) {
	pool := g.players[p].pool
	pending := len(g.pending)
	var tapped []ObjectID
	undo = func() {
		for _, id := range tapped {
			g.setTapped(id, false)
		}
		g.players[p].pool = pool
		g.pending = g.pending[:pending]
	}
	// Its one caller, [Game.payWithManaAbilities], has announced the cost's Phyrexian mana symbols ([Game.announcePhyrexian]), so none is left (107.4f): Pool.CanPay doesn't look at them.
	for want := cost.Mana.WithX(x); !g.players[p].pool.CanPay(want); {
		sources := withoutTapped(g.manaSources(p, irreversibleToo), spell, cost)
		c := Choice{Player: p, Object: spell, Purpose: model.Purpose{Action: model.ActionActivateMana}, Options: g.helpfulMana(want, g.players[p].pool, sources), Most: 1}
		chosen := g.choose(c)
		if len(chosen) == 0 {
			return undo
		}
		o := chosen[0]
		ability := manaAt(g.characteristics(o.Object), o.Number) // one of those offered, which tap their permanent
		mana, _ := g.manaAdded(p, ability, ManaChoice{Ability: o.Number, Color: o.Color})
		g.activateManaAbility(p, o.Object, mana, ability)
		tapped = append(tapped, o.Object)
	}
	return undo
}

// payDuringResolution has player p pay the cost, which they can and chose to, as the spell or ability resolves (117.1d, 118.12a): they announce its Phyrexian mana symbols,
// X being 0, then activate any mana abilities they can (605.3a), irreversible ones too, and pay it as a cast does ([Game.payWithManaAbilities], [Game.payCost]). It reports whether they paid:
// they don't if they stop activating mana abilities before their pool can pay it, and nothing is undone then, the mana they added staying in their pool (106.4).
// The object is the one resolving.
func (g *Game) payDuringResolution(p PlayerID, id ObjectID, cost Cost) bool {
	cost, err := g.payWithManaAbilities(p, id, cost, 0, true)
	if err != nil {
		return false
	}
	g.payCost(p, id, cost, 0)
	return true
}

// withMana returns the pool with the mana added.
func withMana(pool Mana, mana Mana) Mana {
	pool.Add(mana)
	return pool
}

// shortfall returns how much mana the pool lacks to pay the cost: colored symbols it holds none of, and generic mana beyond what is left.
func shortfall(cost ManaCost, pool Mana) int {
	missing, left := 0, 0
	for color, n := range cost.Symbols {
		missing += max(n-pool[color], 0)
		left += max(pool[color]-n, 0)
	}
	return missing + max(cost.Generic-left, 0)
}
