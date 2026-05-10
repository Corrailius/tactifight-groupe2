package entities

type Item struct {
	Name   string
	Type   string
	Effect int
	Icon   string
}

var ItemsDB = map[string]Item{
	"potion de santé":    {"Potion de Santé", "heal", 50, "consommables/82-health_potion.png"},
	"potion de mana":     {"Potion de Mana", "mana", 30, "consommables/81-potion_mana.png"},
	"potion puissante":   {"Potion Puissante", "weapon", 2, "consommables/83-strong_potion.png"},
	"épée dorée":         {"Épée Dorée", "weapon", 5, "equipements/armes/87-épée_dorée.png"},
	"épée corrompue":     {"Épée Corrompue", "weapon", 6, "equipements/armes/88-épée_corrompue.png"},
	"glaive du guerrier": {"Glaive du Guerrier", "weapon", 7, "equipements/armes/89-glaive_du_guerrier.png"},
	"épée de feu":        {"Épée de Feu", "weapon", 8, "equipements/armes/90-épée_de_feu.png"},
	"épée de foudre":     {"Épée de Foudre", "weapon", 9, "equipements/armes/91-épée_de_foudre.png"},
	"dague empoisonée":   {"Dague Empoisonnée", "weapon", 4, "equipements/armes/92-dague_empoisonee.png"},
	"armure d'argent":    {"Armure d'Argent", "armor", 5, "equipements/armures/85-silver_armor.png"},
	"armure dorée":       {"Armure Dorée", "armor", 8, "equipements/armures/86-golden_armor.png"},
	"coin":               {"Coin", "devise", 1, "devise/84-coin.png"},
	"potion de force":    {"Potion de Force", "strength", 3, "consommables/84-strength_potion.png"},
	"jeton de combat":    {"Jeton de Combat", "token", 0, ""},
}

type Spell struct {
	Name   string
	Cost   int
	Damage int
	Effect string
}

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
