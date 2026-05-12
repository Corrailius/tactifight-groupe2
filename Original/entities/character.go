package entities

import (
	"fmt"
	"strings"
	"unicode"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type LightningParticle struct {
	Pos   rl.Vector2
	Vel   rl.Vector2
	Life  float32
	Size  float32
	Color rl.Color
}

type Equipment struct {
	Head   string
	Torso  string
	Feet   string
	Weapon string
	Armor  string
}

type Character struct {
	Name  string
	Class string

	Level    int
	XP       int
	XPToNext int
	Etage    int

	MaxHP      int
	HP         int
	MaxMana    int
	Mana       int
	Initiative int

	Gold     int
	Cristaux int
	Minerais int

	Inventory         []string
	InventoryCapacity int
	UpgradeCount      int
	Equipment         Equipment
	Skills            []string

	PoisonTurns       int
	FireballBurnTurns int

	// Dash system
	DashCooldown float32
	DashTimer    float32
	CanDash      bool

	// Dash effect system
	DashEffectTimer    float32
	DashEffectDuration float32

	// Dash trail system
	DashTrail      []rl.Vector2
	DashTrailTimer float32

	// Lightning particles system
	LightningParticles []LightningParticle

	X       float32
	Y       float32
	W       float32
	H       float32
	FacingX float32
	FacingY float32
	World   string

	WeaponLevel int
	ArmorLevel  int

	WeaponBuffBonus    int
	BuffTurnsRemaining int
}

func NewCharacter(name, class string) Character {
	c := Character{
		Name:              name,
		Class:             class,
		Level:             1,
		XP:                0,
		XPToNext:          50,
		Etage:             1,
		Gold:              500,
		Inventory:         []string{"coin", "potion de santé", "potion de santé", "potion de santé"},
		InventoryCapacity: 10,
		Equipment:         Equipment{},
		Skills:            []string{"Boule de feu"},
		WeaponLevel:       1,
		ArmorLevel:        1,
		W:                 20,
		H:                 20,
		FacingY:           1,

		// Dash system initialization
		DashCooldown: 5.0,
		DashTimer:    0,
		CanDash:      true,

		// Dash effect system initialization
		DashEffectDuration: 0.15,
		DashEffectTimer:    0,

		// Dash trail system initialization
		DashTrail:      make([]rl.Vector2, 0),
		DashTrailTimer: 0,

		// Lightning particles system initialization
		LightningParticles: make([]LightningParticle, 0),
	}
	c.ApplyClassStats()
	c.HP = c.MaxHP
	c.Mana = c.MaxMana
	return c
}

func (c *Character) ApplyClassStats() {
	switch c.Class {
	case "Assassin":
		c.MaxHP, c.MaxMana, c.Initiative = 80, 100, 150
	case "Tank":
		c.MaxHP, c.MaxMana, c.Initiative = 120, 70, 100
	default:
		c.Class = "Sentinelle"
		c.MaxHP, c.MaxMana, c.Initiative = 100, 80, 125
	}
}

func (c *Character) GainXP(amount int) []string {
	var msgs []string
	msgs = append(msgs, fmt.Sprintf("%s gagne %d XP !", c.Name, amount))
	c.XP += amount

	for c.XP >= c.XPToNext {
		c.XP -= c.XPToNext
		c.Level++
		c.MaxHP += 10
		c.HP = c.MaxHP
		c.XPToNext = int(float64(c.XPToNext) * 1.5)
		msgs = append(msgs, fmt.Sprintf("✨ Niveau %d ! PV max +10 (%d PV)", c.Level, c.MaxHP))

		if c.Level == 2 {
			spell := "Boule de feu"
			if !ContainsStr(c.Skills, spell) {
				c.Skills = append(c.Skills, spell)
				msgs = append(msgs, " Sort appris : Boule de feu !")
			}
		}
	}
	return msgs
}

func (c *Character) Equip(item string) string {
	lower := strings.ToLower(strings.TrimSpace(item))
	itemData, ok := ItemsDB[lower]
	if !ok {
		return "Objet inconnu."
	}

	if itemData.Type == "gear" {
		var slot *string
		switch lower {
		case "chapeau de rebelle":
			slot = &c.Equipment.Head
		case "tunique de rebelle":
			slot = &c.Equipment.Torso
		case "bottes de rebelle":
			slot = &c.Equipment.Feet
		default:
			return "Impossible d'équiper " + itemData.Name
		}
		if *slot != "" && len(c.Inventory) >= c.InventoryCapacity {
			return "Inventaire plein pour remplacer l'équipement."
		}
		if !c.RemoveFromInventory(lower) {
			return "Objet non trouvé dans l'inventaire."
		}
		if *slot != "" {
			c.AddToInventory(*slot)
		}
		*slot = lower
		c.RecalcMaxHP()
		return itemData.Name + " équipé."
	}

	if itemData.Type == "weapon" {
		if c.Equipment.Weapon != "" && len(c.Inventory) >= c.InventoryCapacity {
			return "Inventaire plein pour remplacer l'arme équipée."
		}
		if !c.RemoveFromInventory(lower) {
			return "Objet non trouvé dans l'inventaire."
		}
		if c.Equipment.Weapon != "" {
			c.AddToInventory(c.Equipment.Weapon)
		}
		c.Equipment.Weapon = lower
		c.WeaponLevel = itemData.Effect
		c.WeaponBuffBonus = 0 // Réinitialiser les bonus des potions
		c.BuffTurnsRemaining = 0
		return itemData.Name + " équipée."
	}

	if itemData.Type == "armor" {
		if c.Equipment.Armor != "" && len(c.Inventory) >= c.InventoryCapacity {
			return "Inventaire plein pour remplacer l'armure équipée."
		}
		if !c.RemoveFromInventory(lower) {
			return "Objet non trouvé dans l'inventaire."
		}
		if c.Equipment.Armor != "" {
			c.AddToInventory(c.Equipment.Armor)
		}
		c.Equipment.Armor = lower
		c.ArmorLevel = itemData.Effect
		return itemData.Name + " équipée."
	}

	return "Impossible d'équiper " + itemData.Name
}

func (c *Character) UnequipWeapon() string {
	if c.Equipment.Weapon == "" {
		return "Aucune arme équipée."
	}
	if !c.AddToInventory(c.Equipment.Weapon) {
		return "Inventaire plein, impossible de déséquiper l'arme."
	}
	c.Equipment.Weapon = ""
	c.WeaponLevel = 1
	return "Arme déséquipée."
}

func (c *Character) UnequipArmor() string {
	if c.Equipment.Armor == "" {
		return "Aucune armure équipée."
	}
	if !c.AddToInventory(c.Equipment.Armor) {
		return "Inventaire plein, impossible de déséquiper l'armure."
	}
	c.Equipment.Armor = ""
	c.ArmorLevel = 1
	return "Armure déséquipée."
}

func (c *Character) RecalcMaxHP() {
	base := map[string]int{"Assassin": 80, "Sentinelle": 100, "Tank": 120}[c.Class]
	bonus := 0
	if c.Equipment.Head == "chapeau de rebelle" {
		bonus += 10
	}
	if c.Equipment.Torso == "tunique de rebelle" {
		bonus += 25
	}
	if c.Equipment.Feet == "bottes de rebelle" {
		bonus += 15
	}
	c.MaxHP = base + bonus + (c.Level-1)*10
	if c.HP > c.MaxHP {
		c.HP = c.MaxHP
	}
}

func (c *Character) AddToInventory(item string) bool {
	if len(c.Inventory) >= c.InventoryCapacity {
		return false
	}
	c.Inventory = append(c.Inventory, strings.ToLower(item))
	return true
}

func (c *Character) RemoveFromInventory(item string) bool {
	for i, v := range c.Inventory {
		if strings.EqualFold(v, item) {
			c.Inventory = append(c.Inventory[:i], c.Inventory[i+1:]...)
			return true
		}
	}
	return false
}

func (c *Character) UpgradeInventorySlot() string {
	if c.UpgradeCount >= 3 {
		return "Améliorations d'inventaire épuisées (3/3)."
	}
	c.InventoryCapacity += 10
	c.UpgradeCount++
	return fmt.Sprintf("Inventaire agrandi ! Capacité : %d (%d/3)", c.InventoryCapacity, c.UpgradeCount)
}

func (c *Character) IsDead() bool { return c.HP <= 0 }

func (c *Character) Resurrect() {
	c.HP = c.MaxHP / 2
	c.Mana = c.MaxMana / 2
}

func (c *Character) ApplyPoison() string {
	if c.PoisonTurns <= 0 {
		return ""
	}
	c.HP -= 10
	if c.HP < 0 {
		c.HP = 0
	}
	c.PoisonTurns--
	return fmt.Sprintf(" %s souffre du poison ! (%d/%d PV)", c.Name, c.HP, c.MaxHP)
}

func (c *Character) ApplyFireballBurn() string {
	if c.FireballBurnTurns <= 0 {
		return ""
	}
	c.HP -= 10
	if c.HP < 0 {
		c.HP = 0
	}
	c.FireballBurnTurns--
	return fmt.Sprintf(" %s subit la brûlure de feu ! (%d/%d PV)", c.Name, c.HP, c.MaxHP)
}

func ContainsStr(slice []string, s string) bool {
	for _, v := range slice {
		if v == s {
			return true
		}
	}
	return false
}

func FormatTitle(s string) string {
	words := strings.Fields(strings.ToLower(s))
	for i, w := range words {
		r := []rune(w)
		if len(r) > 0 {
			r[0] = unicode.ToUpper(r[0])
		}
		words[i] = string(r)
	}
	return strings.Join(words, " ")
}

func IsAlpha(s string) bool {
	for _, r := range s {
		if !(unicode.IsLetter(r) || r == ' ' || r == '-' || r == '\'') {
			return false
		}
	}
	return true
}
