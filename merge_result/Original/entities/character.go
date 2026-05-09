package entities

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

	// Computed stats — call RecalcStats() whenever Equipment changes.
	// Do not set these directly; they are derived from ArmorDB bonuses.
	Defense     int // reduces incoming physical damage
	BonusAttack int // flat bonus added on top of WeaponLevel damage
	BonusMana   int // added to MaxMana (base class value + this = effective MaxMana)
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

func (c *Character) Equip(item string) string {
	lower := strings.ToLower(item)

	// Determine slot from ArmorDB first (covers all registered armors)
	slot := ""
	if _, ok := ArmorDB[lower]; ok {
		// Assign slot by naming convention: capuche/chapeau → Head, bottes → Feet, rest → Torso
		switch {
		case strings.Contains(lower, "chapeau") || strings.Contains(lower, "capuche") || strings.Contains(lower, "casque"):
			slot = "Head"
		case strings.Contains(lower, "bottes") || strings.Contains(lower, "sandales") || strings.Contains(lower, "jambières"):
			slot = "Feet"
		default:
			slot = "Torso"
		}
	}

	if slot == "" {
		return "Impossible d'équiper " + item
	}
	if !c.RemoveFromInventory(lower) {
		return "Objet non trouvé dans l'inventaire."
	}
	switch slot {
	case "Head":
		if c.Equipment.Head != "" {
			c.AddToInventory(c.Equipment.Head)
		}
		c.Equipment.Head = lower
	case "Torso":
		if c.Equipment.Torso != "" {
			c.AddToInventory(c.Equipment.Torso)
		}
		c.Equipment.Torso = lower
	case "Feet":
		if c.Equipment.Feet != "" {
			c.AddToInventory(c.Equipment.Feet)
		}
		c.Equipment.Feet = lower
	}
	c.RecalcStats()
	armor := ArmorDB[lower]
	return fmt.Sprintf("%s équipé. (DEF %+d | ATK %+d | Mana %+d | PV %+d)",
		armor.Name, armor.BonusDefense, armor.BonusAttack, armor.BonusMana, armor.BonusHP)
}

// RecalcStats recomputes all derived stats from equipment and level.
// Call this whenever Equipment changes (equip / unequip).
func (c *Character) RecalcStats() {
	baseHP := map[string]int{"Assassin": 80, "Sentinelle": 100, "Tank": 120}[c.Class]
	baseMana := map[string]int{"Assassin": 100, "Sentinelle": 80, "Tank": 70}[c.Class]

	defBonus, atkBonus, manaBonus, hpBonus := GetArmorBonus(c.Equipment)

	c.MaxHP = baseHP + hpBonus + (c.Level-1)*10
	if c.HP > c.MaxHP {
		c.HP = c.MaxHP
	}

	c.MaxMana = baseMana + manaBonus + c.BonusMana
	if c.Mana > c.MaxMana {
		c.Mana = c.MaxMana
	}

	c.Defense     = defBonus + c.ArmorLevel - 1 // ArmorLevel still contributes +1 DEF per level
	c.BonusAttack = atkBonus
}

// RecalcMaxHP kept for backwards compatibility — delegates to RecalcStats.
func (c *Character) RecalcMaxHP() { c.RecalcStats() }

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
	return fmt.Sprintf("☠️ %s souffre du poison ! (%d/%d PV)", c.Name, c.HP, c.MaxHP)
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
