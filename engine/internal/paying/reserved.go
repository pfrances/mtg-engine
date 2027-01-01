package paying

import (
	"slices"

	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// funds is mana that may be spent on a cost, split by whether it may also pay what a mana ability asks (106.6, 601.2h): the search for a way to pay
// spends what is reserved on the cost alone, as no mana ability that asks mana may be paid with it.
//
// What is reserved is refused by every such ability.
// TODO(#158): with two that are refused different mana, an ability of an artifact and one of a land, the search still counts for either what only the other
// may be paid with: a cost that needs it is then reported payable, and reversed as it is paid (734.1).
type funds struct{ open, reserved model.Mana }

// total returns the mana, whatever else it may pay.
func (f funds) total() model.Mana { return withMana(f.open, f.reserved) }

// with returns the funds with the mana the way of activating adds: what its terms keep from every ability that asks mana is reserved.
func (f funds) with(o manaOption) funds {
	open := o.mana
	if o.reserved {
		open = o.also
		for color, n := range o.mana {
			f.reserved[color] += n - o.also[color]
		}
	}
	f.open.Add(open)
	return f
}

// fundsFor returns the mana of player p's pool that may be spent on the use, what none of the sources' abilities that ask mana may be paid with being reserved.
func fundsFor(w *world.State, p model.PlayerID, use model.ManaUse, sources []manaSource) funds {
	pool := spendablePool(w, p, use)
	if pool == (model.Mana{}) || !slices.ContainsFunc(sources, manaSource.asksMana) {
		return funds{open: pool}
	}
	var payable model.Mana // of each type, the most one of the abilities may be paid with
	for _, s := range sources {
		if !s.asksMana() {
			continue
		}
		for color, n := range spendablePool(w, p, model.ManaUse{Source: s.id}) {
			payable[color] = max(payable[color], n)
		}
	}
	var f funds
	for color, n := range pool {
		f.open[color] = min(n, payable[color])
		f.reserved[color] = n - f.open[color]
	}
	return f
}

// markReserved marks, in new lists, the ways of the sources whose mana no ability of them that asks mana may be paid with (106.6).
// A way that asks life is left unmarked: the catalog has none whose mana carries terms.
func markReserved(w *world.State, p model.PlayerID, sources []manaSource) {
	var asking []model.ManaUse
	for _, s := range sources {
		if s.asksMana() {
			asking = append(asking, model.ManaUse{Source: s.id})
		}
	}
	if len(asking) == 0 {
		return
	}
	for i := range sources {
		if !sources[i].restricted() {
			continue
		}
		options := slices.Clone(sources[i].options)
		for j, o := range options {
			allows := func(use model.ManaUse) bool { return allows(w, p, sources[i].id, *o.terms, use) }
			options[j].reserved = o.terms != nil && o.life == 0 && !slices.ContainsFunc(asking, allows)
		}
		sources[i].options = options
	}
}

// canPayReserving reports what [canPayWith] does, the reserved mana, that of the pool and that the sources add, paying the cost alone and nothing the other sources ask
// (106.6, 601.2h). It tries each way of activating a source that reserves mana and asks nothing, and leaving it for its other ways, then searches the sources left:
// where one of them asks mana and reserves what it adds, [canPayChaining] keeps that apart.
// Sources alike are tried in one order only ([tapLimit.after]), so what it tries grows with how many are alike as the choices of that many ways among theirs.
func canPayReserving(pool funds, cost model.ManaCost, allows allowance, sources []manaSource, limit tapLimit) bool {
	i := slices.IndexFunc(sources, manaSource.reserves)
	if i < 0 {
		return canPayWith(pool.open, unpaid(cost, pool.reserved), allows, sources, limit)
	}
	s := sources[i]
	others := slices.Delete(slices.Clone(sources), i, i+1)
	for j, o := range s.options {
		left, within := allows.take(o)
		if o.reservedAskingNothing() && within && canPayReserving(pool.with(o), cost, left, limit.after(others, s, j), limit.tapping(s.id)) {
			return true
		}
	}
	return canPayReserving(pool, cost, allows, limit.after(sources, s, len(s.options)), limit)
}
