package engine_test

import "mtg-engine/model"

// functions is a triggered ability given as functions, for tests whose abilities act on what the test holds: a type declared in a function can't have methods.
type functions[T any] struct {
	model.Whenever[T]

	condition model.TriggerCondition[T]
	resolve   func(model.Ctx, T)
	in        []model.Zone
	targets   []model.TargetSpec
}

func (f functions[T]) Condition() model.TriggerCondition[T] { return f.condition }
func (f functions[T]) FunctionsIn() []model.Zone            { return f.in }
func (f functions[T]) Targets() []model.TargetSpec          { return f.targets }
func (f functions[T]) Resolve(ctx model.Ctx, determined T)  { f.resolve(ctx, determined) }

// wheneverThat returns the triggered ability with the trigger condition, and the effect that uses what it determined, functioning in the zones, if any is given.
func wheneverThat[T any](condition model.TriggerCondition[T], resolve func(model.Ctx, T), in ...model.Zone) model.TriggeredAbility {
	return model.NewTriggeredAbility(functions[T]{condition: condition, resolve: resolve, in: in})
}

// whenever returns the triggered ability with the trigger condition and the effect, functioning in the zones, if any is given.
func whenever[T any](condition model.TriggerCondition[T], resolve func(model.Ctx), in ...model.Zone) model.TriggeredAbility {
	return wheneverThat(condition, func(ctx model.Ctx, _ T) { resolve(ctx) }, in...)
}

// pointer is "whenever a player proliferates, target permanent": nothing happens to it.
type pointer struct {
	model.Whenever[model.Proliferated]
}

func (pointer) Condition() model.TriggerCondition[model.Proliferated] {
	return model.Each(func(model.View, model.Proliferated) bool { return true })
}

func (pointer) Targets() []model.TargetSpec {
	return []model.TargetSpec{{Kind: model.TargetKindPermanent}}
}

func (pointer) Resolve(model.Ctx, model.Proliferated) {}

// spellFunctions is a spell ability given as functions.
type spellFunctions struct {
	model.Spell

	resolve func(model.Ctx)
	targets []model.TargetSpec
}

func (f spellFunctions) Targets() []model.TargetSpec { return f.targets }
func (f spellFunctions) Resolve(ctx model.Ctx)       { f.resolve(ctx) }

// spell returns the spell ability with the instructions and the targets.
func spell(resolve func(model.Ctx), targets ...model.TargetSpec) model.SpellAbility {
	return spellFunctions{resolve: resolve, targets: targets}
}

// What tests say of objects.
type (
	anything        struct{}
	thisObject      struct{}
	anotherObject   struct{}
	noncreatureCard struct{}
)

func (anything) Filter() model.ObjectFilter      { return model.ObjectFilter{} }
func (thisObject) Filter() model.ObjectFilter    { return model.ObjectFilter{This: true} }
func (anotherObject) Filter() model.ObjectFilter { return model.ObjectFilter{Another: true} }
func (noncreatureCard) Filter() model.ObjectFilter {
	return model.ObjectFilter{ExcludedTypes: model.NewTypeSet(model.CardTypeCreature)}
}

// beginningOfYourUpkeep is "at the beginning of your upkeep".
func beginningOfYourUpkeep() model.TriggerCondition[model.StepBegan] {
	return model.BeginningOfYour[model.Upkeep]{}.Condition()
}
