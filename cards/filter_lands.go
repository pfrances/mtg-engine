package cards

import "mtg-engine/model"

// filterLand is a land that has "{T}: Add {C}." and "{first/second}, {T}: Add {first}{first}, {first}{second}, or {second}{second}.",
// the latter one ability for each mana it may add, as a choice of mana is written on other lands (106.1b, 107.4e).
func filterLand(name string, symbol model.HybridSymbol) *model.OracleCard {
	halves := symbol.Halves()
	abilities := []model.Ability{model.AddsMana(one(model.ColorColorless))}
	for _, pair := range [][2]model.Color{{halves[0], halves[0]}, {halves[0], halves[1]}, {halves[1], halves[1]}} {
		mana := one(pair[0])
		mana.Add(one(pair[1]))
		abilities = append(abilities, model.ManaAbility{
			Cost: model.Cost{Tap: true, Mana: model.ManaCost{Hybrid: hybridOf(symbol)}},
			Kind: model.ManaAbilityKindFixed,
			Mana: mana,
		})
	}
	return model.Permanent(face(name, model.CopiableValues{Abilities: abilities}))
}

// hybridOf is one hybrid mana symbol of the kind.
func hybridOf(symbol model.HybridSymbol) (h model.HybridMana) {
	h[symbol] = 1
	return h
}

func fetidHeath() *model.OracleCard { return filterLand("Fetid Heath", model.HybridSymbolWB) }

func mysticGate() *model.OracleCard { return filterLand("Mystic Gate", model.HybridSymbolWU) }

func sunkenRuins() *model.OracleCard { return filterLand("Sunken Ruins", model.HybridSymbolUB) }

func gravenCairns() *model.OracleCard { return filterLand("Graven Cairns", model.HybridSymbolBR) }

func fireLitThicket() *model.OracleCard { return filterLand("Fire-Lit Thicket", model.HybridSymbolRG) }

func woodedBastion() *model.OracleCard { return filterLand("Wooded Bastion", model.HybridSymbolGW) }

func ruggedPrairie() *model.OracleCard { return filterLand("Rugged Prairie", model.HybridSymbolRW) }

func floodedGrove() *model.OracleCard { return filterLand("Flooded Grove", model.HybridSymbolGU) }

func cascadeBluffs() *model.OracleCard { return filterLand("Cascade Bluffs", model.HybridSymbolUR) }

func twilightMire() *model.OracleCard { return filterLand("Twilight Mire", model.HybridSymbolBG) }
