package model_test

import (
	"testing"

	"mtg-engine/model"
)

// draw is a trigger condition.
func draw() model.TriggerCondition[model.StepBegan] { return model.BeginningOfYour(model.StepDraw) }

// each is the trigger condition each event of the type is an occurrence of.
func each[E interface {
	model.Event
	comparable
}]() model.TriggerCondition[E] {
	return model.Each(func(model.View, E) bool { return true })
}

// embedding is a type that embeds an event, which no event is of.
type embedding struct{ model.StepBegan }

func holds(model.View, model.StepBegan) bool { return true }

func creature(abilities ...model.Ability) *model.OracleCard {
	return model.Permanent(model.CopiableValues{Name: "Test Creature", Types: model.NewTypeSet(model.CardTypeCreature), Abilities: model.AbilitiesOf(abilities...)})
}

// foreign is an ability the engine doesn't know.
type foreign struct{ model.Ability }

func nothing(model.Ctx) {}

// TestCheckRejectsWhatIsNotACard checks that a card is rejected when the rules know none like it: without a face (the zero value) or a name (201.1),
// with card types that don't fit (110.4, 308.1), with an ability that lacks a part (113.3a, 603.1, 603.4) or has one twice, functions in no zone (113.6), or with a negative number (107.1b).
func TestCheckRejectsWhatIsNotACard(t *testing.T) {
	t.Parallel()

	spell := model.NewSpellAbility(nothing)
	named := model.CopiableValues{Name: "Test Spell"}
	tests := []struct {
		name    string
		card    *model.OracleCard
		wantErr bool
	}{
		{name: "creature", card: creature()},
		{name: "instant", card: model.Instant(named, spell)},
		{
			name: "kindred_sorcery",
			card: model.Sorcery(model.CopiableValues{Name: "Test Kindred", Types: model.NewTypeSet(model.CardTypeKindred)}, spell),
		},
		{name: "triggered_ability", card: creature(model.Whenever(draw().If(holds), nothing).FunctioningIn(model.ZoneGraveyard))},
		{name: "keywords", card: creature(model.KeywordFlying, model.Toxic(2))},
		{name: "unknown_keyword", card: creature(model.Keyword(0)), wantErr: true},
		{name: "toxic_without_number", card: creature(model.KeywordToxic), wantErr: true},
		{name: "negative_toxic", card: creature(model.Toxic(-1)), wantErr: true},
		{name: "nil_ability", card: creature(nil), wantErr: true},
		{name: "pointer_to_an_ability", card: creature(new(model.TriggeredAbility)), wantErr: true},
		{name: "ability_of_another_package", card: creature(foreign{model.KeywordFlying}), wantErr: true},
		{name: "two_spell_abilities", card: model.Instant(model.Instant(named, spell).Front(), spell), wantErr: true},
		{name: "nil", wantErr: true},
		{name: "no_face", card: &model.OracleCard{}, wantErr: true},
		{name: "no_name", card: model.Instant(model.CopiableValues{}, spell), wantErr: true},
		{name: "no_types", card: model.Permanent(named), wantErr: true},
		{
			name: "permanent_of_an_instant", wantErr: true,
			card: model.Permanent(model.CopiableValues{Name: "Test Card", Types: model.NewTypeSet(model.CardTypeInstant)}),
		},
		{
			name: "instant_creature", wantErr: true,
			card: model.Instant(model.CopiableValues{Name: "Test Card", Types: model.NewTypeSet(model.CardTypeCreature)}, spell),
		},
		{name: "instant_sorcery", card: model.Instant(model.CopiableValues{Name: "Test Card", Types: model.NewTypeSet(model.CardTypeSorcery)}, spell), wantErr: true},
		{name: "unknown_type", card: model.Permanent(model.CopiableValues{Name: "Test Card", Types: model.NewTypeSet(model.CardTypeCreature) | 1<<14}), wantErr: true},
		{name: "values_of_an_instant", card: model.Permanent(model.Instant(named, spell).Front()), wantErr: true},
		{name: "no_spell_ability", card: model.Instant(named, model.SpellAbility{}), wantErr: true},
		{name: "no_instructions", card: model.Sorcery(named, model.NewSpellAbility(nil)), wantErr: true},
		{name: "no_kind_of_target", card: model.Sorcery(named, spell.Targeting(model.TargetSpec{})), wantErr: true},
		{name: "zero_triggered_ability", card: creature(model.TriggeredAbility{}), wantErr: true},
		{name: "zero_trigger_condition", card: creature(model.Whenever(model.TriggerCondition[int]{}, nothing)), wantErr: true},
		{name: "each_of_no_match", card: creature(model.Whenever(model.Each[model.StepBegan](nil), nothing)), wantErr: true},
		{name: "each_that_of_no_match", card: creature(model.Whenever(model.EachThat[model.StepBegan, int](nil), nothing)), wantErr: true},
		{name: "once_per_nothing", card: creature(model.Whenever(model.OncePer[model.StepBegan, int](nil), nothing)), wantErr: true},
		{name: "in_groups_of_nothing", card: creature(model.Whenever(model.InGroups[model.StepBegan, int, int](nil), nothing)), wantErr: true},
		{name: "no_effect", card: creature(model.Whenever(draw(), nil)), wantErr: true},
		{name: "no_effect_that", card: creature(model.WheneverThat(draw(), nil)), wantErr: true},
		{name: "each_event", card: creature(model.Whenever(each[model.Event](), nothing))},
		{name: "each_pointer", card: creature(model.Whenever(each[*model.StepBegan](), nothing)), wantErr: true},
		{name: "each_wrapped_event", card: creature(model.Whenever(each[struct{ model.Event }](), nothing)), wantErr: true},
		{name: "each_embedding", card: creature(model.Whenever(each[embedding](), nothing)), wantErr: true},
		{name: "each_kind_of_event", card: creature(model.Whenever(each[interface {
			model.Event
			String() string
		}](), nothing)), wantErr: true},
		{
			name: "once_per_pointer", wantErr: true,
			card: creature(model.Whenever(model.OncePer(func(model.View, *model.StepBegan) (int, bool) { return 0, true }), nothing)),
		},
		{name: "if_nothing", card: creature(model.Whenever(draw().If(nil), nothing)), wantErr: true},
		{name: "if_twice", card: creature(model.Whenever(draw().If(holds).If(holds), nothing)), wantErr: true},
		{name: "if_of_no_condition", card: creature(model.Whenever(model.TriggerCondition[model.StepBegan]{}.If(holds), nothing)), wantErr: true},
		{name: "functions_nowhere", card: creature(model.Whenever(draw(), nothing).FunctioningIn()), wantErr: true},
		{name: "functions_in_no_zone", card: creature(model.Whenever(draw(), nothing).FunctioningIn(model.Zone(0))), wantErr: true},
		{name: "functions_in_zone_9", card: creature(model.Whenever(draw(), nothing).FunctioningIn(model.ZoneExile, model.Zone(9))), wantErr: true},
		{name: "triggers_from_zone_9", card: creature(model.Whenever(draw().TriggeringFrom(model.Zone(9)), nothing)), wantErr: true},
		{
			name: "triggers_from_zones_given_twice", wantErr: true,
			card: creature(model.Whenever(draw().TriggeringFrom(model.ZoneExile).TriggeringFrom(model.ZoneGraveyard), nothing)),
		},
		{
			name: "zones_stated_twice", wantErr: true,
			card: creature(model.Whenever(draw(), nothing).FunctioningIn(model.ZoneExile).FunctioningIn(model.ZoneGraveyard)),
		},
		{
			name: "targets_given_twice", wantErr: true,
			card: creature(model.Whenever(draw(), nothing).Targeting(model.TargetSpec{Kind: model.TargetKindPlayer}).Targeting(model.TargetSpec{Kind: model.TargetKindSpell})),
		},
		{name: "triggered_ability_with_no_kind_of_target", card: creature(model.Whenever(draw(), nothing).Targeting(model.TargetSpec{})), wantErr: true},
		{
			name: "negative_mana", wantErr: true,
			card: model.Instant(model.CopiableValues{Name: "Test Spell", ManaCost: model.ManaCost{Generic: -1}}, spell),
		},
		{
			name: "empty_subtype", wantErr: true,
			card: model.Permanent(model.CopiableValues{Name: "Test Card", Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("")}),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if err := tc.card.Check(); (err != nil) != tc.wantErr {
				t.Errorf("Check() = %v, want error presence = %t", err, tc.wantErr)
			}
		})
	}
}

// TestCheckRejectsAStaticAbilityThatDoesNothing checks 113.6b, 611.3b, 201.5, 110.4: a static ability is rejected if it lacks a part, has one twice, affects only itself where it isn't a permanent,
// if nothing can match its filter, or if its changes change nothing, undo one another or make what no permanent is.
func TestCheckRejectsAStaticAbilityThatDoesNothing(t *testing.T) {
	t.Parallel()

	this, all := model.ObjectFilter{This: true}, model.ObjectFilter{}
	gets := model.Gets(1, 1)
	always := func(model.View) bool { return true }
	creatureType, instant := model.NewTypeSet(model.CardTypeCreature), model.NewTypeSet(model.CardTypeInstant)
	flying, legendary := model.NewKeywordSet(model.KeywordFlying), model.NewSupertypeSet(model.SupertypeLegendary)
	tests := map[string]struct {
		ability model.StaticAbility
		wantErr bool
	}{
		"anthem":                       {ability: model.Continuously(all, gets).AsLongAs(always)},
		"anthem_from_a_graveyard":      {ability: model.Continuously(all, gets).FunctioningIn(model.ZoneGraveyard)},
		"itself_where_it_is":           {ability: model.Continuously(this, gets).FunctioningIn(model.ZoneGraveyard, model.ZoneBattlefield)},
		"itself_from_a_graveyard":      {ability: model.Continuously(this, gets).FunctioningIn(model.ZoneGraveyard), wantErr: true},
		"restricts_itself_from_exile":  {ability: model.Restrict(this, model.RestrictionCantBlock).FunctioningIn(model.ZoneExile), wantErr: true},
		"zero":                         {wantErr: true},
		"no_change":                    {ability: model.Continuously(all), wantErr: true},
		"nil_change":                   {ability: model.Continuously(all, nil), wantErr: true},
		"no_restriction":               {ability: model.Restrict(all), wantErr: true},
		"restriction_0":                {ability: model.Restrict(all, 0), wantErr: true},
		"restriction_9":                {ability: model.Restrict(all, 9), wantErr: true},
		"no_condition":                 {ability: model.Continuously(all, gets).AsLongAs(nil), wantErr: true},
		"two_conditions":               {ability: model.Continuously(all, gets).AsLongAs(always).AsLongAs(always), wantErr: true},
		"functions_nowhere":            {ability: model.Continuously(all, gets).FunctioningIn(), wantErr: true},
		"this_and_another":             {ability: model.Continuously(model.ObjectFilter{This: true, Another: true}, gets), wantErr: true},
		"token_and_nontoken":           {ability: model.Restrict(model.ObjectFilter{Token: true, Nontoken: true}, model.RestrictionCantBlock), wantErr: true},
		"noncreature_creatures":        {ability: model.Continuously(model.ObjectFilter{Types: creatureType, ExcludedTypes: creatureType}, gets), wantErr: true},
		"creatures_and_artifacts":      {ability: model.Continuously(model.ObjectFilter{Types: creatureType | model.NewTypeSet(model.CardTypeArtifact), ExcludedTypes: creatureType}, gets)},
		"flying_without_flying":        {ability: model.Continuously(model.ObjectFilter{Keywords: flying, ExcludedKeywords: flying}, gets), wantErr: true},
		"nonlegendary_legendary":       {ability: model.Continuously(model.ObjectFilter{Supertypes: legendary, ExcludedSupertypes: legendary}, gets), wantErr: true},
		"instants":                     {ability: model.Continuously(model.ObjectFilter{Types: instant}, gets), wantErr: true},
		"becomes_an_instant":           {ability: model.Continuously(all, model.Becomes(instant)), wantErr: true},
		"is_also_an_instant":           {ability: model.Continuously(all, model.IsAlso(instant)), wantErr: true},
		"two_base_power_and_toughness": {ability: model.Continuously(all, model.HasBasePT(1, 1), model.HasBasePT(2, 2)), wantErr: true},
		"has_and_loses":                {ability: model.Continuously(all, model.Has(model.KeywordHaste, model.KeywordFlying), model.Loses(model.KeywordFlying)), wantErr: true},
		"has_and_loses_others":         {ability: model.Continuously(all, model.Has(model.KeywordFlying), model.Loses(model.KeywordHaste))},
		"gets_nothing":                 {ability: model.Continuously(all, model.Gets(0, 0)), wantErr: true},
		"gets_nothing_for_each":        {ability: model.Continuously(all, model.GetsForEach(0, 0, func(model.View, model.ObjectID) int { return 1 })), wantErr: true},
		"has_nothing":                  {ability: model.Continuously(all, model.Has()), wantErr: true},
		"zones_stated_twice":           {ability: model.Continuously(all, gets).FunctioningIn(model.ZoneExile).FunctioningIn(model.ZoneGraveyard), wantErr: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			for where, card := range map[string]*model.OracleCard{"printed": creature(tc.ability), "given": creature(model.Continuously(all, model.Has(tc.ability)))} {
				if err := card.Check(); (err != nil) != tc.wantErr {
					t.Errorf("Check() of it %s = %v, want error presence = %t", where, err, tc.wantErr)
				}
			}
		})
	}
}
