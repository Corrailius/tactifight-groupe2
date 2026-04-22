package entities

// Item describes a usable / equippable object.
type Item struct {
	Name   string
	Type   string // "heal"|"mana"|"poison"|"spell"|"equip"|"artefact"|"material"|"gear"|"inventory_upgrade"
	Effect int
}

// ItemsDB is the complete catalogue of every item in the game.
var ItemsDB = map[string]Item{
	"potion de vie":            {"Potion de Vie", "heal", 50},
	"potion de mana":           {"Potion de Mana", "mana", 30},
	"potion de poison":         {"Potion de Poison", "poison", 3},
	"potion de poison cosmique":{"Potion de Poison Cosmique", "poison", 5},
	"bave de chameau mutant":   {"Bave de Chameau Mutant", "material", 0},
	"sceptre-laser doré":       {"Sceptre-Laser Doré", "equip", 5},
	"trône gravitationnel":     {"Trône Gravitationnel", "artefact", 20},
	"chapeau de rebelle":       {"Chapeau de Rebelle", "gear", 0},
	"tunique de rebelle":       {"Tunique de Rebelle", "gear", 0},
	"bottes de rebelle":        {"Bottes de Rebelle", "gear", 0},
	"circuit imprimé":          {"Circuit Imprimé", "material", 0},
	"peau de chameau":          {"Peau de Chameau", "material", 0},
	"morceau de cuir":          {"Morceau de Cuir", "material", 0},
	"poil de chameau":          {"Poil de Chameau", "material", 0},
	"amélioration d'inventaire":{"Amélioration d'Inventaire", "inventory_upgrade", 0},
	"livre de sort : explosion de sable cosmique": {
		"Livre de Sort : Explosion de Sable Cosmique", "spell", 0,
	},
}

// Spell describes a castable magic ability.
type Spell struct {
	Name   string
	Cost   int    // Mana cost
	Damage int    // positive = damage dealt, negative = HP healed
	Effect string // "damage" | "heal"
}

// SpellDB is the complete catalogue of spells.
var SpellDB = map[string]Spell{
	"Explosion de sable cosmique": {
		Name: "Explosion de sable cosmique", Cost: 20, Damage: 20, Effect: "damage",
	},
	"Éclair gravitationnel": {
		Name: "Éclair gravitationnel", Cost: 25, Damage: 30, Effect: "damage",
	},
	"Soin stellaire": {
		Name: "Soin stellaire", Cost: 15, Damage: -20, Effect: "heal",
	},
	"Boule de feu": {
		Name: "Boule de feu", Cost: 10, Damage: 15, Effect: "damage",
	},
	"big bang attack": {
		Name: "big bang attack", Cost: 100, Damage: 50, Effect: "damage",
	},
}
