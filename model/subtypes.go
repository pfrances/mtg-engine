package model

import "slices"

// IsCreatureType reports whether the subtype is a creature type (205.3m): it is none of the artifact, enchantment, land, planeswalker and spell types, which are the other sets of subtypes.
// Creature types are far too many to list, so it knows the others.
func IsCreatureType(subtype string) bool { return !slices.Contains(otherTypes, subtype) }

// ShareCreatureType reports whether two objects with these subtypes share a creature type (205.3m).
func ShareCreatureType(a, b List[string]) bool {
	return slices.ContainsFunc(a.elems, func(subtype string) bool { return IsCreatureType(subtype) && b.Has(subtype) })
}

// otherTypes are the subtypes that aren't creature types (205.3g-205.3k).
var otherTypes = []string{ //nolint:gochecknoglobals // a read-only table
	// artifact types (205.3g)
	"Attraction", "Blood", "Bobblehead", "Book", "Clue", "Communicator", "Contraption", "Equipment", "Food", "Fortification", "Gold", "Heartwood",
	"Incubator", "Infinity", "Junk", "Lander", "Map", "Mutagen", "Powerstone", "Spacecraft", "Stone", "Treasure", "Vehicle", "Vibranium",
	// enchantment types (205.3h)
	"Aura", "Background", "Cartouche", "Case", "Class", "Curse", "Plan", "Role", "Room", "Rune", SubtypeSaga, "Shard", "Shrine",
	// land types (205.3i)
	"Cave", "Desert", "Forest", "Gate", "Island", "Lair", "Locus", "Mine", "Mountain", "Plains", "Planet", "Power-Plant", "Sphere", "Swamp", "Tower",
	"Town", "Urza's",
	// planeswalker types (205.3j)
	"Ajani", "Aminatou", "Angrath", "Arlinn", "Arzakon", "Ashiok", "Bahamut", "Basri", "Bolas", "Calix", "Chandra", "Comet", "Dack", "Dakkon", "Daretti",
	"Davriel", "Dellian", "Dihada", "Domri", "Dovin", "Dyfed", "Ellywick", "Elminster", "Elspeth", "Estrid", "Feroz", "Freyalise", "Garruk", "Gideon",
	"Greensleeves", "Grist", "Guff", "Huatli", "Jace", "Jared", "Jaya", "Jeska", "Kaito", "Karn", "Kasmina", "Kaya", "Kiora", "Koth", "Liliana", "Lolth",
	"Lukka", "Minsc", "Mordenkainen", "Nahiri", "Narset", "Niko", "Nissa", "Nixilis", "Oko", "Quintorius", "Ral", "Rowan", "Saheeli", "Samut", "Sarkhan",
	"Serra", "Sifa", "Sivitri", "Sorin", "Szat", "Tamiyo", "Tasha", "Teferi", "Teyo", "Tezzeret", "Thomil", "Tibalt", "Tyvar", "Ugin", "Urza", "Venser",
	"Vivien", "Vraska", "Vronos", "Will", "Windgrace", "Worzel", "Wrenn", "Xenagos", "Yanggu", "Yanling", "Zariel",
	// spell types (205.3k)
	"Adventure", "Arcane", "Lesson", "Omen", "Trap",
}
