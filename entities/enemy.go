package entities

import (
	"fmt"
	"math/rand"
)

// ── Monster ───────────────────────────────────────────────────────────────────

type Monster struct {
	Name        string
	HP          int
	MaxHP       int
	Attack      int
	Defense     int
	XPReward    int
	GoldReward  int
	Initiative  int
	PoisonTurns int
	PatternID   int
}

func (m *Monster) IsDead() bool { return m.HP <= 0 }

// ── Constructors ─────────────────────────────────────────────────────────────

func NewChameauToxiqueLunaire() Monster {
	return Monster{
		Name: "Chameau Toxique Lunaire", HP: 30, MaxHP: 30,
		Attack: 3, Defense: 2, XPReward: 10, GoldReward: 5,
		Initiative: rand.Intn(100), PatternID: 1,
	}
}

func NewCloneBancalDeMacron() Monster {
	return Monster{
		Name: "Clone Bancal de Macron", HP: 25, MaxHP: 25,
		Attack: 4, Defense: 1, XPReward: 15, GoldReward: 7,
		Initiative: rand.Intn(100), PatternID: 2,
	}
}

func NewGardePrésidentielSpatial() Monster {
	return Monster{
		Name: "Garde Présidentiel Spatial", HP: 40, MaxHP: 40,
		Attack: 5, Defense: 4, XPReward: 20, GoldReward: 10,
		Initiative: rand.Intn(100), PatternID: 3,
	}
}

func NewEmmanuelMacroniusIV() Monster {
	return Monster{
		Name: "Emmanuel Macronius IV", HP: 150, MaxHP: 150,
		Attack: 8, Defense: 6, XPReward: 200, GoldReward: 50,
		Initiative: rand.Intn(100), PatternID: 0,
	}
}

func NewBrigite() Monster {
	return Monster{
		Name: "Brigite la Broyeuse", HP: 500, MaxHP: 500,
		Attack: 10, Defense: 8, XPReward: 1000, GoldReward: 300,
		Initiative: rand.Intn(100), PatternID: 4,
	}
}

// RandomMonster returns a random normal enemy scaled by floor.
func RandomMonster(floor int, rng *rand.Rand) Monster {
	roll := rng.Intn(100)
	var m Monster
	switch {
	case roll < 45:
		m = NewChameauToxiqueLunaire()
	case roll < 80:
		m = NewCloneBancalDeMacron()
	default:
		m = NewGardePrésidentielSpatial()
	}
	bonus := (floor - 1) * 2
	m.HP += bonus
	m.MaxHP += bonus
	m.Attack += bonus / 3
	return m
}

// ── Loot ─────────────────────────────────────────────────────────────────────

// LootDrop returns the item key dropped on kill (matches ItemsDB keys), or "".
func LootDrop(m *Monster) string {
	switch m.Name {
	case "Chameau Toxique Lunaire":
		return "bave de chameau mutant"
	case "Garde Présidentiel Spatial":
		return "sceptre-laser doré"
	case "Emmanuel Macronius IV", "Brigite la Broyeuse":
		return "trône gravitationnel"
	}
	return ""
}

// SpellDrop returns a spell name learned on kill, or "".
func SpellDrop(m *Monster) string {
	if m.Name == "Clone Bancal de Macron" {
		return "Explosion de sable cosmique"
	}
	return ""
}

// ── Enemy turn patterns ───────────────────────────────────────────────────────

// EnemyTurn resolves the enemy's action for this turn.
// It ticks enemy poison, dispatches the correct pattern, and returns log lines.
func EnemyTurn(mob *Monster, c *Character, turn int, rng *rand.Rand) []string {
	var msgs []string

	// Tick poison on the monster itself
	if mob.PoisonTurns > 0 {
		mob.HP -= 10
		if mob.HP < 0 {
			mob.HP = 0
		}
		mob.PoisonTurns--
		msgs = append(msgs, fmt.Sprintf("☠️ %s subit le poison ! (%d/%d PV)", mob.Name, mob.HP, mob.MaxHP))
		if mob.IsDead() {
			return msgs
		}
	}

	var action string
	switch mob.PatternID {
	case 0:
		action = patternMacroniusIV(mob, c, rng)
	case 1:
		action = patternChameau(mob, c, rng)
	case 2:
		action = patternClone(mob, c, rng)
	case 3:
		action = patternGarde(mob, c, rng)
	case 4:
		action = patternBrigite(mob, c, rng)
	default:
		action = basicAttack(mob, c, rng)
	}
	msgs = append(msgs, action)
	return msgs
}

// ── Patterns ─────────────────────────────────────────────────────────────────

func basicAttack(mob *Monster, c *Character, rng *rand.Rand) string {
	dmg := maxInt(1, mob.Attack+rng.Intn(4)-1)
	c.HP -= dmg
	if c.HP < 0 {
		c.HP = 0
	}
	return fmt.Sprintf("%s attaque ! %d dégâts. (%d/%d PV)", mob.Name, dmg, c.HP, c.MaxHP)
}

func patternChameau(mob *Monster, c *Character, rng *rand.Rand) string {
	if rng.Intn(100) < 20 && c.PoisonTurns == 0 {
		c.PoisonTurns = 3
		return fmt.Sprintf("%s : Crachat Stellaire ! Vous êtes empoisonné (3 tours).", mob.Name)
	}
	return basicAttack(mob, c, rng)
}

func patternClone(mob *Monster, c *Character, rng *rand.Rand) string {
	if rng.Intn(100) < 50 {
		c.HP -= 1
		if c.HP < 0 {
			c.HP = 0
		}
		return fmt.Sprintf("%s : Discours Infini ! Vous perdez 1 PV de concentration.", mob.Name)
	}
	return basicAttack(mob, c, rng)
}

func patternGarde(mob *Monster, c *Character, rng *rand.Rand) string {
	if rng.Intn(100) < 30 {
		dmg := 20
		c.HP -= dmg
		if c.HP < 0 {
			c.HP = 0
		}
		return fmt.Sprintf("%s : Sceptre-Laser ! %d dégâts ! (%d/%d PV)", mob.Name, dmg, c.HP, c.MaxHP)
	}
	return basicAttack(mob, c, rng)
}

func patternMacroniusIV(mob *Monster, c *Character, rng *rand.Rand) string {
	roll := rng.Intn(100)
	var dmg int
	var name string
	switch {
	case roll < 30:
		dmg, name = 30, "son armée"
	case roll < 60:
		dmg, name = 50, "le 49.3"
	case roll < 80:
		dmg, name = 40, "la réforme des retraites"
	default:
		dmg, name = 8, "une attaque basique"
	}
	c.HP -= dmg
	if c.HP < 0 {
		c.HP = 0
	}
	return fmt.Sprintf("%s utilise %s ! %d dégâts. (%d/%d PV)", mob.Name, name, dmg, c.HP, c.MaxHP)
}

func patternBrigite(mob *Monster, c *Character, rng *rand.Rand) string {
	roll := rng.Intn(100)

	// Enrage at 50% HP
	if mob.HP <= mob.MaxHP/2 && roll < 5 {
		dmg := 200
		c.HP -= dmg
		if c.HP < 0 {
			c.HP = 0
		}
		return fmt.Sprintf("💀 BRIGITE : Dynastie Élyséenne ! %d dégâts cataclysmiques !", dmg)
	}

	type move struct {
		chance int
		name   string
		dmg    int
		heal   int
	}
	moves := []move{
		{15, "Coup de Sac Vuitton", 1, 0},
		{35, "Frappe Première Dame", 35, 0},
		{50, "Main de Fer dans un Gant Dior", 50, 0},
		{60, "Retouche Esthétique", 0, 25},
		{70, "Gifle Stellaire", 100, 0},
		{80, "Baiser Assassin", 70, 0},
		{85, "Coup de Talon Cosmique", 60, 0},
		{90, "Serrage de Main Mortel", 60, 0},
		{95, "Pose de Selfie Explosive", 60, 0},
	}

	for _, mv := range moves {
		if roll < mv.chance {
			if mv.heal > 0 {
				healed := mv.heal + rng.Intn(6)
				mob.HP += healed
				if mob.HP > mob.MaxHP {
					mob.HP = mob.MaxHP
				}
				return fmt.Sprintf("✨ Brigite : %s → récupère %d PV ! (%d/%d)", mv.name, healed, mob.HP, mob.MaxHP)
			}
			c.HP -= mv.dmg
			if c.HP < 0 {
				c.HP = 0
			}
			return fmt.Sprintf("💥 Brigite : %s → %d dégâts ! (%d/%d PV)", mv.name, mv.dmg, c.HP, c.MaxHP)
		}
	}
	return basicAttack(mob, c, rng)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
