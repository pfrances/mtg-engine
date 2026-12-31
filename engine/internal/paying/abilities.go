package paying

import (
	"errors"
	"fmt"
	"iter"
	"math"
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// spendOn returns how player p may spend mana to pay what the mana ability asks (609.4b); it reads the rules in force only for an ability that asks a mana symbol,
// as spending mana as though it were of another color or type changes nothing to generic mana.
func spendOn(w *world.State, p model.PlayerID, a *cardtext.ManaDef) model.SpendAsThough {
	if a.Cost.Mana.Symbols == (model.Mana{}) && a.Cost.Mana.Hybrid == (model.HybridMana{}) {
		return 0
	}
	return rules.Spending(rules.InForce[model.SpendMana](w), p)
}

// TapForMana activates the "{T}: Add ..." mana ability of a permanent player p controls that the choice names (305.6, 605.1a), with priority (605.3a).
func TapForMana(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, choice ManaChoice) error {
	c, err := manaSourceOf(w, g, p, id)
	if err != nil {
		return err
	}
	ability, err := readyToActivate(w, g, p, id, c, choice.Ability)
	if err != nil {
		return err
	}
	added, err := manaAdded(w, p, id, ability, choice)
	if err != nil {
		return fmt.Errorf("tapping %s for mana: %w", c.Name, err)
	}
	if err := activateWithPriority(w, g, p, id, ability, func() model.Mana { return added }); err != nil {
		return fmt.Errorf("tapping %s for mana: %w", c.Name, err)
	}
	return nil
}

// ActivateChoosing is [TapForMana] for the mana ability named (113.2c), the player choosing the color it adds, if it has them choose one, as it resolves (605.3b).
func ActivateChoosing(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, named model.AbilityID) error {
	c, err := manaSourceOf(w, g, p, id)
	if err != nil {
		return err
	}
	index := c.AbilityIndex(named)
	ability, err := readyToActivate(w, g, p, id, c, index)
	if err != nil {
		return err
	}
	if err := activateWithPriority(w, g, p, id, ability, func() model.Mana {
		// One of the colors offered, or none offered: the ability then adds no mana, and manaAdded's refusal of no color is not one (903.4f, 106.5).
		added, _ := manaAdded(w, p, id, ability, ManaChoice{Ability: index, Color: chooseColor(w, g, p, id, ability)})
		return added
	}); err != nil {
		return fmt.Errorf("tapping %s for mana: %w", c.Name, err)
	}
	return nil
}

// chooseColor has player p choose the color the ability adds, among those it can add mana of; 0, which is no choice, if it has them choose none.
func chooseColor(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, ability *cardtext.ManaDef) model.Color {
	var options []choices.Option
	for _, way := range appendWays(nil, w, p, id, ability, 0) {
		if way.mana != (model.Mana{}) { // none without a commander or with a colorless identity (903.4f)
			options = append(options, choices.Option{Kind: choices.OptionKindColor, Color: way.color})
		}
	}
	if len(options) == 0 {
		return 0
	}
	return g.Choose(choices.Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionAddMana}, Options: options, Least: 1, Most: 1})[0].Color
}

// manaSourceOf returns the characteristics of the permanent, or why player p can't activate a mana ability of it now (605.3a).
func manaSourceOf(w *world.State, g Asks, p model.PlayerID, id model.ObjectID) (layers.Characteristics, error) {
	if err := checkManaSource(g, p, id); err != nil {
		return layers.Characteristics{}, fmt.Errorf("tapping %s for mana: %w", rules.Label(w, id), err)
	}
	return w.Characteristics(id), nil
}

// readyToActivate returns the mana ability of the index among those of the permanent, whose characteristics c is, or why player p can't activate it now (605.3a).
func readyToActivate(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, c layers.Characteristics, index int) (*cardtext.ManaDef, error) {
	ability := manaAt(c, index)
	if ability == nil {
		return nil, fmt.Errorf("tapping %s for mana: %w", c.Name, ErrNoManaAbility)
	}
	if !permitted(w, p, id, ability) {
		return nil, fmt.Errorf("tapping %s for mana: %w", c.Name, ErrActivationCondition) // 602.5b
	}
	if err := checkCost(w, g, p, id, abilityPayment(id, ability, spendOn(w, p, ability)), 0, nil); err != nil {
		return nil, fmt.Errorf("tapping %s for mana: %w", c.Name, err) // 605.3, 602.2b
	}
	return ability, nil
}

// checkManaSource returns why player p can't activate a mana ability of the permanent, if they can't.
func checkManaSource(g Asks, p model.PlayerID, id model.ObjectID) error {
	if err := g.CheckInGame(p); err != nil {
		return err
	}
	if !g.HasPriority(p) {
		return rules.ErrNoPriority // 605.3a
	}
	if !g.Controls(p, id) {
		return rules.ErrNoSuchPermanent
	}
	if !g.ActivationAllowance(p)(id) {
		return rules.ErrCantActivate // 602.5, 605.3
	}
	return nil
}

// activateWithPriority activates the ability ([activateManaAbility]) for player p, who has priority and receives it again (117.3c), once they have announced how they pay
// the hybrid mana symbols of its cost (601.2b, 602.2b), and returns why they can't pay it that way, if they can't (601.2h).
func activateWithPriority(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, ability *cardtext.ManaDef, resolve func() model.Mana) error {
	cost := abilityPayment(id, ability, spendOn(w, p, ability))
	pool := spendablePool(w, p, cost.Use())
	cost = announceHybrid(g, p, id, cost, func(half payment.Payment, _ model.Color) int {
		return rankPayable(canPayAnyWay(funds{open: pool}, half, 0, allowing(math.MaxInt), nil, tapLimit{}))
	})
	if err := checkCost(w, g, p, id, cost, 0, nil); err != nil {
		return err
	}
	activateManaAbility(w, g, p, id, cost, resolve, ability)
	g.RetainPriority()
	return nil
}

// ListedManaAbility is a mana ability player p may activate with priority (605.3a): the permanent, which of its abilities it is, its cost,
// whether it can be paid now, and whether the game can't take its activation back ([irreversible]).
type ListedManaAbility struct {
	Object       model.ObjectID
	Ability      model.AbilityID
	Cost         model.Cost
	Payable      bool
	Irreversible bool
}

// ManaAbilities yields the mana abilities of the permanents player p controls, whose abilities allows says they may activate (602.5, 605.3), in the order the permanents
// entered the battlefield. Those whose cost they can't pay now are listed too.
func ManaAbilities(w *world.State, g Asks, p model.PlayerID, allows func(model.ObjectID) bool) iter.Seq[ListedManaAbility] {
	return func(yield func(ListedManaAbility) bool) {
		for _, id := range w.Battlefield() {
			if w.Controller(id) != p {
				continue
			}
			for _, ab := range w.Characteristics(id).Abilities {
				a, ok := ab.Def.(*cardtext.ManaDef)
				if !ok || !allows(id) {
					continue
				}
				payable := checkCost(w, g, p, id, abilityPayment(id, a, spendOn(w, p, a)), 0, nil) == nil && permitted(w, p, id, a)
				if !yield(ListedManaAbility{Object: id, Ability: ab.ID(), Cost: a.Cost, Payable: payable, Irreversible: irreversible(a)}) {
					return
				}
			}
		}
	}
}

// CheckAffordable returns why the cost is refused as soon as it is known, before any choice is waited for, when the player can't pay it any way:
// with the mana in their pool and the mana abilities they could activate, as [canAfford] counts them (601.2g-h).
func CheckAffordable(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) error {
	return checkCost(w, g, p, id, cost, x, usableSources(w, p, manaSources(w, g, p), id, cost))
}

// Affording returns whether player p can afford a cost now, as [canAfford] says with the mana abilities the game could activate for them ([manaSources]):
// of the object, as they would pay it, with X at x. Their permanents are listed once, for all the costs it is asked about (118.3, 601.2g-h).
func Affording(w *world.State, g Asks, p model.PlayerID) func(id model.ObjectID, pay payment.Payment, x int) bool {
	return AffordingWith(w, g, p, g.ActivationAllowance(p))
}

// AffordingUpTo returns what [Affording] does, with the most mana player p could pay a cost with: what is in their pool,
// and the most each permanent the game could tap for mana adds (601.2g). Their permanents are listed once, for both.
func AffordingUpTo(w *world.State, g Asks, p model.PlayerID) (affords func(id model.ObjectID, pay payment.Payment, x int) bool, mana int) {
	sources := manaSources(w, g, p)
	mana = amount(w.Players.Pool(p))
	for _, s := range sources {
		most := 0
		for _, o := range s.options {
			most = max(most, amount(o.mana)-o.asks.ManaValue())
		}
		mana += most
	}
	return func(id model.ObjectID, pay payment.Payment, x int) bool {
		return canAfford(w, g, p, id, pay, x, sources)
	}, mana
}

// AffordingWith is [Affording] with the rules about player p's activations, which a caller that has walked the rules in force already has.
func AffordingWith(w *world.State, g Asks, p model.PlayerID, allows func(model.ObjectID) bool) func(id model.ObjectID, pay payment.Payment, x int) bool {
	sources := manaSourcesWith(w, g, p, allows)
	return func(id model.ObjectID, pay payment.Payment, x int) bool {
		return canAfford(w, g, p, id, pay, x, sources)
	}
}

// ReadyProposal has player p ready the payment of the spell or ability they cast or activate, with the value x announced for X (601.2b, 601.2g-h): it returns the payment
// as announced, which the caller then pays ([PayCost]). If they can't pay it, it returns the reason, as the cast or the activation is then illegal (601.2, 601.2h, 602.2),
// and reverses the mana abilities they activated for it, if it can (734.1, see [activateManaAbilities]).
// The caller has checked that the cost is affordable ([CheckAffordable]), before any choice is waited for; the ways announced for hybrid and Phyrexian mana, or what the player chose, can still make it unpayable.
func ReadyProposal(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) (payment.Payment, error) {
	cost, undo, err := readyPayment(w, g, p, id, cost, x)
	if err != nil {
		undo()
	}
	return cost, err
}

// readyPayment has player p announce how they pay the hybrid and Phyrexian mana symbols of the cost (601.2b), then activate mana abilities while the mana in their pool doesn't pay it (601.2g),
// and checks the cost (601.2h). It is the one way to a payment, of a spell cast with priority or as another resolves, of an activated ability ([ReadyProposal]),
// of a cost an effect asks for ([MayPayMana]) and of a declaration of attackers ([PayDeclaration]). It returns the payment as announced, what undoes the mana abilities activated,
// reporting whether it could, and why they can't pay it, if they can't.
func readyPayment(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, cost payment.Payment, x int) (announced payment.Payment, undo func() (reversed bool), err error) {
	sources := usableSources(w, p, manaSources(w, g, p), id, cost)
	announced = announceSpellHybrid(w, g, p, id, cost, x, sources)
	announced = announcePhyrexian(w, g, p, id, announced, x, sources)
	undo = activateManaAbilities(w, g, p, id, announced, x)
	return announced, undo, checkCost(w, g, p, id, announced, x, nil)
}

// announceSpellHybrid has player p announce how they pay the hybrid mana symbols of the cost of a spell or an ability ([announceHybrid]), put first the half that leaves it payable
// with the mana abilities of the sources, which they may still activate to pay (601.2g), ranked as [rankHalf] says.
// It doesn't look at what the cost names, which the mana's tapping may disqualify ([namedLimit]): the half put first may then be one that can't be paid.
func announceSpellHybrid(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, pay payment.Payment, x int, sources []manaSource) payment.Payment {
	if pay.Cost().Mana.Hybrid == (model.HybridMana{}) {
		return pay
	}
	pool, life := fundsFor(w, p, pay.Use(), sources), rules.PayableLife(w, w.Players, p)
	return announceHybrid(g, p, id, pay, func(half payment.Payment, color model.Color) int {
		return rankHalf(pool, half, color, x, allowing(life), sources)
	})
}

// announceHybrid has player p announce, for each hybrid mana symbol of the cost, which of its halves they intend to pay (601.2b, 602.2b, 107.4e), before the total cost is paid (601.2h),
// and returns the payment as they announced it, each symbol a colored one. Both halves are offered for every symbol, whatever the player can pay, as announcing what they can't
// makes the cast or activation illegal (601.2h), which [checkCost] finds; the one of the lower rank comes first, [math.MaxInt] ranking what can't be paid, so that engine.DefaultChooser
// announces a legal one if there is one.
func announceHybrid(g Asks, p model.PlayerID, id model.ObjectID, pay payment.Payment, rank func(half payment.Payment, color model.Color) int) payment.Payment {
	for symbol := model.HybridSymbolWU; symbol <= model.HybridSymbolGU; symbol++ {
		halves := symbol.Halves()
		for pay.Cost().Mana.Hybrid[symbol] > 0 {
			options := []choices.Option{{Kind: choices.OptionKindMana, Color: halves[0]}, {Kind: choices.OptionKindMana, Color: halves[1]}}
			if rank(pay.PayingHybrid(symbol, halves[1]), halves[1]) < rank(pay.PayingHybrid(symbol, halves[0]), halves[0]) {
				slices.Reverse(options)
			}
			chosen := g.Choose(choices.Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionPayHybrid}, Options: options, Least: 1, Most: 1})
			pay = pay.PayingHybrid(symbol, chosen[0].Color)
		}
	}
	return pay
}

// rankPayable ranks a half of a hybrid mana symbol for [announceHybrid] by whether it can be paid.
func rankPayable(can bool) int {
	if can {
		return 0
	}
	return math.MaxInt
}

// announcePhyrexian has player p announce, for each Phyrexian mana symbol of the cost, whether they intend to pay 2 life or one mana of its color (601.2b, 602.2b, 107.4f),
// before the total cost is determined (601.2f) and paid (601.2h), and returns the payment as they announced it: the mana as colored mana symbols, the life with the life the cost has them pay.
// Both ways are offered for every symbol, whatever the player can pay: an announcement the player can't pay is an illegal one (601.2h), which [checkCost] finds.
// Mana comes first when the mana pays the cost that way, and life first otherwise, so that engine.DefaultChooser announces the legal way if there is one.
// It doesn't look at what the cost names, which the mana's tapping may disqualify ([namedLimit]).
// The sources are the mana abilities the player may still activate to pay (601.2g).
func announcePhyrexian(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, pay payment.Payment, x int, sources []manaSource) payment.Payment {
	if pay.Cost().Mana.Phyrexian == (model.Mana{}) {
		return pay
	}
	pool, life := fundsFor(w, p, pay.Use(), sources), rules.PayableLife(w, w.Players, p)
	for color := model.ColorWhite; color <= model.ColorGreen; color++ {
		for pay.Cost().Mana.Phyrexian[color] > 0 {
			withMana, withLife := pay.PayingWithMana(color), pay.PayingWithLife(color)
			options := []choices.Option{{Kind: choices.OptionKindMana, Color: color}, {Kind: choices.OptionKindNumber, Number: payment.PhyrexianLife}}
			if !canPayAnyWay(pool, withMana, x, allowing(life), sources, tapLimit{}) {
				slices.Reverse(options)
			}
			chosen := g.Choose(choices.Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionPayPhyrexian}, Options: options, Least: 1, Most: 1})
			pay = withMana
			if chosen[0].Kind == choices.OptionKindNumber {
				pay = withLife
			}
		}
	}
	return pay
}

// activateManaAbilities has player p, as the Chooser does for them, activate mana abilities (601.2g) of permanents they control while the mana in their pool doesn't pay the cost,
// each only if the mana it adds brings them closer to paying it, and returns what undoes it: a player may reverse the mana abilities they activated for a cast
// that turns out illegal (734.1), and the game does, so the permanents tapped are untapped, the pool is as it was, the abilities that triggered on their tapping (603.2) are gone,
// and the game's observer isn't told of any of it.
// The game doesn't reverse an [irreversible] one, and once one is activated it reverses none: the permanents stay tapped, the mana stays in the pool, and what triggered
// waits. That is the engine's limit, not 734.1's, which lets the player reverse them (#625).
// Mana abilities don't use the stack (605.3b), and no player receives priority: what triggered waits until they do, but a triggered mana ability resolves at once (605.4a).
// A permanent the cost taps isn't offered ([usableSources]).
func activateManaAbilities(w *world.State, g Asks, p model.PlayerID, spell model.ObjectID, cost payment.Payment, x int) (undo func() (reversed bool)) {
	restorePool := w.Players.SavePool(p)
	pending, held := g.WaitingTriggers(), g.HeldEvents()
	var tapped []model.ObjectID
	reversible := true
	undo = func() bool {
		if !reversible {
			return false
		}
		for _, id := range tapped {
			g.SetTapped(id, false)
		}
		restorePool()
		g.ForgetTriggersSince(pending)
		g.ForgetHeldEvents(held, g.HeldEvents()) // the tapping and the untapping alike
		return true
	}
	// Its one caller, [readyPayment], has announced the cost's hybrid and Phyrexian mana symbols ([announceHybrid], [announcePhyrexian]), so none is left (107.4e-f), and [unpaid] doesn't count them.
	for want := cost.Cost().Mana.WithX(x); unpaid(want, spendablePool(w, p, cost.Use())) != (model.ManaCost{}); {
		offer := offeringFor(w, g, p, spell, cost, x, want, usableSources(w, p, manaSources(w, g, p), spell, cost))
		options := offeredMana(w, g, spell, cost, offer)
		c := choices.Choice{Player: p, Object: spell, Purpose: model.Purpose{Action: model.ActionActivateMana}, Options: options, Most: 1}
		chosen := g.Choose(c)
		if len(chosen) == 0 {
			return undo
		}
		o := chosen[0]
		ability := manaAt(w.Characteristics(o.Object), o.Number) // one of those offered, which tap their permanent
		added, _ := manaAdded(w, p, o.Object, ability, ManaChoice{Ability: o.Number, Color: o.Color})
		activation := abilityPayment(o.Object, ability, spendOn(w, p, ability)).Keeping(want.Symbols)
		activation = announceHybrid(g, p, o.Object, activation, func(half payment.Payment, _ model.Color) int {
			return rankPayable(offer.helpsPaying(o, half.Cost().Mana))
		})
		activateManaAbility(w, g, p, o.Object, activation, func() model.Mana { return added }, ability)
		tapped = append(tapped, o.Object)
		reversible = reversible && !irreversible(ability)
	}
	return undo
}

// offeringFor returns the offer of the mana abilities of the sources to player p as they want the mana for the cost of the object ([offering]), with x as the value of X,
// whose life stays theirs to pay (119.4).
func offeringFor(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, pay payment.Payment, x int, want model.ManaCost, sources []manaSource) offering {
	return offering{
		player: p, cost: want, pool: fundsFor(w, p, pay.Use(), sources), life: rules.PayableLife(w, w.Players, p), allows: allowing(rules.PayableLife(w, w.Players, p)).keeping(pay.Life(x)), sources: sources, limit: namedLimit(w, g, p, id, pay),
		now: func(source model.ObjectID, o manaOption) (payable model.Mana, can bool) {
			if !o.asksMana() && o.life == 0 {
				return payable, true
			}
			a := manaAt(w.Characteristics(source), o.ability)
			cost := abilityPayment(source, a, spendOn(w, p, a))
			return spendablePool(w, p, cost.Use()), checkCost(w, g, p, source, cost, 0, nil) == nil
		},
	}
}

// offeredMana returns the ways the offer has for the cost of the object ([offering.ways]), which the game's checks compare with those found in full.
func offeredMana(w *world.State, g Asks, id model.ObjectID, pay payment.Payment, offer offering) []choices.Option {
	options := offer.ways()
	if namesSomething(pay.Cost()) && w.Checks.Sampled(&w.Checks.Tapping) {
		full := offer
		full.limit = exhaustiveLimit(w, g, offer.player, id, pay)
		if ways := full.ways(); !slices.Equal(options, ways) {
			w.Checks.Report(fmt.Errorf("%w: the mana sources offered for object %d's cost are %v, want %v", layers.ErrRecomputed, id, options, ways))
		}
	}
	return options
}

// offering is what a player who wants mana for a cost could activate now: the cost, the mana they have, what they may use up for more, the sources and what they ask of them.
type offering struct {
	player  model.PlayerID
	cost    model.ManaCost
	pool    funds
	life    int // what they can pay, which is what is left of their life
	allows  allowance
	sources []manaSource
	now     func(model.ObjectID, manaOption) (model.Mana, bool) // whether a way can be activated now, and the mana that may pay it (106.6)
	limit   tapLimit
}

// helpful returns the ways of the sources that leave the cost payable and whose mana brings it closer ([offering.brings]).
// Mana may have to change color on the way, bringing nothing closer at first: if none does, those that leave it payable.
func (f offering) helpful() []choices.Option {
	if options := f.waysWhere(f.brings); len(options) > 0 {
		return options
	}
	return f.waysWhere(func(model.ObjectID, manaOption, funds) bool { return true })
}

// waysWhere returns the ways of the sources that leave the cost payable ([offering.helps]) and leave funds that wanted holds of.
func (f offering) waysWhere(wanted func(model.ObjectID, manaOption, funds) bool) []choices.Option {
	var options []choices.Option
	like := f.limit.firstAlike(f.sources)
	of := make(map[model.ObjectID][]choices.Option, len(like)) // the helpful ways of the sources that others are alike
	for i, s := range f.sources {
		if first, ok := like[s.id]; ok {
			for _, o := range of[first] {
				o.Object = s.id
				options = append(options, o)
			}
			continue
		}
		before := len(options)
		others := f.without(i) // once for all its ways
		for _, o := range s.options {
			if f.helps(s.id, others, o, o.asks, wanted) {
				options = append(options, choices.Option{Kind: choices.OptionKindObject, Object: s.id, Number: o.ability, Color: o.color})
			}
		}
		if f.limit.stays != nil {
			of[s.id] = options[before:len(options):len(options)]
		}
	}
	return options
}

// helpsPaying reports whether the way offered still leaves the cost payable if the mana it asks is paid as given, as a half of a hybrid symbol is (107.4e).
func (f offering) helpsPaying(offered choices.Option, asks model.ManaCost) bool {
	for i, s := range f.sources {
		if s.id != offered.Object {
			continue
		}
		return slices.ContainsFunc(s.options, func(o manaOption) bool {
			return o.ability == offered.Number && o.color == offered.Color && f.helps(s.id, f.without(i), o, asks, func(model.ObjectID, manaOption, funds) bool { return true })
		})
	}
	return false
}

// without returns the sources but the one of the index.
func (f offering) without(i int) []manaSource { return slices.Delete(slices.Clone(f.sources), i, i+1) }

// helps reports whether the way of activating a mana ability of the source can be activated now, paying asks, and leaves funds that wanted holds of and with which the cost
// is payable by the other sources, within the limit of what the cost names. What is asked is paid from the pool with what may pay it (106.6).
func (f offering) helps(id model.ObjectID, others []manaSource, o manaOption, asks model.ManaCost, wanted func(model.ObjectID, manaOption, funds) bool) bool {
	payable, can := f.now(id, o)
	left, within := f.allows.activate(o)
	if !within || !can {
		return false
	}
	rest := f.limit.tapping(id)
	return anyPaying(f.pool.open, payable, asks, func(paid model.Mana) bool {
		after := funds{open: paid, reserved: f.pool.reserved}.with(o)
		return wanted(id, o, after) && canPayReserving(after, f.cost, left, others, rest)
	})
}

// brings reports whether the funds the way of activating the source leaves are closer to paying the cost, or bring the mana another source asks closer ([bringsCloser]).
func (f offering) brings(id model.ObjectID, o manaOption, after funds) bool {
	if shortfall(f.cost, after.total()) < shortfall(f.cost, f.pool.total()) {
		return true
	}
	if o.reserved && o.also == (model.Mana{}) {
		return false
	}
	open := unpaid(f.cost, f.pool.reserved) // what the open mana has to pay
	return slices.ContainsFunc(f.sources, func(other manaSource) bool {
		return other.id != id && slices.ContainsFunc(other.options, func(e manaOption) bool { return e.asksMana() && bringsCloser(open, e.asks, f.pool.open, after.open) })
	})
}

// manaSources returns the permanents player p controls that the game could tap for mana to pay a cost for them (601.2g, 605.3a): those that can be tapped for mana,
// with each way of activating their mana abilities. The [irreversible] ones are among them: the player may activate any mana ability as they pay (601.2g, 605.3a),
// and the game activates none they don't choose.
func manaSources(w *world.State, g Asks, p model.PlayerID) []manaSource {
	return manaSourcesWith(w, g, p, g.ActivationAllowance(p))
}

// manaSourcesWith is [manaSources] with the rules about player p's activations:
// a permanent whose mana abilities a rule keeps player p from activating is none (602.5, 605.3).
func manaSourcesWith(w *world.State, g Asks, p model.PlayerID, allows func(model.ObjectID) bool) []manaSource {
	triggered := triggeredManaAbilities(w, p)
	var sources []manaSource
	for _, id := range w.Battlefield() {
		// Every mana ability taps its permanent: [model.ManaAbility]'s Check has a reversible one do so; the catalog's irreversible ones do too.
		if w.Controller(id) != p || !canTapForMana(w, g, id) || !allows(id) {
			continue
		}
		var options []manaOption
		for i, ab := range w.Characteristics(id).Abilities {
			a, ok := ab.Def.(*cardtext.ManaDef)
			if !ok {
				continue
			}
			first := len(options)
			options = appendWays(options, w, p, id, a, i)
			asks := abilityPayment(id, a, spendOn(w, p, a)).Cost().Mana
			for j := first; j < len(options); j++ {
				options[j].asks = asks
			}
			if a.Damage > 0 {
				preventing(g, options[first:], damageOf(p, id, a))
			}
			addTriggered(options[first:], triggered, a)
		}
		if len(options) > 0 {
			sources = append(sources, manaSource{id: id, options: options})
		}
	}
	return sources
}

// damageOf returns the damage the mana ability of the permanent deals to player p, who activates it (605.3b).
func damageOf(p model.PlayerID, id model.ObjectID, a *cardtext.ManaDef) model.ProposedDamage {
	return model.ProposedDamage{Source: id, Amount: a.Damage, To: model.RecipientPlayer(p)}
}

// preventing has the ways of a mana ability, which deal the damage d, count what would be prevented of it (601.2g-h, 615).
func preventing(g Asks, ways []manaOption, d model.ProposedDamage) {
	all, shields := g.WouldPrevent(d)
	for i := range ways {
		ways[i].shield = shields
		if all {
			ways[i].damage = 0
		}
	}
}

// appendWays appends the ways player p can activate the mana ability of the index: one for each color it lets them choose, with the mana it then adds (605.3b),
// and one for an ability that makes no choice.
func appendWays(ways []manaOption, w *world.State, p model.PlayerID, id model.ObjectID, a *cardtext.ManaDef, index int) []manaOption {
	if !permitted(w, p, id, a) {
		return ways
	}
	for color := model.Color(0); color <= model.ColorColorless; color++ {
		added, err := manaAdded(w, p, id, a, ManaChoice{Ability: index, Color: color})
		if err != nil {
			continue
		}
		way := manaOption{ability: index, color: color, mana: added, life: a.Cost.LifeFor(0), damage: a.Damage, sacrifice: a.Cost.SacrificeSelf, irreversible: irreversible(a)}
		if !a.Terms.IsZero() {
			way.terms = &a.Terms
		}
		ways = append(ways, way)
		if a.Kind == model.ManaAbilityKindFixed {
			break // it makes no choice of color
		}
	}
	return ways
}

// permitted reports whether what it takes to activate the mana ability of the permanent holds, "Activate only if ..." (602.5b).
func permitted(w *world.State, p model.PlayerID, id model.ObjectID, a *cardtext.ManaDef) bool {
	return a.Condition == nil || a.Condition(w.View(id, p))
}

// canTapForMana reports whether the permanent can be tapped to activate one of its mana abilities: see [CheckTap].
func canTapForMana(w *world.State, g Asks, id model.ObjectID) bool { return CheckTap(w, g, id) == nil }

// CheckTap returns why the permanent can't be tapped to pay a {T} cost, if it can't: it is already tapped (107.5),
// or it is a creature its controller hasn't controlled continuously since their most recent turn began (302.6).
func CheckTap(w *world.State, g Asks, id model.ObjectID) error {
	if w.Objects.Object(id).Tapped() {
		return ErrTapped
	}
	if g.IsSummoningSick(id) {
		return ErrSummoningSick
	}
	return nil
}

// manaAdded returns the mana the ability of the permanent adds for player p with the choice they made, or why the choice is illegal.
func manaAdded(w *world.State, p model.PlayerID, id model.ObjectID, ability *cardtext.ManaDef, choice ManaChoice) (model.Mana, error) {
	mana, err := manaOfKind(w, p, id, ability, choice)
	if err != nil {
		return model.Mana{}, err
	}
	times := timesAdded(w, p, id, ability)
	for color := range mana {
		mana[color] *= times
	}
	return mana, nil
}

// timesAdded returns how many times the ability of the permanent player p controls adds what its kind says, as it would resolve now (608.2h).
func timesAdded(w *world.State, p model.PlayerID, id model.ObjectID, ability *cardtext.ManaDef) int {
	if ability.Amount == nil {
		return 1
	}
	return max(ability.Amount(w.View(id, p)), 0) // 107.1b
}

// manaOfKind returns the mana the ability's kind adds once for player p with the choice they made, or why the choice is illegal.
func manaOfKind(w *world.State, p model.PlayerID, id model.ObjectID, ability *cardtext.ManaDef, choice ManaChoice) (model.Mana, error) {
	switch ability.Kind {
	case model.ManaAbilityKindFixed:
		return ability.Mana, nil
	case model.ManaAbilityKindCommanderIdentity:
		if len(w.Objects.Commanders(p)) == 0 {
			return model.Mana{}, nil // 903.4f: without a commander, the ability adds nothing
		}
		added, err := oneOf(commanderIdentityColors(w, p), choice.Color)
		if errors.Is(err, ErrColorCantBeAdded) {
			return model.Mana{}, ErrColorNotInIdentity
		}
		return added, err
	case model.ManaAbilityKindAnyColor:
		return oneOf(allFiveColors(), choice.Color)
	case model.ManaAbilityKindOpponentLandColor:
		colors := colorsOpponentsLandsCouldProduce(w, p)
		if colors == 0 {
			return model.Mana{}, nil // 106.7: no land could produce a color, so the ability adds nothing
		}
		return oneOf(colors, choice.Color)
	case model.ManaAbilityKindChosenColor:
		colors := chosenColor(w, p, id)
		if colors == 0 {
			return model.Mana{}, nil // 607.5a: it chose no color, so the ability adds nothing
		}
		return oneOf(colors, choice.Color)
	}
	return model.Mana{}, nil
}

// colorsOpponentsLandsCouldProduce returns the colors of mana the lands player p's opponents control could produce (106.7).
// A land that adds what a land of its own controller's opponents could is followed to those lands, each player's being looked at once,
// so that abilities that only look at one another add no color.
func colorsOpponentsLandsCouldProduce(w *world.State, p model.PlayerID) colorSet {
	var colors colorSet
	lookers := []model.PlayerID{p} // the players whose opponents' lands are looked at
	for i := 0; i < len(lookers); i++ {
		for _, id := range w.Battlefield() {
			controller := w.Controller(id)
			if controller == lookers[i] || !w.Characteristics(id).Types.Has(model.CardTypeLand) {
				continue
			}
			could, atOpponents := colorsCouldProduce(w, id)
			colors |= could
			if atOpponents && !slices.Contains(lookers, controller) {
				lookers = append(lookers, controller)
			}
		}
	}
	return colors
}

// colorsCouldProduce returns the colors of mana the permanent's mana abilities could add of themselves, whatever their costs and whether they can be activated now (106.7),
// and whether one of them adds what a land an opponent of its controller controls could produce, which is for the caller to follow.
func colorsCouldProduce(w *world.State, id model.ObjectID) (colors colorSet, atOpponents bool) {
	for _, ab := range w.Characteristics(id).Abilities {
		a, ok := ab.Def.(*cardtext.ManaDef)
		if !ok || timesAdded(w, w.Controller(id), id, a) == 0 { // 106.7: it would produce no mana
			continue
		}
		switch a.Kind {
		case model.ManaAbilityKindFixed:
			colors |= colorsWhere(func(c model.Color) bool { return a.Mana[c] > 0 })
		case model.ManaAbilityKindAnyColor:
			colors |= allFiveColors()
		case model.ManaAbilityKindCommanderIdentity:
			colors |= commanderIdentityColors(w, w.Controller(id))
		case model.ManaAbilityKindOpponentLandColor:
			atOpponents = true
		case model.ManaAbilityKindChosenColor:
			colors |= chosenColor(w, w.Controller(id), id)
		}
	}
	return colors, atOpponents
}

// chosenColor returns the color the permanent player p controls chose, empty if it chose none (607.2d, 607.5a).
func chosenColor(w *world.State, p model.PlayerID, id model.ObjectID) colorSet {
	chosen := w.View(id, p).Object(id).Chosen.Color
	return colorsWhere(func(c model.Color) bool { return c == chosen })
}

// commanderIdentityColors returns the colors of player p's commanders' color identity (903.4), empty without a commander (903.4f).
func commanderIdentityColors(w *world.State, p model.PlayerID) colorSet {
	identity, _ := CommanderIdentity(w, p)
	return colorsWhere(identity.Has)
}

// CommanderIdentity returns the color identity of player p's commanders (903.4), and whether it is defined, which it isn't without a commander (903.4f).
func CommanderIdentity(w *world.State, p model.PlayerID) (colors model.Colors, defined bool) {
	commanders := w.Objects.Commanders(p)
	for _, commander := range commanders {
		colors |= w.Objects.Card(commander).Entry().ColorIdentity // of both, for a player with two (702.124c)
	}
	return colors, len(commanders) > 0
}

// activateManaAbility has player p pay the cost of the ability of the permanent they control ([PayCost], [abilityPayment] the payment), as for any activated ability (605.3), then adds to their pool the mana resolve returns as the ability
// resolves at once (605.3b), and the permanent deals them the damage, if any; abilities trigger on it being tapped for mana once the mana is produced (106.12a),
// and the triggered mana abilities among them resolve at once (605.4a).
// It is the one way a mana ability is activated, by the player or to pay a cost (601.2g):
// the caller gives priority back, as a player who pays doesn't receive it until what they pay for is cast or activated.
func activateManaAbility(w *world.State, g Asks, p model.PlayerID, id model.ObjectID, cost payment.Payment, resolve func() model.Mana, ability *cardtext.ManaDef) {
	PayCost(w, g, p, id, cost, 0)
	added := resolve()
	w.Players.AddMana(p, added, ability.Terms, id)
	if added != (model.Mana{}) { // 106.12a: only an ability that produces mana
		w.Record(model.TappedForMana{Permanent: id, Player: p}, g)
	}
	g.DealDamage([]model.ProposedDamage{damageOf(p, id, ability)})
	for _, t := range triggeredManaAbilities(w, p) {
		w.Players.AddMana(p, t.adds(ability, added), model.ManaTerms{}, t.source)
	}
}
