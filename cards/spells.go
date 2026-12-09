package cards

import "mtg-engine/model"

// Counter target spell unless its controller pays {3}.
func manaLeak() *model.OracleCard {
	return model.Instant(model.CopiableValues{Name: "Mana Leak", ManaCost: cost(1, blue),
		Oracle: "Counter target spell unless its controller pays {3}.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetSpell(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, spell := range targets {
					if !ctx.MayPayMana(ctx.Object(spell).Controller, cost(3)) {
						ctx.Counter(spell)
					}
				}
			})},
		},
	})
}

// Proliferate. Draw a card.
func steadyProgress() *model.OracleCard {
	return model.Instant(model.CopiableValues{Name: "Steady Progress", ManaCost: cost(2, blue),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Proliferate()
				ctx.Draw(1, ctx.You())
			})},
		},
	})
}

// Counter target spell.
func counterspell() *model.OracleCard {
	return model.Instant(model.CopiableValues{Name: "Counterspell", ManaCost: cost(0, blue, blue),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetSpell(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Counter(targets...) })},
		},
	})
}

// searchesForABasicLand has the player search their library for a basic land card, put it onto the battlefield under their control, then shuffle.
func searchesForABasicLand(ctx model.Ctx, p model.PlayerID, tapped bool) {
	if land, ok := ctx.Search(p, basicLand()); ok {
		ctx.PutOntoBattlefieldUnder(p, tapped, land)
	}
	ctx.Shuffle(p) // 701.24a: even a search that finds nothing
}

// Exile target creature. Its controller may search their library for a basic land card, put that card onto the battlefield tapped, then shuffle.
func pathToExile() *model.OracleCard {
	return model.Instant(model.CopiableValues{Name: "Path to Exile", ManaCost: cost(0, white),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Exile(targets...)
				for _, target := range targets {
					searchesForABasicLand(ctx, ctx.Object(target).Controller, true) // as it last was (608.2h)
				}
			})},
		},
	})
}

// Destroy target permanent an opponent controls. Its controller may search their library for a basic land card, put it onto the battlefield, then shuffle.
func assassinsTrophy() *model.OracleCard {
	return model.Instant(model.CopiableValues{Name: "Assassin's Trophy", ManaCost: cost(0, black, green),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(anOpponentControls(model.ObjectFilter{})), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Destroy(targets...)
				for _, target := range targets {
					searchesForABasicLand(ctx, ctx.Object(target).Controller, false)
				}
			})},
		},
	})
}

// Exile target nonland permanent. You lose 3 life.
func anguishedUnmaking() *model.OracleCard {
	return model.Instant(model.CopiableValues{Name: "Anguished Unmaking", ManaCost: cost(1, white, black),
		Oracle: "Exile target nonland permanent. You lose 3 life.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(nonland()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Exile(targets...)
				ctx.LoseLife(3, ctx.You())
			})},
		},
	})
}

// searchToBattlefield returns the spell "Search your library for a [card], put it onto the battlefield [tapped], then shuffle".
func searchToBattlefield(name string, f model.ObjectFilter, tapped bool) *model.OracleCard {
	return model.Sorcery(model.CopiableValues{Name: name, ManaCost: cost(1, green),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				if found, ok := ctx.Search(ctx.You(), f); ok {
					ctx.PutOntoBattlefieldUnder(ctx.You(), tapped, found)
				}
				ctx.Shuffle(ctx.You())
			})},
		},
	})
}

// Search your library for a Plains, Island, Swamp, or Mountain card, put it onto the battlefield tapped, then shuffle.
func farseek() *model.OracleCard {
	return searchToBattlefield("Farseek", model.ObjectFilter{Subtypes: model.ListOf("Plains", "Island", "Swamp", "Mountain")}, true)
}

// Search your library for a Forest card, put that card onto the battlefield, then shuffle.
func naturesLore() *model.OracleCard {
	return searchToBattlefield("Nature's Lore", model.ObjectFilter{Subtypes: model.ListOf("Forest")}, false)
}

// Search your library for a Forest card, put that card onto the battlefield, then shuffle.
func threeVisits() *model.OracleCard {
	return searchToBattlefield("Three Visits", model.ObjectFilter{Subtypes: model.ListOf("Forest")}, false)
}

// Search your library for a card, put that card into your hand, then shuffle.
func demonicTutor() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{Name: "Demonic Tutor", ManaCost: cost(1, black),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				if found, ok := ctx.Search(ctx.You(), model.ObjectFilter{}); ok {
					ctx.ReturnToHand(found)
				}
				ctx.Shuffle(ctx.You())
			})},
		},
	})
}

// Target creature you control deals damage equal to its power to target creature you don't control. Each opponent gets a poison counter.
func infectiousBite() *model.OracleCard {
	return model.Instant(model.CopiableValues{Name: "Infectious Bite", ManaCost: cost(1, green),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.OnTwo(model.TargetPermanent(creatureYouControl()), model.TargetPermanent(anOpponentControls(creature())),
				func(ctx model.Ctx, biters, bitten []model.ObjectID) {
					if len(biters) > 0 && len(bitten) > 0 { // 608.2b: the damage needs both
						ctx.Damage(biters[0], ctx.Object(biters[0]).Power, model.RecipientObject(bitten[0]))
					}
					ctx.GetCounters(model.CounterKindPoison, 1, ctx.Opponents()...)
				})},
		},
	})
}

// Target player draws X cards.
func strokeOfGenius() *model.OracleCard {
	return model.Instant(model.CopiableValues{Name: "Stroke of Genius", ManaCost: model.ManaCost{Symbols: model.Mana{blue: 1}, Generic: 2, X: 1},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetAPlayer(nil), func(ctx model.Ctx, players []model.PlayerID) { ctx.Draw(ctx.X(), players...) })},
		},
	})
}

// Counter target spell if its controller is poisoned, having a poison counter (122.1f).
func corruptedResolve() *model.OracleCard {
	return model.Instant(model.CopiableValues{Name: "Corrupted Resolve", ManaCost: cost(1, blue),
		Oracle: "Counter target spell if its controller is poisoned.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetSpell(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, target := range targets {
					if ctx.PoisonCounters(ctx.Object(target).Controller) > 0 {
						ctx.Counter(target)
					}
				}
			})},
		},
	})
}

// Draw a card for each creature you control.
func collectiveUnconscious() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{Name: "Collective Unconscious", ManaCost: cost(4, green, green),
		Oracle: "Draw a card for each creature you control.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(len(ctx.Permanents(creatureYouControl())), ctx.You())
			})},
		},
	})
}

// Target creature gets -4/-4 until end of turn. Proliferate.
func drownInIchor() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{Name: "Drown in Ichor", ManaCost: cost(1, black),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.ModifyPT{PT: model.PT{Power: -4, Toughness: -4}}}})
				ctx.Proliferate()
			})},
		},
	})
}

// As an additional cost to cast this spell, pay X life. All creatures get -X/-X until end of turn.
func toxicDeluge() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name: "Toxic Deluge", ManaCost: cost(2, black), AdditionalCost: model.Cost{XLife: true},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				x := ctx.X()
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.Matching{Filter: creature()}, Mods: []model.Mod{model.ModifyPT{PT: model.PT{Power: -x, Toughness: -x}}}})
			})},
		},
	})
}

// Each opponent gets a poison counter. Then each creature your opponents control gets -1/-1 until end of turn for each poison counter its controller has.
func phyresisOutbreak() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{Name: "Phyresis Outbreak", ManaCost: cost(2, black),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.GetCounters(model.CounterKindPoison, 1, ctx.Opponents()...)
				for _, p := range ctx.Opponents() {
					n := ctx.PoisonCounters(p)
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(ctx.Permanents(controlledBy(p, creature()))), Mods: []model.Mod{model.ModifyPT{PT: model.PT{Power: -n, Toughness: -n}}}})
				}
			})},
		},
	})
}
