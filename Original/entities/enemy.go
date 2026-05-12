package entities

import (
	"fmt"
	"math"
	"math/rand"
	"os"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Variables globales pour les sprites du nécrom (chargement unique)
var NecromancerSprites []rl.Texture2D 
var NecromancerSpritesLoaded bool = false

type Enemy struct {
	Name                 string
	X, Y                 float32
	Width, Height        float32
	Speed                float32
	HP, MaxHP            int
	Attack, Defense      int
	XPReward, GoldReward int
	FrameIndex           int
	FrameTimer           float32
	FrameTime            float32
	Texture              rl.Texture2D
	FacingLeft           bool
	IsDead               bool
	Scale                float32        // Pour agrandir le nécrom
	AnimMove             []rl.Texture2D // 8 frames de déplacement
	AnimIdle             []rl.Texture2D
	AnimDamaged          []rl.Texture2D
	AnimSort             []rl.Texture2D
	AnimHeal             []rl.Texture2D
	AnimFireball         []rl.Texture2D
	AnimDeath            []rl.Texture2D
	CurrentAnim          []rl.Texture2D
	AnimState            string
	AnimLoop             bool
}

type Monster struct {
	Name              string
	HP                int
	MaxHP             int
	Attack            int
	Defense           int
	XPReward          int
	GoldReward        int
	Initiative        int
	PoisonTurns       int
	FireballBurnTurns int
	PatternID         int
	LastAction        string
}

func (m *Monster) IsDead() bool { return m.HP <= 0 }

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

func SpellDrop(m *Monster) string {
	if m.Name == "Clone Bancal de Macron" {
		return "Explosion de sable cosmique"
	}
	return ""
}

func EnemyTurn(mob *Monster, c *Character, turn int, rng *rand.Rand) []string {
	var msgs []string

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
	case 5:
		action = patternNecromancer(mob, c, rng)
	default:
		action = basicAttack(mob, c, rng)
	}
	msgs = append(msgs, action)
	return msgs
}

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

func patternNecromancer(mob *Monster, c *Character, rng *rand.Rand) string {
	roll := rng.Intn(100)

	if mob.HP <= mob.MaxHP*2/3 && roll < 40 {
		heal := 25
		mob.HP += heal
		if mob.HP > mob.MaxHP {
			mob.HP = mob.MaxHP
		}
		mob.LastAction = "heal"
		return fmt.Sprintf("✨ %s utilise Soin Nécrotique ! +%d PV (%d/%d)", mob.Name, heal, mob.HP, mob.MaxHP)
	}

	if roll < 65 {
		dmg := 20
		c.HP -= dmg
		if c.HP < 0 {
			c.HP = 0
		}
		c.FireballBurnTurns = 3
		mob.LastAction = "fireball"
		return fmt.Sprintf("🔥 %s lance Boule de Feu ! %d dégâts + brûlure (10 PV/tour). (%d/%d PV)", mob.Name, dmg, c.HP, c.MaxHP)
	}

	if roll < 95 {
		dmg := 15
		c.HP -= dmg
		if c.HP < 0 {
			c.HP = 0
		}
		mob.LastAction = "sort"
		return fmt.Sprintf("⚡ %s lance une attaque mystique ! %d dégâts. (%d/%d PV)", mob.Name, dmg, c.HP, c.MaxHP)
	}

	mob.LastAction = "sort"
	return basicAttack(mob, c, rng)
}

func NewNecromancerMonster() Monster {
	return Monster{
		Name:       "Nécromancer",
		HP:         40,
		MaxHP:      40,
		Attack:     10,
		Defense:    5,
		XPReward:   35,
		GoldReward: 20,
		Initiative: rand.Intn(100),
		PatternID:  5,
	}
}

func NewNecromancer(x, y float32) Enemy {
	// Charger les frames de chaque animation du nécrom
	load := func(dir string) []rl.Texture2D {
		var anim []rl.Texture2D
		for i := 1; ; i++ {
			texturePath := fmt.Sprintf("necrom/%s/%d-necrom_%s.png", dir, i, dir)
			if _, err := os.Stat(texturePath); err != nil {
				break
			}
			texture := rl.LoadTexture(texturePath)
			rl.SetTextureFilter(texture, rl.FilterPoint)
			anim = append(anim, texture)
		}
		return anim
	}

	animIdle := load("immobile")
	animDamaged := load("damaged")
	animSort := load("sort")
	animHeal := load("heal")
	animFireball := load("fireball")
	animDeath := load("death")

	return Enemy{
		Name:         "Nécromancer",
		X:            x,
		Y:            y,
		Width:        32,
		Height:       32,
		Speed:        198.0,
		HP:           40,
		MaxHP:        40,
		Attack:       10,
		Defense:      5,
		XPReward:     35,
		GoldReward:   20,
		FrameIndex:   0,
		FrameTimer:   0,
		FrameTime:    0.12,
		FacingLeft:   false,
		IsDead:       false,
		Scale:        1.8,
		AnimMove:     animIdle,
		AnimIdle:     animIdle,
		AnimDamaged:  animDamaged,
		AnimSort:     animSort,
		AnimHeal:     animHeal,
		AnimFireball: animFireball,
		AnimDeath:    animDeath,
		CurrentAnim:  animIdle,
		AnimState:    "idle",
		AnimLoop:     true,
	}
}

func (e *Enemy) SetAnimationState(state string) {
	switch state {
	case "damaged":
		if len(e.AnimDamaged) > 0 {
			e.CurrentAnim = e.AnimDamaged
			e.AnimLoop = false
			e.AnimState = "damaged"
		}
	case "sort":
		if len(e.AnimSort) > 0 {
			e.CurrentAnim = e.AnimSort
			e.AnimLoop = false
			e.AnimState = "sort"
		}
	case "heal":
		if len(e.AnimHeal) > 0 {
			e.CurrentAnim = e.AnimHeal
			e.AnimLoop = false
			e.AnimState = "heal"
		}
	case "fireball":
		if len(e.AnimFireball) > 0 {
			e.CurrentAnim = e.AnimFireball
			e.AnimLoop = false
			e.AnimState = "fireball"
		}
	case "immobile":
		if len(e.AnimIdle) > 0 {
			e.CurrentAnim = e.AnimIdle
			e.AnimLoop = true
			e.AnimState = "idle"
		}
	case "death":
		if len(e.AnimDeath) > 0 {
			e.CurrentAnim = e.AnimDeath
			e.AnimLoop = false
			e.AnimState = "death"
		}
	default:
		if len(e.AnimIdle) > 0 {
			e.CurrentAnim = e.AnimIdle
			e.AnimLoop = true
			e.AnimState = "idle"
		}
	}
	e.FrameIndex = 0
	e.FrameTimer = 0
}

// UpdateAnimation met à jour l'animation de l'ennemi
func (e *Enemy) UpdateAnimation(dt float32) {
	if e.CurrentAnim == nil || len(e.CurrentAnim) == 0 {
		e.CurrentAnim = e.AnimIdle
	}
	if len(e.CurrentAnim) == 0 {
		return
	}

	e.FrameTimer += dt
	if e.FrameTimer >= e.FrameTime {
		e.FrameTimer -= e.FrameTime
		e.FrameIndex++
		if e.FrameIndex >= len(e.CurrentAnim) {
			if e.AnimLoop {
				e.FrameIndex = 0
			} else {
				if e.AnimState == "death" {
					e.FrameIndex = len(e.CurrentAnim) - 1
				} else {
					e.SetAnimationState("idle")
				}
			}
		}
	}
}

// MoveTowardsPlayer déplace l'ennemi vers le joueur
func (e *Enemy) MoveTowardsPlayer(playerX, playerY float32, dt float32) {
	dx := playerX - e.X
	dy := playerY - e.Y
	distance := float32(math.Sqrt(float64(dx*dx + dy*dy)))

	if distance > 0.1 { // Éviter la division par zéro
		// Normaliser le vecteur et appliquer la vitesse
		e.X += (dx / distance) * e.Speed * dt
		e.Y += (dy / distance) * e.Speed * dt

		// Mettre à jour la direction du flip
		e.FacingLeft = dx < 0
	}
}

// CheckPlayerCollision vérifie si l'ennemi touche le joueur
func (e *Enemy) CheckPlayerCollision(playerX, playerY, playerWidth, playerHeight float32) bool {
	return e.X < playerX+playerWidth &&
		e.X+e.Width > playerX &&
		e.Y < playerY+playerHeight &&
		e.Y+e.Height > playerY
}

func (e *Enemy) ToMonster() Monster {
	return Monster{
		Name:       e.Name,
		HP:         e.HP,
		MaxHP:      e.MaxHP,
		Attack:     e.Attack,
		Defense:    e.Defense,
		XPReward:   e.XPReward,
		GoldReward: e.GoldReward,
		Initiative: rand.Intn(100),
		PatternID:  5,
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
