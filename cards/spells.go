package cards

import "mtg-engine/model"

func manaLeak() *model.OracleCard {
	return model.Instant(face("Mana Leak", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetSpell(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, spell := range targets {
					if !ctx.MayPayMana(ctx.Object(spell).Controller, cost(3)) {
						ctx.Counter(spell)
					}
				}
			})},
		},
	}))
}

func steadyProgress() *model.OracleCard {
	return model.Instant(face("Steady Progress", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Proliferate()
				ctx.Draw(1, ctx.You())
			})},
		},
	}))
}

func counterspell() *model.OracleCard {
	return model.Instant(face("Counterspell", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetSpell(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Counter(targets...) })},
		},
	}))
}

// searchesForABasicLand has the player search their library for a basic land card, put it onto the battlefield under their control, then shuffle, and returns the permanent put.
func searchesForABasicLand(ctx model.Ctx, p model.PlayerID, tapped bool) []model.ObjectID {
	put := ctx.PutOntoBattlefield(model.Entering{Under: model.ControlOf(p), Tapped: tapped}, ctx.Search(p, 1, basicLand())...)
	ctx.Shuffle(p) // 701.24a: even a search that finds nothing
	return model.Became(put)
}

func pathToExile() *model.OracleCard {
	return model.Instant(face("Path to Exile", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Exile(targets...)
				for _, target := range targets {
					searchesForABasicLand(ctx, ctx.Object(target).Controller, true) // as it last was (608.2h)
				}
			})},
		},
	}))
}

func realityShift() *model.OracleCard {
	return model.Instant(face("Reality Shift", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Exile(targets...)
				for _, target := range targets {
					ctx.Manifest(ctx.Object(target).Controller) // as it last was (608.2h)
				}
			})},
		},
	}))
}

func assassinsTrophy() *model.OracleCard {
	return model.Instant(face("Assassin's Trophy", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(anOpponentControls(model.ObjectFilter{})), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Destroy(targets...)
				for _, target := range targets {
					searchesForABasicLand(ctx, ctx.Object(target).Controller, false)
				}
			})},
		},
	}))
}

func anguishedUnmaking() *model.OracleCard {
	return model.Instant(face("Anguished Unmaking", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(nonland()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Exile(targets...)
				ctx.LoseLife(3, ctx.You())
			})},
		},
	}))
}

// searchToBattlefield returns the spell "Search your library for a [card], put it onto the battlefield [tapped], then shuffle".
func searchToBattlefield(name string, f model.ObjectFilter, tapped bool) *model.OracleCard {
	return model.Sorcery(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.PutOntoBattlefield(model.Entering{Tapped: tapped}, ctx.Search(ctx.You(), 1, f)...)
				ctx.Shuffle(ctx.You())
			})},
		},
	}))
}

func farseek() *model.OracleCard {
	return searchToBattlefield("Farseek", model.ObjectFilter{Subtypes: model.ListOf("Plains", "Island", "Swamp", "Mountain")}, true)
}

func naturesLore() *model.OracleCard {
	return searchToBattlefield("Nature's Lore", model.ObjectFilter{Subtypes: model.ListOf("Forest")}, false)
}

func threeVisits() *model.OracleCard {
	return searchToBattlefield("Three Visits", model.ObjectFilter{Subtypes: model.ListOf("Forest")}, false)
}

func demonicTutor() *model.OracleCard {
	return model.Sorcery(face("Demonic Tutor", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.ReturnToHand(ctx.Search(ctx.You(), 1, model.ObjectFilter{})...)
				ctx.Shuffle(ctx.You())
			})},
		},
	}))
}

func infectiousBite() *model.OracleCard {
	return model.Instant(face("Infectious Bite", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.OnTwo(model.TargetPermanent(creatureYouControl()), model.TargetPermanent(anOpponentControls(creature())),
				func(ctx model.Ctx, biters, bitten []model.ObjectID) {
					if len(biters) > 0 && len(bitten) > 0 { // 608.2b: the damage needs both
						ctx.Damage(biters[0], ctx.Object(biters[0]).Power, model.RecipientObject(bitten[0]))
					}
					ctx.GetCounters(model.CounterKindPoison, 1, ctx.Opponents()...)
				})},
		},
	}))
}

func strokeOfGenius() *model.OracleCard {
	return model.Instant(face("Stroke of Genius", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) { ctx.Draw(ctx.X(), players...) })},
		},
	}))
}

// Counter target spell if its controller is poisoned, having a poison counter (122.1f).
func corruptedResolve() *model.OracleCard {
	return model.Instant(face("Corrupted Resolve", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetSpell(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, target := range targets {
					if ctx.PoisonCounters(ctx.Object(target).Controller) > 0 {
						ctx.Counter(target)
					}
				}
			})},
		},
	}))
}

func collectiveUnconscious() *model.OracleCard {
	return model.Sorcery(face("Collective Unconscious", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(len(ctx.Permanents(creatureYouControl())), ctx.You())
			})},
		},
	}))
}

func drownInIchor() *model.OracleCard {
	return model.Sorcery(face("Drown in Ichor", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: -4, Toughness: -4})}}})
				ctx.Proliferate()
			})},
		},
	}))
}

func toxicDeluge() *model.OracleCard {
	return model.Sorcery(face("Toxic Deluge", model.CopiableValues{
		AdditionalCost: model.Cost{XLife: true},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				x := ctx.X()
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.Matching{Filter: creature()}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: -x, Toughness: -x})}}})
			})},
		},
	}))
}

func phyresisOutbreak() *model.OracleCard {
	return model.Sorcery(face("Phyresis Outbreak", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.GetCounters(model.CounterKindPoison, 1, ctx.Opponents()...)
				for _, p := range ctx.Opponents() {
					n := ctx.PoisonCounters(p)
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(ctx.Permanents(controlledBy(p, creature()))), Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: -n, Toughness: -n})}}})
				}
			})},
		},
	}))
}
