package model

import "slices"

// IsCreatureType reports whether the subtype is a creature type (205.3m): it is none of the artifact, enchantment, land, planeswalker and spell types, which are the other sets of subtypes.
// It knows the others, so that a creature type newer than those [CreatureTypes] lists is one too.
func IsCreatureType(subtype string) bool { return !slices.Contains(otherTypes, subtype) }

// ShareCreatureType reports whether two objects with these subtypes share a creature type (205.3m).
func ShareCreatureType(a, b List[string]) bool {
	return slices.ContainsFunc(a.elems, func(subtype string) bool { return IsCreatureType(subtype) && b.Has(subtype) })
}

// CreatureTypes returns the creature types (205.3m), in alphabetical order.
func CreatureTypes() []string { return slices.Clone(creatureTypes) }

// creatureTypes are the creature types (205.3m).
var creatureTypes = []string{ //nolint:gochecknoglobals // a read-only table
	"Advisor", "Aenar", "Aetherborn", "Alien", "Ally", "Andorian", "Android", "Angel", "Antelope", "Ape", "Archer", "Archon", "Armadillo", "Army",
	"Artificer", "Assassin", "Assembly-Worker", "Astartes", "Atog", "Aurochs", "Avatar", "Azra", "Badger", "Bajoran", "Balloon", "Barbarian", "Bard",
	"Basilisk", "Bat", "Bear", "Beast", "Beaver", "Beeble", "Beholder", "Berserker", "Betazoid", "Bird", "Bison", "Blinkmoth", "Boar", "Bolian",
	"Borg", "Brikar", "Bringer", "Brushwagg", "C'tan", "Caitian", "Camarid", "Camel", "Capybara", "Cardassian", "Caribou", "Carrier", "Cat", "Centaur",
	"Child", "Chimera", "Citizen", "Cleric", "Clown", "Cockatrice", "Construct", "Coward", "Coyote", "Crab", "Crocodile", "Custodes", "Cyberman",
	"Cyclops", "Dalek", "Dauthi", "Demigod", "Demon", "Denobulan", "Deserter", "Detective", "Devil", "Dinosaur", "Djinn", "Doctor", "Dog", "Dragon",
	"Drake", "Dreadnought", "Drix", "Drone", "Druid", "Dryad", "Dwarf", "Echidna", "Edosian", "Efreet", "Egg", "El-Aurian", "Elder", "Eldrazi", "Elemental",
	"Elephant", "Elf", "Elk", "Employee", "Eternal", "Excalbian", "Eye", "Faerie", "Ferengi", "Ferret", "Fish", "Flagbearer", "Fox", "Fractal", "Frog",
	"Fungus", "Gamer", "Gamma", "Gargoyle", "Germ", "Giant", "Giraffe", "Gith", "Glimmer", "Gnoll", "Gnome", "Goat", "Goblin", "God", "Golem", "Gorgon",
	"Gorn", "Graveborn", "Gremlin", "Griffin", "Guest", "Hag", "Halfling", "Hamster", "Harpy", "Hedgehog", "Hellion", "Hero", "Hippo", "Hippogriff",
	"Hirogen", "Homarid", "Homunculus", "Horror", "Horse", "Human", "Hydra", "Hyena", "Illusion", "Illyrian", "Imp", "Incarnation", "Inhuman", "Inkling",
	"Inquisitor", "Insect", "Jackal", "Jellyfish", "Jem'Hadar", "Juggernaut", "Kangaroo", "Kavu", "Kelpien", "Kirin", "Kithkin", "Klingon", "Knight",
	"Kobold", "Kor", "Kraken", "Kree", "Kwejian", "Lamia", "Lammasu", "Lanthanite", "Leech", "Lemur", "Leviathan", "Lhurgoyf", "Licid", "Lizard",
	"Llama", "Lobster", "Manticore", "Masticore", "Medusan", "Melkotian", "Mercenary", "Merfolk", "Metathran", "Minion", "Minotaur", "Mite", "Mole",
	"Monger", "Mongoose", "Monk", "Monkey", "Moogle", "Moonfolk", "Mount", "Mouse", "Mutant", "Myr", "Mystic", "Na'kuhl", "Nautilus", "Necron", "Nephilim",
	"Nightmare", "Nightstalker", "Ninja", "Noble", "Noggle", "Nomad", "Nymph", "Ocampa", "Octopus", "Officer", "Ogre", "Ooze", "Orb", "Orc", "Orgg",
	"Orion", "Otter", "Ouphe", "Ox", "Oyster", "Pangolin", "Peasant", "Pegasus", "Pentavite", "Performer", "Pest", "Phelddagrif", "Phoenix", "Phyrexian",
	"Pilot", "Pincher", "Pirate", "Plant", "Platypus", "Porcupine", "Possum", "Praetor", "Primarch", "Prism", "Processor", "Q", "Qu", "Rabbit", "Raccoon",
	"Ranger", "Rat", "Rebel", "Reflection", "Rhino", "Rigger", "Robot", "Rogue", "Romulan", "Sable", "Salamander", "Samurai", "Sand", "Saproling",
	"Satyr", "Scarecrow", "Scientist", "Scion", "Scorpion", "Scout", "Sculpture", "Seal", "Serf", "Serpent", "Servo", "Shade", "Shaman", "Shapeshifter",
	"Shark", "Sheep", "Shi'ar", "Siren", "Skeleton", "Skrull", "Skunk", "Slith", "Sliver", "Sloth", "Slug", "Snail", "Snake", "Soldier", "Soltari",
	"Sorcerer", "Spawn", "Specter", "Spellshaper", "Sphinx", "Spider", "Spike", "Spirit", "Splinter", "Sponge", "Spy", "Squid", "Squirrel", "Starfish",
	"Surrakar", "Survivor", "Symbiote", "Synth", "Talaxian", "Talosian", "Tamarian", "Tellarite", "Tentacle", "Tetravite", "Thalakos", "Tholian",
	"Thopter", "Thrull", "Tiefling", "Time Lord", "Tosk", "Toy", "Treefolk", "Tribble", "Trill", "Trilobite", "Triskelavite", "Troll", "Turtle",
	"Tyranid", "Unicorn", "Utrom", "Vampire", "Varmint", "Vau-N'Akat", "Vedalken", "Villain", "Volver", "Vorta", "Vulcan", "Wall", "Walrus", "Warlock",
	"Warrior", "Weasel", "Weird", "Werewolf", "Whale", "Wizard", "Wolf", "Wolverine", "Wombat", "Worm", "Wraith", "Wurm", "Xindi", "Yeti", "Zombie",
	"Zubera",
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

// SubtypeAura is the enchantment type of an enchantment that is attached to what it enchants (303.4).
const SubtypeAura = "Aura"

// SubtypeEquipment is the artifact type of an artifact that is attached to the creature it equips (301.5).
const SubtypeEquipment = "Equipment"

// SubtypeSaga is the enchantment type of a Saga (205.3h, 715).
const SubtypeSaga = "Saga"

// SubtypeAdventure is the spell type of the alternative characteristics of an adventurer card (716.2a).
const SubtypeAdventure = "Adventure"

// SubtypeBackground is the enchantment subtype of the cards a "choose a Background" commander is paired with (702.124k).
const SubtypeBackground = "Background"

// SubtypeTimeLord and SubtypeDoctor are the creature subtypes of the cards a "Doctor's companion" commander is paired with (702.124m).
const (
	SubtypeTimeLord = "Time Lord"
	SubtypeDoctor   = "Doctor"
)
