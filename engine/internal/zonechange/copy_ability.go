package zonechange

import (
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// CopyAbility puts a copy of the ability on the stack, above it, under the controller's control, and returns it (707.10): it has the ability's source, the choices
// made for it, and for a triggered ability its triggering. It records no event, as a copy isn't activated or triggered.
func CopyAbility(w *world.State, id model.ObjectID, controller model.PlayerID) model.ObjectID {
	original := w.Objects.Object(id)
	made := putObject(w, objects.Spec{
		Zone: model.ZoneStack, Controller: controller, Source: original.Source, Ability: original.Ability(), Cast: original.CopiedCast(),
		EnteredTurn: w.Turn.Number(), SourceTurnedOver: original.SourceTurnedOver(),
	})
	w.Objects.CopyAbilityState(id, made)
	return made
}
