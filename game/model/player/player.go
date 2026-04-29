package player

import (
	"fmt"
	"strings"
	"unicode"
)

type Equipment struct {
	Head  string
	Torso string
	Feet  string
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

	PoisonTurns int

	X       float32
	Y       float32
	W       float32
	H       float32
	FacingX float32
	FacingY float32
	World   string

	WeaponLevel int
	ArmorLevel  int
}

func NewCharacter(name, class string) Character {
	c := Character{
		Name:              name,
		Class:             class,
		Level:             1,
		XP:                0,
		XPToNext:          50,
		Etage:             1,
		Gold:              100,
		Inventory:         []string{"potion de vie", "potion de vie", "potion de vie"},
		InventoryCapacity: 10,
		Equipment:         Equipment{},
		Skills:            []string{},
		WeaponLevel:       1,
		ArmorLevel:        1,
		W:                 20,
		H:                 20,
		FacingY:           1,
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
				msgs = append(msgs, "📖 Sort appris : Boule de feu !")
			}
		}
	}
	return msgs
}

func (c *Character) Equip(itemName string) string {
	lower := strings.ToLower(itemName)
	var slot string
	switch lower {
	case "chapeau de rebelle":
		slot = "Head"
	case "tunique de rebelle":
		slot = "Torso"
	case "bottes de rebelle":
		slot = "Feet"
	default:
		return "Impossible d'équiper " + itemName
	}
	if !c.RemoveFromInventory(lower) {
		return "Objet non trouvé dans l'inventaire."
	}
	switch slot {
	case "Head":
		if c.Equipment.Head != "" {
			c.AddToInventory(c.Equipment.Head)
		}
		c.Equipment.Head = itemName
	case "Torso":
		if c.Equipment.Torso != "" {
			c.AddToInventory(c.Equipment.Torso)
		}
		c.Equipment.Torso = itemName
	case "Feet":
		if c.Equipment.Feet != "" {
			c.AddToInventory(c.Equipment.Feet)
		}
		c.Equipment.Feet = itemName
	}
	c.RecalcMaxHP()
	return itemName + " équipé."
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

func (c *Character) AddToInventory(itm string) bool {
	if len(c.Inventory) >= c.InventoryCapacity {
		return false
	}
	c.Inventory = append(c.Inventory, strings.ToLower(itm))
	return true
}

func (c *Character) RemoveFromInventory(itm string) bool {
	for i, v := range c.Inventory {
		if strings.EqualFold(v, itm) {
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
	return fmt.Sprintf("☠️ %s souffre du poison ! (%d/%d PV)", c.Name, c.HP, c.MaxHP)
}

// --- Utility helpers ---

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
