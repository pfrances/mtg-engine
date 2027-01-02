package model

import "slices"

// Reflexive returns the effect with the reflexive triggered ability it creates (603.12): "when you do, [effect]", which the description says.
// The instructions are given what they have it trigger by, as many times as they see its trigger event happen (603.12a); its modes and targets are chosen as it is put on the stack,
// after the resolution. The effect of the ability is another one, with another [Ctx].
func Reflexive(instructions func(trigger func(Ctx)) Effect, when string, effect Effect) Effect {
	return ReflexiveThat(func(trigger func(Ctx, struct{})) Effect {
		return instructions(func(ctx Ctx) { trigger(ctx, struct{}{}) })
	}, when, func(struct{}) Effect { return effect })
}

// ReflexiveThat is [Reflexive] for an ability whose effect uses what its trigger event determines, for its targets too. As for [WheneverThat],
// the effect for the zero value is what the card is checked by.
func ReflexiveThat[T any](instructions func(trigger func(ctx Ctx, determined T)) Effect, when string, effect func(determined T) Effect) Effect {
	if instructions == nil || effect == nil {
		return Effect{err: errNoInstructions}
	}
	var zero T
	sample := effect(zero)
	e := instructions(func(ctx Ctx, determined T) {
		of := effect(determined)
		ctx.Trigger(ReflexiveTriggering{when, &Triggering{effect: &of, sample: &sample}})
	})
	e.reflexive = append(slices.Clip(e.reflexive), sample)
	return e
}

// ReflexiveTriggering is one time a reflexive triggered ability triggers. What [Reflexive] and [ReflexiveThat] give the instructions makes one, as do
// [MiracleTriggering] and [ManaRider.Triggering].
type ReflexiveTriggering struct {
	when       string
	triggering *Triggering
}

// Triggering returns what is kept on the stack until it resolves; ok is false if it is none.
func (r ReflexiveTriggering) Triggering() (t *Triggering, ok bool) {
	return r.triggering, r.triggering != nil
}

// String returns a short description of its trigger condition.
func (r ReflexiveTriggering) String() string { return r.when }
