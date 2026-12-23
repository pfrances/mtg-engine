package cards

import "mtg-engine/model"

// Cards that give counters as permanents enter (614.1c) or change the counters put on permanents (614.1a, 122.6), and the one that returns many permanents at once.

func masterBiomancer() *model.OracleCard {
	return model.PartlyWired(creatureCard(face("Master Biomancer", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text: "Each other creature you control enters with a number of additional +1/+1 counters on it equal to this creature's power.",
				Applies: func(v model.View, m model.ProposedZoneChange) bool {
					return m.To == model.ZoneBattlefield && m.Object != v.Source() && m.Controller == v.You() && v.Object(m.Object).Types.Has(model.CardTypeCreature)
				},
				Modify: func(v model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.Counters = m.Counters.With(model.CounterKindPlusOnePlusOne, m.Counters.Of(model.CounterKindPlusOnePlusOne)+v.Object(v.Source()).Power)
					return m
				},
			}}}}},
		},
	})), "entering \"as a Mutant in addition to its other types\": a replacement effect of entering can't change a permanent's types yet (614.12)")
}

func servantOfTheScale() *model.OracleCard {
	return model.PartlyWired(creatureCard(face("Servant of the Scale", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersWithCounters("This creature enters with a +1/+1 counter on it.", model.CounterKindPlusOnePlusOne, 1),
		},
	})), "its triggered ability when it dies, which puts its +1/+1 counters on a creature you control")
}

func mowuLoyalCompanion() *model.OracleCard {
	return creatureCard(face("Mowu, Loyal Companion", model.CopiableValues{
		Keywords: keywords(model.KeywordVigilance, model.KeywordTrample),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedCounters]{
				Text: "If one or more +1/+1 counters would be put on Mowu, that many plus one +1/+1 counters are put on it instead.",
				Applies: func(_ model.View, e model.ProposedCounters) bool {
					return e.Counters.Of(model.CounterKindPlusOnePlusOne) > 0
				},
				Modify: plusOneMore,
				This:   true,
			}}}}},
		},
	}))
}

func conclaveMentor() *model.OracleCard {
	return creatureCard(face("Conclave Mentor", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedCounters]{
				Text: "If one or more +1/+1 counters would be put on a creature you control, that many plus one +1/+1 counters are put on that creature instead.",
				Applies: func(v model.View, e model.ProposedCounters) bool {
					return e.Object != 0 && e.Counters.Of(model.CounterKindPlusOnePlusOne) > 0 && creatureYouControl().Matches(v, v.Object(e.Object))
				},
				Modify: plusOneMore,
			}}}}},
			model.WheneverThat(model.Dies(model.This()), model.DoThat(func(ctx model.Ctx, died model.List[model.LeftZone]) {
				if left, ok := died.First(); ok {
					ctx.GainLife(ctx.Object(left.Object).Power, ctx.You()) // its power as it last existed (608.2h)
				}
			})).Paragraph(2),
		},
	}))
}

// plusOneMore returns the counters put with one more +1/+1 counter: "that many plus one +1/+1 counters".
func plusOneMore(_ model.Replacing, e model.ProposedCounters) model.ProposedCounters {
	e.Counters = e.Counters.With(model.CounterKindPlusOnePlusOne, e.Counters.Of(model.CounterKindPlusOnePlusOne)+1)
	return e
}

// eerieUltimatum returns the permanent cards its caster chooses from their graveyard to the battlefield at once (608.2f), chosen one at a time, each with a name
// none of those chosen before has, until they choose no more.
func eerieUltimatum() *model.OracleCard {
	return model.Sorcery(face("Eerie Ultimatum", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				var chosen []model.ObjectID
				names := map[string]bool{}
				for {
					var among []model.ObjectID
					for _, id := range ctx.Graveyard(ctx.You(), model.ObjectFilter{}) {
						if o := ctx.Object(id); o.Types.IsPermanent() && !names[o.Name] {
							among = append(among, id)
						}
					}
					id, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, among)
					if !ok {
						break
					}
					chosen, names[ctx.Object(id).Name] = append(chosen, id), true
				}
				ctx.PutOntoBattlefield(model.Entering{}, chosen...)
			})},
		},
	}))
}
