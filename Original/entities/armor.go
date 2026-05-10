package entities

// ArmorData defines the stat bonuses granted by an equipped armor set.
type ArmorData struct {
	Name         string
	Description  string
	BonusDefense int
	BonusAttack  int
	BonusMana    int
	BonusHP      int
	Tier         int // 1 = common, 2 = rare, 3 = légendaire
}

// WeaponData defines the stat bonuses granted by an equipped weapon.
type WeaponData struct {
	Name        string
	Description string
	Attack      int
	Effect      string // "fire", "lightning", "poison", "none"
	Tier        int
}

// ArmorDB maps armor keys to their data.
var ArmorDB = map[string]ArmorData{

	// ── Tier 1 : commun ─────────────────────────────────────────────────────

	"tunique de rebelle": {
		Name:         "Tunique de Rebelle",
		Description:  "Une tunique cousue dans de la peau de chameau. Protège un peu.",
		BonusDefense: 3, BonusAttack: 0, BonusMana: 0, BonusHP: 25,
		Tier: 1,
	},
	"chapeau de rebelle": {
		Name:         "Chapeau de Rebelle",
		Description:  "Un chapeau miteux. Protège le crâne, rien de plus.",
		BonusDefense: 1, BonusAttack: 0, BonusMana: 0, BonusHP: 10,
		Tier: 1,
	},
	"bottes de rebelle": {
		Name:         "Bottes de Rebelle",
		Description:  "Des bottes en cuir qui amortissent les coups aux jambes.",
		BonusDefense: 1, BonusAttack: 0, BonusMana: 0, BonusHP: 15,
		Tier: 1,
	},

	// ── Tier 2 : rare ────────────────────────────────────────────────────────

	"armure d'argent": {
		Name:         "Armure d'Argent",
		Description:  "Une armure forgée dans l'argent pur des astéroïdes. Protection moyenne.",
		BonusDefense: 4, BonusAttack: 1, BonusMana: 0, BonusHP: 30,
		Tier: 2,
	},

	"armure dorée": {
		Name:         "Armure Dorée",
		Description:  "Une armure précieuse tissée de fils dorés. Augmente l'attaque et la défense.",
		BonusDefense: 5, BonusAttack: 3, BonusMana: 10, BonusHP: 40,
		Tier: 3,
	},
}

// WeaponDB maps weapon keys to their data.
var WeaponDB = map[string]WeaponData{
	"épée dorée": {
		Name:        "Épée Dorée",
		Description: "Une épée brillante d'or pur. Bonus d'attaque léger mais fiable.",
		Attack:      5,
		Effect:      "none",
		Tier:        1,
	},
	"épée corrompue": {
		Name:        "Épée Corrompue",
		Description: "Une lame enrobée d'une essence sombre. Attaque élevée mais coûte de la vie.",
		Attack:      6,
		Effect:      "poison",
		Tier:        2,
	},
	"glaive du guerrier": {
		Name:        "Glaive du Guerrier",
		Description: "Un glaive lourd et imposant. L'arme préférée des guerriers cosmiques.",
		Attack:      7,
		Effect:      "none",
		Tier:        2,
	},
	"épée de feu": {
		Name:        "Épée de Feu",
		Description: "Une lame enflammée qui brûle l'ennemi avec chaque coup.",
		Attack:      8,
		Effect:      "fire",
		Tier:        3,
	},
	"épée de foudre": {
		Name:        "Épée de Foudre",
		Description: "Une lame qui crépite d'électricité. Paralysie légère garantie.",
		Attack:      9,
		Effect:      "lightning",
		Tier:        3,
	},
	"dague empoisonée": {
		Name:        "Dague Empoisonée",
		Description: "Une petite dague avec du poison mortel à la pointe.",
		Attack:      4,
		Effect:      "poison",
		Tier:        1,
	},
}

// GetArmorBonus sums the bonuses from all three equipped armor pieces.
func GetArmorBonus(eq Equipment) (defense, attack, mana, hp int) {
	for _, piece := range []string{eq.Head, eq.Torso, eq.Feet} {
		if piece == "" {
			continue
		}
		if data, ok := ArmorDB[piece]; ok {
			defense += data.BonusDefense
			attack += data.BonusAttack
			mana += data.BonusMana
			hp += data.BonusHP
		}
	}
	return
}
