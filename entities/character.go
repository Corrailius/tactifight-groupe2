package entities

import (
	"fmt"
	"strings"
	"unicode"
)

// ── Equipment ─────────────────────────────────────────────────────────────────

type Equipment struct {
	Head  string
	Torso string
	Feet  string
}

// ── Character ─────────────────────────────────────────────────────────────────

type Character struct {
	// Identity
	Name  string
	Class string // "Assassin" | "Sentinelle" | "Tank"

	// Progression
	Level    int
	XP       int
	XPToNext int
	Etage    int // current dungeon floor (boss at 20)

	// Combat stats
	MaxHP      int
	HP         int
	MaxMana    int
	Mana       int
	Initiative int

	// Economy
	Gold     int
	Cristaux int
	Minerais int

	// Inventory / gear
	Inventory         []string
	InventoryCapacity int
	UpgradeCount      int
	Equipment         Equipment
	Skills            []string // known spell names

	// Status effects
	PoisonTurns int

	// World position (used by Raylib renderer)
	X       float32
	Y       float32
	W       float32
	H       float32
	FacingX float32
	FacingY float32
	World   string

	// Gear levels (for forge UI)
	WeaponLevel int
	ArmorLevel  int
}

// ── Constructor ───────────────────────────────────────────────────────────────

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

// ── Levelling ─────────────────────────────────────────────────────────────────

// GainXP adds XP and handles level-ups.
// Returns log messages for the UI to display.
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

// ── Equipment ────────────────────────────────────────────────────────────────

func (c *Character) Equip(item string) string {
	lower := strings.ToLower(item)
	var slot string
	switch lower {
	case "chapeau de rebelle":
		slot = "Head"
	case "tunique de rebelle":
		slot = "Torso"
	case "bottes de rebelle":
		slot = "Feet"
	default:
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
		c.Equipment.Head = item
	case "Torso":
		if c.Equipment.Torso != "" {
			c.AddToInventory(c.Equipment.Torso)
		}
		c.Equipment.Torso = item
	case "Feet":
		if c.Equipment.Feet != "" {
			c.AddToInventory(c.Equipment.Feet)
		}
		c.Equipment.Feet = item
	}
	c.RecalcMaxHP()
	return item + " équipé."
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

// ── Inventory ────────────────────────────────────────────────────────────────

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

// ── Status ───────────────────────────────────────────────────────────────────

func (c *Character) IsDead() bool { return c.HP <= 0 }

func (c *Character) Resurrect() {
	c.HP = c.MaxHP / 2
	c.Mana = c.MaxMana / 2
}

// ApplyPoison deals 10 damage if poisoned and ticks the counter down.
// Returns a log message, or "" if not poisoned.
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

// ── Helpers ───────────────────────────────────────────────────────────────────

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
