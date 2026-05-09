package entities

// ArmorData defines the stat bonuses granted by an equipped armor set.
// All three bonuses are additive on top of the character's base stats.
//
//   BonusDefense  – reduces incoming physical damage
//   BonusAttack   – adds flat damage to physical attacks
//   BonusMana     – increases MaxMana
//
// Negative values are intentional for trade-off builds
// (e.g. a berserker suit trades defense for raw attack power).
type ArmorData struct {
	Name         string
	Description  string
	BonusDefense int
	BonusAttack  int
	BonusMana    int
	BonusHP      int
	Tier         int // 1 = common, 2 = rare, 3 = légendaire
}

// ArmorDB maps an armor key (same string used in Equipment fields) to its data.
// Keys must match what Equip() stores in Equipment.Head / Torso / Feet.
var ArmorDB = map[string]ArmorData{

	// ── Tier 1 : commun ─────────────────────────────────────────────────────

	// Tenue de base, équilibrée, sans malus.
	"tunique de rebelle": {
		Name:        "Tunique de Rebelle",
		Description: "Une tunique cousue dans de la peau de chameau. Protège un peu.",
		BonusDefense: 3, BonusAttack: 0, BonusMana: 0, BonusHP: 25,
		Tier: 1,
	},
	"chapeau de rebelle": {
		Name:        "Chapeau de Rebelle",
		Description: "Un chapeau miteux. Protège le crâne, rien de plus.",
		BonusDefense: 1, BonusAttack: 0, BonusMana: 0, BonusHP: 10,
		Tier: 1,
	},
	"bottes de rebelle": {
		Name:        "Bottes de Rebelle",
		Description: "Des bottes en cuir qui amortissent les coups aux jambes.",
		BonusDefense: 1, BonusAttack: 0, BonusMana: 0, BonusHP: 15,
		Tier: 1,
	},

	// ── Tier 2 : rare ────────────────────────────────────────────────────────

	// Armure du berserker : attaque élevée, défense sacrifiée.
	"plastron berserker": {
		Name:        "Plastron Berserker",
		Description: "Des plaques couvertes de runes agressives. Vous frappe plus fort mais protège moins.",
		BonusDefense: -1, BonusAttack: 5, BonusMana: 0, BonusHP: 10,
		Tier: 2,
	},
	"casque berserker": {
		Name:        "Casque Berserker",
		Description: "Un casque qui canalise la rage. +3 ATK, léger malus défensif.",
		BonusDefense: -1, BonusAttack: 3, BonusMana: 0, BonusHP: 5,
		Tier: 2,
	},

	// Armure de l'archimage : mana élevé, défense faible.
	"robe de l'archimage": {
		Name:        "Robe de l'Archimage",
		Description: "Une robe tissée de fils gravitationnels. Booste le mana mais offre peu d'armure.",
		BonusDefense: 0, BonusAttack: 0, BonusMana: 40, BonusHP: 0,
		Tier: 2,
	},
	"capuche de l'archimage": {
		Name:        "Capuche de l'Archimage",
		Description: "Amplifie les flux magiques. +20 mana max.",
		BonusDefense: 0, BonusAttack: 0, BonusMana: 20, BonusHP: 0,
		Tier: 2,
	},

	// ── Tier 3 : légendaire ──────────────────────────────────────────────────

	// Armure du paladin cosmique : tout en un, mais coûte cher à forger.
	"armure du paladin cosmique": {
		Name:        "Armure du Paladin Cosmique",
		Description: "Forgée dans un alliage d'astéroïde. Défense, attaque et mana augmentés.",
		BonusDefense: 6, BonusAttack: 3, BonusMana: 20, BonusHP: 40,
		Tier: 3,
	},
}

// GetArmorBonus sums the bonuses from all three equipped armor pieces.
// Missing or unknown pieces contribute 0 to every stat.
func GetArmorBonus(eq Equipment) (defense, attack, mana, hp int) {
	for _, piece := range []string{eq.Head, eq.Torso, eq.Feet} {
		if piece == "" {
			continue
		}
		if data, ok := ArmorDB[piece]; ok {
			defense += data.BonusDefense
			attack  += data.BonusAttack
			mana    += data.BonusMana
			hp      += data.BonusHP
		}
	}
	return
}
