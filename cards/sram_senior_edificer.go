package cards

import "mtg-engine/model"

func sramSeniorEdificer() *model.OracleCard {
	auraEquipmentOrVehicle := model.ObjectFilter{Subtypes: model.ListOf(model.SubtypeAura, model.SubtypeEquipment, "Vehicle")}
	return creatureCard(face("Sram, Senior Edificer", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.You(), model.A(auraEquipmentOrVehicle)), model.Do(drawACard)).Paragraph(1),
		},
	}))
}
