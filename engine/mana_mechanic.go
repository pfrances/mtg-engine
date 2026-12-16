package engine

import (
	"errors"
	"fmt"
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Mana abilities add mana to a player's mana pool without using the stack (106, 605), and are activated to pay costs as spells are cast or abilities are activated or resolve (601.2g, 605.3a).
// The mechanic keeps nothing: what it changes is the players', the objects', the batch's and the triggers'.
// It asks the game for each thing that is another's, through the interfaces below.

// tapChecking is what telling whether a permanent can be tapped to pay a {T} cost asks (107.5, 302.6).
type tapChecking interface {
	Tapped(id ObjectID) bool
	IsSummoningSick(id ObjectID) bool
}

// commanderIdentityReading is what reading a player's commanders and their copiable values for color identity asks (903.4).
type commanderIdentityReading interface {
	Commanders(p PlayerID) []CardID
	CardCopiable(c CardID) model.CopiableValues
}

// manaColorReading is what telling which colors of mana a permanent's mana abilities could produce asks (106.7).
type manaColorReading interface {
	commanderIdentityReading
	Characteristics(id ObjectID) layers.Characteristics
	Controller(id ObjectID) PlayerID
}

// manaAddedReading is what computing the mana a mana ability adds asks (605.3b, 903.4, 106.7).
type manaAddedReading interface {
	manaColorReading
	Battlefield() []ObjectID
}

// activationChecking is what checking whether the rules in force allow a player to activate abilities of permanents asks (602.5, 605.3).
type activationChecking interface {
	ActivationAllowance(p PlayerID) func(ObjectID) bool
}

// manaSourceChecking is what checking whether a player may activate a mana ability of a permanent with priority asks (605.3a).
type manaSourceChecking interface {
	CheckInGame(p PlayerID) error
	HasPriority(p PlayerID) bool
	Controls(p PlayerID, id ObjectID) bool
	activationChecking
}

// manaAbilityActivating is what activating a mana ability asks: paying its cost, adding mana, recording the event and dealing damage (605.3b).
type manaAbilityActivating interface {
	costPaying
	AddMana(p PlayerID, m Mana)
	Record(e model.Event)
	DealDamage(dealt []model.ProposedDamage)
}

// manaTapping is what activating a mana ability with priority asks (605.3a-b, 117.3c).
type manaTapping interface {
	manaSourceChecking
	costChecking
	manaAddedReading
	manaAbilityActivating
	Label(id ObjectID) string
	RetainPriority()
}

// manaSourceListing is what listing a player's permanents that can be tapped for mana with a caller's activation rules asks (601.2g).
type manaSourceListing interface {
	tapChecking
	manaAddedReading
}

// manaSourceFinding is what listing a player's permanents that can be tapped for mana asks (601.2g, 605.3a).
type manaSourceFinding interface {
	manaSourceListing
	activationChecking
}

// phyrexianAnnouncing is what announcing how Phyrexian mana symbols are paid asks (107.4f, 601.2b).
type phyrexianAnnouncing interface {
	playerFunds
	costChoosing
}

// manaAbilityPool is what reading and restoring a player's mana pool while activating mana abilities asks (601.2g, 734).
type manaAbilityPool interface {
	Pool(p PlayerID) Mana
	CanPay(p PlayerID, cost ManaCost) bool
	RestorePool(p PlayerID, pool Mana)
}

// triggerRewinding is what noting and forgetting triggers caused by mana abilities that are undone asks (603.2, 734).
type triggerRewinding interface {
	WaitingTriggers() int
	ForgetTriggersSince(n int)
}

// manaAffording is what checking whether costs are affordable with a caller's activation rules asks (601.2g-h).
type manaAffording interface {
	manaSourceListing
	costChecking
}

// affordabilityChecking is what checking whether a cost is affordable before any choice is waited for, or what could be named to pay it, asks (601.2g-h).
type affordabilityChecking interface {
	manaSourceFinding
	costChecking
}

// manaAbilitiesActivating is what activating mana abilities until a cost can be paid, with undo, asks (601.2g, 734).
type manaAbilitiesActivating interface {
	manaSourceFinding
	manaAbilityActivating
	costChoosing
	manaAbilityPool
	triggerRewinding
}

// manaAbilitiesPaying is what paying a cost with mana abilities asks: announcing Phyrexian symbols, activating the abilities, whose costs are paid too, and checking the cost (601.2b, 601.2g-h, 605.3a).
type manaAbilitiesPaying interface {
	manaAbilitiesActivating
	phyrexianAnnouncing
	costChecking
}

// mana is the activation of mana abilities and paying costs with them.
type mana struct{}

// tapForMana activates the "{T}: Add ..." mana ability of a permanent player p controls that the choice names (305.6, 605.1a), with priority (605.3a).
func (m mana) tapForMana(g manaTapping, p PlayerID, id ObjectID, choice ManaChoice) error {
	if err := m.checkManaSource(g, p, id); err != nil {
		return fmt.Errorf("tapping %s for mana: %w", g.Label(id), err)
	}
	c := g.Characteristics(id)
	ability := manaAt(c, choice.Ability)
	if ability == nil {
		return fmt.Errorf("tapping %s for mana: %w", c.Name, ErrNoManaAbility)
	}
	if err := (costs{}).checkCost(g, p, id, paying(ability.Cost, 0), 0, nil); err != nil {
		return fmt.Errorf("tapping %s for mana: %w", c.Name, err) // 605.3, 602.2b
	}
	added, err := m.manaAdded(g, p, ability, choice)
	if err != nil {
		return fmt.Errorf("tapping %s for mana: %w", c.Name, err)
	}
	m.activateManaAbility(g, p, id, added, ability)
	g.RetainPriority() // 117.3c
	return nil
}

// checkManaSource returns why player p can't activate a mana ability of the permanent, if they can't.
func (mana) checkManaSource(g manaSourceChecking, p PlayerID, id ObjectID) error {
	if err := g.CheckInGame(p); err != nil {
		return err
	}
	if !g.HasPriority(p) {
		return ErrNoPriority // 605.3a
	}
	if !g.Controls(p, id) {
		return ErrNoSuchPermanent
	}
	if !g.ActivationAllowance(p)(id) {
		return ErrCantActivate // 602.5, 605.3
	}
	return nil
}

// checkAffordable returns why the cost is refused as soon as it is known, before any choice is waited for, when the player can't pay it any way:
// with the mana in their pool and the mana abilities they could activate, as [costs.canAfford] counts them (601.2g-h).
func (m mana) checkAffordable(g affordabilityChecking, p PlayerID, id ObjectID, cost payment, x int) error {
	return costs{}.checkCost(g, p, id, cost, x, withoutTapped(m.manaAvailable(g, p), id, cost))
}

// affording returns whether player p can afford a cost now, as [costs.canAfford] says with the mana abilities the game could activate for them ([mana.manaAvailable]):
// of the object, as they would pay it, with X at x. Their permanents are listed once, for all the costs it is asked about (118.3, 601.2g-h).
func (m mana) affording(g affordabilityChecking, p PlayerID) func(id ObjectID, pay payment, x int) bool {
	return m.affordingWith(g, p, g.ActivationAllowance(p))
}

// affordingWith is [mana.affording] with the rules about player p's activations, which a caller that has walked the rules in force already has.
func (m mana) affordingWith(g manaAffording, p PlayerID, allows func(ObjectID) bool) func(id ObjectID, pay payment, x int) bool {
	sources := m.manaSourcesWith(g, p, false, allows)
	return func(id ObjectID, pay payment, x int) bool { return costs{}.canAfford(g, p, id, pay, x, sources) }
}

// manaAvailable returns the permanents player p controls that the game could tap for mana to pay a cost for them as they cast a spell or activate an ability (601.2g):
// [mana.manaSources] without the irreversible abilities. Neither damage, such as Ancient Tomb's, nor a sacrifice, such as a Treasure's, can be undone, so the game never activates
// such an ability for a cast that may turn out illegal (see [mana.activateManaAbilities]), and the player activates it themselves with priority.
func (m mana) manaAvailable(g manaSourceFinding, p PlayerID) []manaSource {
	return m.manaSources(g, p, false)
}

// payDuringResolution has player p pay the cost, which they can and chose to, as the spell or ability resolves (117.1d, 118.12a): they announce its Phyrexian mana symbols,
// X being 0, then activate any mana abilities they can (605.3a), irreversible ones too, and pay it as a cast does ([mana.payWithManaAbilities], [costs.payCost]). It reports whether they paid:
// they don't if they stop activating mana abilities before their pool can pay it, and nothing is undone then, the mana they added staying in their pool (106.4).
// The object is the one resolving.
func (m mana) payDuringResolution(g manaAbilitiesPaying, p PlayerID, id ObjectID, cost payment) bool {
	cost, err := m.payWithManaAbilities(g, p, id, cost, 0, true)
	if err != nil {
		return false
	}
	costs{}.payCost(g, p, id, cost, 0)
	return true
}

// payWithManaAbilities has player p pay for the object, a spell or an ability with this cost, with the value x announced for X (601.2b, 601.2g-h): they announce the Phyrexian mana symbols,
// then activate mana abilities while the mana in their pool doesn't pay the cost, and the cost is checked. It returns the payment as announced, and, if they can't pay it,
// the reason. It is the one payment of a spell cast with priority or as another resolves, of an activated ability, and of a cost an effect asks for as it resolves
// ([mana.payDuringResolution]); the caller then pays the cost returned ([costs.payCost]).
// Only a payment that is never undone, the one during a resolution, has irreversibleToo: the player may activate [irreversible] mana abilities for it, and the mana abilities activated
// stay activated if they can't pay. For any other, a cast or an activation that may turn out illegal, the game is as it was before they activated any mana ability if they can't pay.
// The caller has checked that the cost is affordable ([mana.checkAffordable]), before any choice is waited for; the ways announced for Phyrexian mana, or what the player chose, can still make it unpayable.
func (m mana) payWithManaAbilities(g manaAbilitiesPaying, p PlayerID, id ObjectID, cost payment, x int, irreversibleToo bool) (payment, error) {
	cost = m.announcePhyrexian(g, p, id, cost, x, withoutTapped(m.manaSources(g, p, irreversibleToo), id, cost))
	undo := m.activateManaAbilities(g, p, id, cost, x, irreversibleToo)
	if err := (costs{}).checkCost(g, p, id, cost, x, nil); err != nil {
		if !irreversibleToo {
			undo()
		}
		return cost, err
	}
	return cost, nil
}

// announcePhyrexian has player p announce, for each Phyrexian mana symbol of the cost, whether they intend to pay 2 life or one mana of its color (601.2b, 602.2b, 107.4f),
// before the total cost is determined (601.2f) and paid (601.2h), and returns the payment as they announced it: the mana as colored mana symbols, the life with the life the cost has them pay.
// Both ways are offered for every symbol, whatever the player can pay: an announcement the player can't pay is an illegal one (601.2h), which [costs.checkCost] finds.
// Mana comes first when the player can pay the cost that way, and life first otherwise, so that the [DefaultChooser] announces the legal way if there is one.
// The sources are the mana abilities the player may still activate to pay (601.2g).
func (mana) announcePhyrexian(g phyrexianAnnouncing, p PlayerID, id ObjectID, pay payment, x int, sources []manaSource) payment {
	if pay.Cost().Mana.Phyrexian == (Mana{}) {
		return pay
	}
	pool, life := g.Pool(p), g.PayableLife(p)
	for color := ColorWhite; color <= ColorGreen; color++ {
		for pay.Cost().Mana.Phyrexian[color] > 0 {
			withMana, withLife := pay.PayingWithMana(color), pay.PayingWithLife(color)
			options := []Option{{Kind: OptionKindMana, Color: color}, {Kind: OptionKindNumber, Number: phyrexianLife}}
			if !canPayPhyrexian(pool, withMana, x, life, sources) {
				slices.Reverse(options)
			}
			chosen := g.Choose(Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionPayPhyrexian}, Options: options, Least: 1, Most: 1})
			pay = withMana
			if chosen[0].Kind == OptionKindNumber {
				pay = withLife
			}
		}
	}
	return pay
}

// activateManaAbilities has player p, as the Chooser does for them, activate mana abilities (601.2g) of permanents they control while the mana in their pool doesn't pay the cost,
// each only if the mana it adds brings them closer to paying it, and returns what undoes it: a cast that turns out illegal returns the game to the moment before it was proposed
// (601.2e, 734), so the permanents tapped are untapped, the pool is as it was, and the abilities that triggered on their tapping (603.2) are gone.
// Mana abilities don't use the stack (605.3b), and no player receives priority: what triggered waits until they do. A triggered mana ability would resolve at once instead (605.4a),
// but the catalog has none.
// An [irreversible] ability can't have its effect undone: the player is offered one only if irreversibleToo, for a payment that is never undone ([mana.payDuringResolution]).
// A permanent the cost taps isn't offered ([withoutTapped]).
func (m mana) activateManaAbilities(g manaAbilitiesActivating, p PlayerID, spell ObjectID, cost payment, x int, irreversibleToo bool) (undo func()) {
	pool := g.Pool(p)
	pending := g.WaitingTriggers()
	var tapped []ObjectID
	undo = func() {
		for _, id := range tapped {
			g.SetTapped(id, false)
		}
		g.RestorePool(p, pool)
		g.ForgetTriggersSince(pending)
	}
	// Its one caller, [mana.payWithManaAbilities], has announced the cost's Phyrexian mana symbols ([mana.announcePhyrexian]), so none is left (107.4f): CanPay doesn't look at them.
	for want := cost.Cost().Mana.WithX(x); !g.CanPay(p, want); {
		sources := withoutTapped(m.manaSources(g, p, irreversibleToo), spell, cost)
		c := Choice{Player: p, Object: spell, Purpose: model.Purpose{Action: model.ActionActivateMana}, Options: m.helpfulMana(want, g.Pool(p), sources), Most: 1}
		chosen := g.Choose(c)
		if len(chosen) == 0 {
			return undo
		}
		o := chosen[0]
		ability := manaAt(g.Characteristics(o.Object), o.Number) // one of those offered, which tap their permanent
		added, _ := m.manaAdded(g, p, ability, ManaChoice{Ability: o.Number, Color: o.Color})
		m.activateManaAbility(g, p, o.Object, added, ability)
		tapped = append(tapped, o.Object)
	}
	return undo
}

// helpfulMana returns the ways a player could activate a mana ability of the sources, among those the game could activate for them (see [mana.manaSources]),
// whose mana brings the pool closer to paying the cost and leaves the rest of it payable with the other sources.
func (mana) helpfulMana(cost ManaCost, pool Mana, sources []manaSource) []Option {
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

// manaSources returns the permanents player p controls that the game could tap for mana to pay a cost for them (601.2g, 605.3a): those that can be tapped for mana,
// with each way of activating their mana abilities, the [irreversible] ones only if irreversibleToo.
func (m mana) manaSources(g manaSourceFinding, p PlayerID, irreversibleToo bool) []manaSource {
	return m.manaSourcesWith(g, p, irreversibleToo, g.ActivationAllowance(p))
}

// manaSourcesWith is [mana.manaSources] with the rules about player p's activations:
// a permanent whose mana abilities a rule keeps player p from activating is none (602.5, 605.3).
func (m mana) manaSourcesWith(g manaSourceListing, p PlayerID, irreversibleToo bool, allows func(ObjectID) bool) []manaSource {
	var sources []manaSource
	for _, id := range g.Battlefield() {
		if g.Controller(id) != p || !m.canTapForMana(g, id) || !allows(id) {
			continue
		}
		var options []manaOption
		for i, h := range g.Characteristics(id).Abilities {
			a, ok := h.Def.(*cardtext.ManaDef)
			if !ok || !irreversibleToo && irreversible(a) { // a reversible one taps its permanent: [model.ManaAbility]'s Check; the catalog's irreversible ones do too
				continue
			}
			for color := Color(0); color <= ColorColorless; color++ {
				added, err := m.manaAdded(g, p, a, ManaChoice{Ability: i, Color: color})
				if err != nil {
					continue
				}
				options = append(options, manaOption{ability: i, color: color, mana: added})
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

// canTapForMana reports whether the permanent can be tapped to activate one of its mana abilities: see [mana.checkTap].
func (m mana) canTapForMana(g tapChecking, id ObjectID) bool { return m.checkTap(g, id) == nil }

// checkTap returns why the permanent can't be tapped to pay a {T} cost, if it can't: it is already tapped (107.5),
// or it is a creature its controller hasn't controlled continuously since their most recent turn began (302.6).
func (mana) checkTap(g tapChecking, id ObjectID) error {
	if g.Tapped(id) {
		return ErrTapped
	}
	if g.IsSummoningSick(id) {
		return ErrSummoningSick
	}
	return nil
}

// manaAdded returns the mana the ability adds for player p with the choice they made, or why the choice is illegal.
func (m mana) manaAdded(g manaAddedReading, p PlayerID, ability *cardtext.ManaDef, choice ManaChoice) (Mana, error) {
	switch ability.Kind {
	case model.ManaAbilityKindFixed:
		return ability.Mana, nil
	case model.ManaAbilityKindCommanderIdentity:
		if len(g.Commanders(p)) == 0 {
			return Mana{}, nil // 903.4f: without a commander, the ability adds nothing
		}
		added, err := oneOf(m.commanderIdentityColors(g, p), choice.Color)
		if errors.Is(err, ErrColorCantBeAdded) {
			return Mana{}, ErrColorNotInIdentity
		}
		return added, err
	case model.ManaAbilityKindAnyColor:
		return oneOf(allFiveColors(), choice.Color)
	case model.ManaAbilityKindOpponentLandColor:
		var colors colorSet
		for _, id := range g.Battlefield() {
			if g.Controller(id) != p && g.Characteristics(id).Types.Has(CardTypeLand) {
				colors |= m.colorsCouldProduce(g, id)
			}
		}
		if colors == 0 {
			return Mana{}, nil // 106.7: no land could produce a color, so the ability adds nothing
		}
		return oneOf(colors, choice.Color)
	}
	return Mana{}, nil
}

// colorsCouldProduce returns the colors of mana the permanent's mana abilities could add, whatever their costs and whether they can be activated now (106.7).
// An ability that adds mana of a color another land could produce is left out, as no land of the catalog has one.
func (m mana) colorsCouldProduce(g manaColorReading, id ObjectID) colorSet {
	var colors colorSet
	for _, h := range g.Characteristics(id).Abilities {
		a, ok := h.Def.(*cardtext.ManaDef)
		if !ok {
			continue
		}
		switch a.Kind {
		case model.ManaAbilityKindFixed:
			colors |= colorsWhere(func(c Color) bool { return a.Mana[c] > 0 })
		case model.ManaAbilityKindAnyColor:
			colors |= allFiveColors()
		case model.ManaAbilityKindCommanderIdentity:
			colors |= m.commanderIdentityColors(g, g.Controller(id))
		case model.ManaAbilityKindOpponentLandColor:
		}
	}
	return colors
}

// commanderIdentityColors returns the colors of player p's commanders' color identity (903.4), empty without a commander (903.4f).
func (mana) commanderIdentityColors(g commanderIdentityReading, p PlayerID) colorSet {
	var commanders []model.CopiableValues
	for _, commander := range g.Commanders(p) {
		commanders = append(commanders, g.CardCopiable(commander))
	}
	identity := model.CommanderColorIdentity(commanders...)
	return colorsWhere(identity.Has)
}

// activateManaAbility has player p pay the cost of the ability of the permanent they control ([costs.payCost]), as for any activated ability (605.3), then adds the mana to their pool as the ability
// resolves at once (605.3b), and the permanent deals them the damage, if any; abilities trigger on it being tapped for mana once the mana is produced (106.12a).
// It is the one way a mana ability is activated, by the player or to pay a cost (601.2g):
// the caller gives priority back, as a player who pays doesn't receive it until what they pay for is cast or activated.
func (mana) activateManaAbility(g manaAbilityActivating, p PlayerID, id ObjectID, added Mana, ability *cardtext.ManaDef) {
	costs{}.payCost(g, p, id, paying(ability.Cost, 0), 0)
	g.AddMana(p, added)
	if added != (Mana{}) { // 106.12a: only an ability that produces mana
		g.Record(model.TappedForMana{Permanent: id, Player: p})
	}
	g.DealDamage([]model.ProposedDamage{{Source: id, Amount: ability.Damage, To: model.RecipientPlayer(p)}})
}
