package game

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"

	"tactifight/Original/entities"
	"tactifight/Original/systems"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	ScreenWidth  = 1280
	ScreenHeight = 720
	TileSize     = 32
	PlayerSpeed  = 180.0
	InteractDist = 42.0
)

type TileType int

const (
	TileVoid TileType = iota
	TileSand
	TileGrass
	TileStone
	TileWater
	TileWood
	TileRoadA
	TileRoadB
	TileRoute80 // routes façonnage (secondplan/80-routes.png)
)

const secondplanRoutesTexID = 80

type Warp struct {
	X, Y      int
	TargetMap string
	TargetX   int
	TargetY   int
	Label     string
}

type NPC struct {
	Name      string
	Role      string
	X, Y      float32
	Color     rl.Color
	Dialogues []string
}

// avec world x , y : je peux définir ou je vais placer mon objet dans la map
type Building struct {
	AssetID  int  // importe les objets ( images) id reconnu en fonction du nom de l'image ex: 49.png , id = 49
	WorldX   int  // coordonée en horizontal
	WorldY   int  // coordonée en vertical
	Collides bool // donner des collisions ou pas
	Visible  bool // définir si l'objet va être affiché ou pas
	HitW     int
	HitH     int
}

type GameMap struct {
	Name        string
	Width       int
	Height      int
	Tiles       [][]TileType
	Warps       []Warp
	NPCs        []NPC
	DangerZones map[[2]int]bool
	Buildings   []Building
}

type GameMode int

const (
	ModeMainMenu GameMode = iota
	ModeClassSelect
	ModeWorld
	ModeInventory
	ModeShop
	ModeForge
	ModeBattle
	ModePause
	ModeSell
)

type Game struct {
	Mode                GameMode
	Maps                map[string]*GameMap
	CurrentMap          *GameMap
	Player              entities.Character
	Combat              *systems.WaveState
	Camera              rl.Camera2D
	Interaction         string
	BottomMessage       string
	Rng                 *rand.Rand
	MenuIndex           int
	ClassIndex          int
	ShopIndex           int
	ForgeIndex          int
	SellIndex           int
	ShowMap             bool
	CurrentMerchantName string

	// Variables pour le clignotement rouge des objets
	FlashItemSlot int
	FlashTimer    float32
	FlashDuration float32
	FlashCount    int
	FlashMaxCount int

	// Variables pour les ennemis
	Enemies          []entities.Enemy
	ActiveEnemy      *entities.Enemy
	CombatBackground rl.Texture2D
	GreekSanctuary   rl.Texture2D

	TerrainTex     rl.Texture2D
	BuildingTex    rl.Texture2D
	Firstplan      map[int]rl.Texture2D
	Secondplan     map[int]rl.Texture2D
	BuildingFx     rl.Shader
	MenuBackground rl.Texture2D
	ItemIcons      map[string]rl.Texture2D

	// Invasion timer
	InvasionTimer   float32
	InvasionSpawned bool
	InvasionWave    int
}

func New() *Game {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	greek := BuildGreekCityMap()

	g := &Game{
		Mode: ModeMainMenu,
		Maps: map[string]*GameMap{
			greek.Name: greek,
		},
		CurrentMap:      greek,
		BottomMessage:   "Appuie sur Entrée pour commencer.",
		Rng:             rng,
		InvasionTimer:   30.0,
		InvasionSpawned: false,
		InvasionWave:    1,
	}
	g.Camera = rl.Camera2D{Zoom: 2.0}

	g.TerrainTex = rl.LoadTexture(assetPath("map", "secondplan", "terrain_32px.png"))
	g.BuildingTex = rl.LoadTexture(assetPath("map", "firstplan", "buildings_32px.png"))
	g.MenuBackground = rl.LoadTexture(assetPath("ui", "back-uimenu-maison.png"))
	g.GreekSanctuary = rl.LoadTexture(assetPath("map", "fight", "greek_sactuary.jpg"))
	g.ItemIcons = make(map[string]rl.Texture2D)
	g.loadItemIcons()

	// Initialiser le joueur au centre de la ville
	g.SpawnPlayerInCity()

	g.Player = entities.NewCharacter("Commandant", "Sentinelle")
	g.Firstplan = make(map[int]rl.Texture2D)
	g.Secondplan = make(map[int]rl.Texture2D)
	g.BuildingFx = rl.LoadShaderFromMemory("", buildingMatteFragmentShader)

	return g
}

const buildingMatteFragmentShader = `
#version 330
in vec2 fragTexCoord;
in vec4 fragColor;
out vec4 finalColor;
uniform sampler2D texture0;

void main() {
    vec4 texel = texture(texture0, fragTexCoord) * fragColor;
    float maxc = max(texel.r, max(texel.g, texel.b));
    float minc = min(texel.r, min(texel.g, texel.b));
    float chroma = maxc - minc;

    // Supprime le matte noir/gris foncé issu des découpes.
    // On cible les zones sombres peu saturées (pas les couleurs de toit).
    if (maxc < 0.28 && chroma < 0.10) {
        discard;
    }
    finalColor = texel;
}
`

func assetPath(parts ...string) string {
	cand := filepath.Join(parts...)
	if _, err := os.Stat(cand); err == nil {
		return cand
	}

	cand = filepath.Join(append([]string{"Original"}, parts...)...)
	if _, err := os.Stat(cand); err == nil {
		return cand
	}

	if exe, err := os.Executable(); err == nil {
		base := filepath.Dir(exe)
		cand = filepath.Join(base, filepath.Join(parts...))
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
		cand = filepath.Join(base, filepath.Join(append([]string{"Original"}, parts...)...))
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
	}

	return filepath.Join(parts...)
}

func (g *Game) ResetPlayer(name, class string) {
	g.Player = entities.NewCharacter(name, class)
	// Spawn sur la grande place (pierre), au centre du hub cité
	g.Player.X = float32(92*TileSize + TileSize/2)
	g.Player.Y = float32(44*TileSize + TileSize/2)
	g.Player.World = g.CurrentMap.Name
	g.InvasionWave = 1
	g.InvasionTimer = 30.0
	g.InvasionSpawned = false
	g.Enemies = nil
}

func (g *Game) loadItemIcons() {
	// Mapping direct pour contourner les problèmes d'encodage
	itemToDirectPath := map[string]string{
		"coin":               "devise/84-coin.png",
		"potion de mana":     "consommables/81-potion_mana.png",
		"potion de santé":    "consommables/82-health_potion.png",
		"potion puissante":   "consommables/83-strong_potion.png",
		"armure d'argent":    "equipements/armures/85-silver_armor.png",
		"armure dorée":       "equipements/armures/86-golden_armor.png",
		"épée dorée":         "equipements/armes/87-epee_doree.png",
		"épée corrompue":     "equipements/armes/88-epee_corrompue.png",
		"glaive du guerrier": "equipements/armes/89-glaive_du_guerrier.png",
		"épée de feu":        "equipements/armes/90-epee_de_feu.png",
		"épée de foudre":     "equipements/armes/91-epee_de_foudre.png",
		"dague empoisonée":   "equipements/armes/92-dague_empoisonee.png",
	}

	for key, item := range entities.ItemsDB {
		if item.Icon == "" {
			continue
		}

		var img *rl.Image

		// Utiliser le chemin direct si disponible, sinon le chemin original
		if directPath, exists := itemToDirectPath[key]; exists {
			fullPath := assetPath(directPath)
			img = rl.LoadImage(fullPath)
		} else {
			// Fallback au chemin original
			fullPath := assetPath(item.Icon)
			img = rl.LoadImage(fullPath)
		}

		if img == nil {
			continue // Skip this item if no image found
		}

		rl.ImageColorReplace(img, rl.White, rl.NewColor(0, 0, 0, 0))
		rl.ImageAlphaClear(img, rl.White, 0.95)
		tex := rl.LoadTextureFromImage(img)
		rl.UnloadImage(img)
		g.ItemIcons[key] = tex

		// Debug: Afficher les informations sur les textures chargées
	}
}

func (g *Game) isBlocked(tx, ty int) bool {
	if tx < 0 || ty < 0 || tx >= g.CurrentMap.Width || ty >= g.CurrentMap.Height {
		return true
	}
	t := g.CurrentMap.Tiles[ty][tx]
	return t == TileWater
}

func (g *Game) Update(dt float32) {
	switch g.Mode {
	case ModeMainMenu:
		g.updateMainMenu()
	case ModeClassSelect:
		g.updateClassSelect()
	case ModeWorld:
		g.updateWorld(dt)
	case ModeInventory:
		g.updateInventory()
	case ModeShop:
		g.updateShop()
	case ModeSell:
		g.updateSell()
	case ModeForge:
		g.updateForge()
	case ModeBattle:
		g.updateBattle(dt)
	case ModePause:
		g.updatePause()
	}
}

func (g *Game) Draw() {
	switch g.Mode {
	case ModeMainMenu:
		g.DrawMainMenu()
	case ModeClassSelect:
		g.DrawClassSelect()
	case ModeWorld:
		g.DrawWorld()
	case ModeInventory:
		g.DrawWorld()
		g.DrawInventoryOverlay()
	case ModeShop:
		g.DrawWorld()
		g.DrawShopOverlay()
	case ModeSell:
		g.DrawWorld()
		g.DrawSellOverlay()
	case ModeForge:
		g.DrawWorld()
		g.DrawForgeOverlay()
	case ModeBattle:
		g.DrawBattle()
	case ModePause:
		g.DrawWorld()
		g.DrawPauseOverlay()
	}
}

func (g *Game) updateMainMenu() {
	if g.MenuIndex < 0 || g.MenuIndex > 2 {
		g.MenuIndex = 0
	}
	if rl.IsKeyPressed(rl.KeyUp) {
		g.MenuIndex--
		if g.MenuIndex < 0 {
			g.MenuIndex = 2
		}
	}
	if rl.IsKeyPressed(rl.KeyDown) {
		g.MenuIndex++
		if g.MenuIndex > 2 {
			g.MenuIndex = 0
		}
	}
	if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace) {
		switch g.MenuIndex {
		case 0:
			g.Mode = ModeWorld
			g.BottomMessage = "Bienvenue dans la cité grecque."
		case 1:
			g.ClassIndex = 0
			g.Mode = ModeClassSelect
		case 2:
			rl.CloseWindow()
			os.Exit(0)
		}
	}
}

func (g *Game) updateClassSelect() {
	classes := []string{"Assassin", "Sentinelle", "Tank"}
	if rl.IsKeyPressed(rl.KeyUp) {
		g.ClassIndex--
		if g.ClassIndex < 0 {
			g.ClassIndex = len(classes) - 1
		}
	}
	if rl.IsKeyPressed(rl.KeyDown) {
		g.ClassIndex++
		if g.ClassIndex >= len(classes) {
			g.ClassIndex = 0
		}
	}
	if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace) {
		g.ResetPlayer("Commandant", classes[g.ClassIndex])
		g.BottomMessage = "Classe : " + classes[g.ClassIndex]
		g.Mode = ModeWorld
	}
	if rl.IsKeyPressed(rl.KeyEscape) {
		g.Mode = ModeMainMenu
		g.MenuIndex = 0
	}
}

func (g *Game) updateWorld(dt float32) {
	g.Interaction = ""

	// Update invasion timer
	if !g.InvasionSpawned {
		g.InvasionTimer -= dt
		if g.InvasionTimer <= 0 {
			g.SpawnInvasionEnemies()
			g.InvasionSpawned = true
		}
	} else if g.aliveEnemiesCount() == 0 {
		// Tous les ennemis vivants de la vague ont été éliminés : passer à la vague suivante
		g.InvasionWave++
		g.InvasionSpawned = false
		g.InvasionTimer = 60.0
		g.Player.MaxHP += 25
		g.Player.HP += 25
		if g.Player.HP > g.Player.MaxHP {
			g.Player.HP = g.Player.MaxHP
		}
		g.BottomMessage = fmt.Sprintf("Wave-%02d arrive dans 60s ! +25 PV", g.InvasionWave)
		g.Enemies = nil
	}

	// Toggle de la map - doit être exécuté AVANT tout return
	if rl.IsKeyPressed(rl.KeyComma) {
		g.ShowMap = !g.ShowMap
		if g.ShowMap {
			g.BottomMessage = ""
		} else {
			g.BottomMessage = ""
		}
	}

	if rl.IsKeyPressed(rl.KeyEscape) {
		if g.ShowMap {
			g.ShowMap = false
			g.BottomMessage = ""
		} else {
			g.Mode = ModePause
			return
		}
	}
	if rl.IsKeyPressed(rl.KeyI) {
		g.Mode = ModeInventory
		return
	}

	mx, my := float32(0), float32(0)
	if rl.IsKeyDown(rl.KeyLeft) || rl.IsKeyDown(rl.KeyA) {
		mx -= 1
	}
	if rl.IsKeyDown(rl.KeyRight) || rl.IsKeyDown(rl.KeyD) {
		mx += 1
	}
	if rl.IsKeyDown(rl.KeyUp) || rl.IsKeyDown(rl.KeyW) {
		my -= 1
	}
	if rl.IsKeyDown(rl.KeyDown) || rl.IsKeyDown(rl.KeyS) {
		my += 1
	}
	if mx != 0 || my != 0 {
		if mx != 0 && my != 0 {
			mx *= 0.7071
			my *= 0.7071
		}
		g.Player.FacingX = mx
		g.Player.FacingY = my
		g.movePlayer(mx*PlayerSpeed*dt, my*PlayerSpeed*dt)
	}

	if rl.IsKeyPressed(rl.KeyE) {
		if !g.tryInteractNPC() {
			if !g.tryWarp() {
				g.BottomMessage = "Rien à faire ici."
			}
		}
	}

	// Dash - clic droit pour un déplacement court de 150 pixels
	if rl.IsMouseButtonPressed(rl.MouseButtonRight) && g.Player.CanDash {
		// Distance fixe du dash
		dashDistance := float32(150)

		// Direction du joueur (basée sur FacingX/FacingY)
		dir := rl.Vector2Normalize(rl.Vector2{X: g.Player.FacingX, Y: g.Player.FacingY})

		// Calculer la nouvelle position
		newX := g.Player.X + dir.X*dashDistance
		newY := g.Player.Y + dir.Y*dashDistance

		// Vérifier les collisions avant le dash
		if !g.collides(newX, newY) {
			g.Player.X = newX
			g.Player.Y = newY
		}

		// Activer la traînée et les particules
		g.Player.DashTrail = make([]rl.Vector2, 0)
		g.Player.DashTrailTimer = 0.15

		// Générer 150 particules de foudre très visibles
		for i := 0; i < 150; i++ {
			angle := rand.Float32() * 2 * math.Pi
			speed := 50 + rand.Float32()*50 // vitesse lente pour être visible
			vel := rl.Vector2{
				X: float32(math.Cos(float64(angle))) * speed,
				Y: float32(math.Sin(float64(angle))) * speed,
			}
			particle := entities.LightningParticle{
				Pos:   rl.Vector2{X: g.Player.X, Y: g.Player.Y},
				Vel:   vel,
				Life:  0.35,                 // durée augmentée
				Size:  5 + rand.Float32()*4, // taille 5 à 9 pixels
				Color: rl.Yellow,
			}
			g.Player.LightningParticles = append(g.Player.LightningParticles, particle)
		}

		g.Player.CanDash = false
		g.Player.DashTimer = 0
	}

	// Mettre à jour la traînée du dash
	if g.Player.DashTrailTimer > 0 {
		g.Player.DashTrailTimer -= rl.GetFrameTime()
		g.Player.DashTrail = append(g.Player.DashTrail, rl.Vector2{X: g.Player.X, Y: g.Player.Y})
	} else {
		g.Player.DashTrail = g.Player.DashTrail[:0]
	}

	// Mettre à jour les particules de foudre
	for i := range g.Player.LightningParticles {
		p := &g.Player.LightningParticles[i]
		p.Pos.X += p.Vel.X * rl.GetFrameTime()
		p.Pos.Y += p.Vel.Y * rl.GetFrameTime()
		p.Life -= rl.GetFrameTime()
		// Fade progressif basé sur la vie restante (plus visible)
		p.Color = rl.Fade(rl.Yellow, p.Life*3)
	}

	// Supprimer les particules mortes
	for i := len(g.Player.LightningParticles) - 1; i >= 0; i-- {
		if g.Player.LightningParticles[i].Life <= 0 {
			g.Player.LightningParticles = append(g.Player.LightningParticles[:i], g.Player.LightningParticles[i+1:]...)
		}
	}

	// Recharge du dash
	if !g.Player.CanDash {
		g.Player.DashTimer += dt
		if g.Player.DashTimer >= g.Player.DashCooldown {
			g.Player.DashTimer = g.Player.DashCooldown
			g.Player.CanDash = true
		}
	}

	// B — déclencher un combat en vagues
	if rl.IsKeyPressed(rl.KeyB) {
		g.StartWaveEncounter()
	}

	// Mettre à jour les ennemis
	g.UpdateEnemies(rl.GetFrameTime())

	g.updateContextHint()
	g.centerCamera()
}

type inventoryGroup struct {
	Key        string
	Count      int
	FirstIndex int
}

func aggregateInventory(inventory []string) []inventoryGroup {
	groups := make([]inventoryGroup, 0, len(inventory))
	indexByKey := map[string]int{}
	for i, key := range inventory {
		if idx, ok := indexByKey[key]; ok {
			groups[idx].Count++
		} else {
			indexByKey[key] = len(groups)
			groups = append(groups, inventoryGroup{Key: key, Count: 1, FirstIndex: i})
		}
	}
	return groups
}

func (g *Game) updateInventory() {
	// Mettre à jour l'animation de clignotement
	g.updateFlashAnimation(rl.GetFrameTime())

	if rl.IsKeyPressed(rl.KeyI) || rl.IsKeyPressed(rl.KeyQ) || rl.IsKeyPressed(rl.KeyEscape) {
		g.Mode = ModeWorld
		return
	}

	groups := aggregateInventory(g.Player.Inventory)

	if rl.IsMouseButtonPressed(rl.MouseLeftButton) {
		mouseX, mouseY := rl.GetMouseX(), rl.GetMouseY()
		weaponRect, armorRect, _, gridRects := inventoryOverlayRects()
		if mouseOverRect(weaponRect, mouseX, mouseY) && g.Player.Equipment.Weapon != "" {
			g.BottomMessage = g.Player.UnequipWeapon()
			return
		}
		if mouseOverRect(armorRect, mouseX, mouseY) && g.Player.Equipment.Armor != "" {
			g.BottomMessage = g.Player.UnequipArmor()
			return
		}
		for i, slot := range gridRects {
			if mouseOverRect(slot, mouseX, mouseY) && i < len(groups) {
				message := systems.UseItemOutOfCombat(&g.Player, groups[i].FirstIndex)
				g.BottomMessage = message

				// Vérifier si le message indique une consommation refusée
				if strings.Contains(message, "ne peut pas être consommée") ||
					strings.Contains(message, "PV au maximum") ||
					strings.Contains(message, "Mana au maximum") {
					g.flashItemBorderRed(groups[i].FirstIndex)
				}
				return
			}
		}
	}

	if rl.IsKeyPressed(rl.KeyUp) && g.MenuIndex > 0 {
		g.MenuIndex--
	}
	if rl.IsKeyPressed(rl.KeyDown) && g.MenuIndex < len(groups)-1 {
		g.MenuIndex++
	}
	if rl.IsKeyPressed(rl.KeyEnter) && len(groups) > 0 {
		msg := systems.UseItemOutOfCombat(&g.Player, groups[g.MenuIndex].FirstIndex)
		g.BottomMessage = msg
		if g.MenuIndex >= len(groups) && g.MenuIndex > 0 {
			g.MenuIndex--
		}
	}
}

func (g *Game) updateSell() {
	if rl.IsKeyPressed(rl.KeyEscape) || rl.IsKeyPressed(rl.KeyA) {
		g.Mode = ModeWorld
		g.BottomMessage = ""
		return
	}

	inventorySize := len(g.Player.Inventory)
	if inventorySize == 0 {
		return
	}

	cols := 5

	// Navigation avec Z/Q/S/D et flèches
	if rl.IsKeyPressed(rl.KeyZ) || rl.IsKeyPressed(rl.KeyUp) {
		if g.SellIndex-cols >= 0 {
			g.SellIndex -= cols
		}
	}
	if rl.IsKeyPressed(rl.KeyS) || rl.IsKeyPressed(rl.KeyDown) {
		if g.SellIndex+cols < inventorySize {
			g.SellIndex += cols
		} else if g.SellIndex < inventorySize-1 {
			g.SellIndex = inventorySize - 1
		}
	}
	if rl.IsKeyPressed(rl.KeyQ) || rl.IsKeyPressed(rl.KeyLeft) {
		if g.SellIndex%cols > 0 {
			g.SellIndex--
		}
	}
	if rl.IsKeyPressed(rl.KeyD) || rl.IsKeyPressed(rl.KeyRight) {
		if g.SellIndex%cols < cols-1 && g.SellIndex+1 < inventorySize {
			g.SellIndex++
		}
	}

	// Vente avec clic gauche
	if rl.IsMouseButtonPressed(rl.MouseLeftButton) {
		mouseX, mouseY := rl.GetMouseX(), rl.GetMouseY()
		_, _, _, gridRects := inventoryOverlayRects()

		// Vérifier si le clic est sur un objet valide
		for i, slot := range gridRects {
			if i < inventorySize && mouseOverRect(slot, mouseX, mouseY) {
				g.SellIndex = i // Mettre à jour l'index sélectionné
				g.BottomMessage = systems.SellItem(&g.Player, g.SellIndex)
				if g.SellIndex >= inventorySize && g.SellIndex > 0 {
					g.SellIndex--
				}
				break
			}
		}
	}
}

func (g *Game) updateShop() {
	stock := systems.GetMerchantStock(g.CurrentMerchantName)
	if rl.IsKeyPressed(rl.KeyEscape) || rl.IsKeyPressed(rl.KeyA) {
		g.Mode = ModeWorld
		g.BottomMessage = ""
		return
	}

	if len(stock) == 0 {
		return
	}

	cols := 5

	// Navigation avec Z/Q/S/D et flèches
	if rl.IsKeyPressed(rl.KeyZ) || rl.IsKeyPressed(rl.KeyUp) {
		if g.ShopIndex-cols >= 0 {
			g.ShopIndex -= cols
		}
	}
	if rl.IsKeyPressed(rl.KeyS) || rl.IsKeyPressed(rl.KeyDown) {
		if g.ShopIndex+cols < len(stock) {
			g.ShopIndex += cols
		} else if g.ShopIndex < len(stock)-1 {
			g.ShopIndex = len(stock) - 1
		}
	}
	if rl.IsKeyPressed(rl.KeyQ) || rl.IsKeyPressed(rl.KeyLeft) {
		if g.ShopIndex%cols > 0 {
			g.ShopIndex--
		}
	}
	if rl.IsKeyPressed(rl.KeyD) || rl.IsKeyPressed(rl.KeyRight) {
		if g.ShopIndex%cols < cols-1 && g.ShopIndex+1 < len(stock) {
			g.ShopIndex++
		}
	}

	// Achat avec clic gauche
	if rl.IsMouseButtonPressed(rl.MouseLeftButton) {
		mouseX, mouseY := rl.GetMouseX(), rl.GetMouseY()
		_, _, _, gridRects := inventoryOverlayRects()

		// Vérifier si le clic est sur un objet valide
		for i, slot := range gridRects {
			if i < len(stock) && mouseOverRect(slot, mouseX, mouseY) {
				g.ShopIndex = i // Mettre à jour l'index sélectionné
				g.BottomMessage = systems.BuyItem(&g.Player, g.ShopIndex, stock)
				break
			}
		}
	}
	// T — échanger les jetons de combat contre de l'or
	if rl.IsKeyPressed(rl.KeyT) {
		g.BottomMessage = systems.ExchangeTokens(&g.Player)
	}
}

func (g *Game) updateForge() {
	if rl.IsKeyPressed(rl.KeyQ) || rl.IsKeyPressed(rl.KeyEscape) || rl.IsKeyPressed(rl.KeyA) {
		g.Mode = ModeWorld
		g.BottomMessage = ""
		return
	}
	if rl.IsKeyPressed(rl.KeyUp) && g.ForgeIndex > 0 {
		g.ForgeIndex--
	}
	if rl.IsKeyPressed(rl.KeyDown) && g.ForgeIndex < len(systems.ForgeRecipes)-1 {
		g.ForgeIndex++
	}
	if rl.IsKeyPressed(rl.KeyEnter) {
		g.BottomMessage = systems.CraftItem(&g.Player, g.ForgeIndex)
	}
	if rl.IsKeyPressed(rl.KeyOne) {
		g.BottomMessage = systems.UpgradeWeapon(&g.Player)
	}
	if rl.IsKeyPressed(rl.KeyTwo) {
		g.BottomMessage = systems.UpgradeArmor(&g.Player)
	}
	if rl.IsKeyPressed(rl.KeyThree) {
		g.BottomMessage = systems.RepairAll(&g.Player)
	}
}

func (g *Game) updateBattle(dt float32) {
	if g.ActiveEnemy != nil {
		g.ActiveEnemy.UpdateAnimation(dt)
	}
	if g.Combat == nil {
		g.ActiveEnemy = nil
		g.Mode = ModeWorld
		return
	}
	if g.Combat.Current != nil {
		g.syncCombatEnemyState()
	}

	// Propagate wave / combat phase
	g.Combat.Tick(g.Player.Etage)

	switch g.Combat.Phase {
	case systems.WavePhaseDefeat:
		g.Mode = ModeWorld
		g.BottomMessage = "💀 Défaite ! Vous revenez à la wave-01 avec 100 PV."
		g.Combat = nil
		g.ActiveEnemy = nil
		g.Player.MaxHP = 100
		g.Player.HP = 100
		g.InvasionWave = 1
		g.InvasionTimer = 30.0
		g.InvasionSpawned = false
		g.Enemies = nil

	case systems.WavePhaseFled:
		g.Mode = ModeWorld
		g.BottomMessage = "🏃 Vous avez fui le combat."
		g.Combat = nil
		g.ActiveEnemy = nil

	case systems.WavePhaseAllDone:
		g.BottomMessage = "Combat terminé !"
		if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace) {
			g.Mode = ModeWorld
			g.Combat = nil
			g.ActiveEnemy = nil
		}

	case systems.WavePhaseBetweenWave:
		if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace) {
			g.Combat.ContinueToNextWave(g.Player.Etage)
		}

	case systems.WavePhaseInCombat:
		cs := g.Combat.Current
		if cs == nil {
			return
		}
		if cs.Phase == systems.PhaseVictory || cs.Phase == systems.PhaseDefeat || cs.Phase == systems.PhaseFled {
			return
		}
		if cs.Phase != systems.PhasePlayerTurn {
			return
		}

		// Sub-menu navigation
		if cs.SubMenu != "" {
			var list []string
			groups := []inventoryGroup{}
			switch cs.SubMenu {
			case "spells":
				list = g.Player.Skills
			case "items":
				groups = aggregateInventory(g.Player.Inventory)
				list = make([]string, len(groups))
				for i, group := range groups {
					if item, ok := entities.ItemsDB[group.Key]; ok {
						list[i] = fmt.Sprintf("%s x%d", item.Name, group.Count)
					} else {
						list[i] = fmt.Sprintf("%s x%d", entities.FormatTitle(group.Key), group.Count)
					}
				}
			}
			if rl.IsKeyPressed(rl.KeyUp) && g.MenuIndex > 0 {
				g.MenuIndex--
			}
			if rl.IsKeyPressed(rl.KeyDown) && g.MenuIndex < len(list)-1 {
				g.MenuIndex++
			}
			if rl.IsKeyPressed(rl.KeyEnter) {
				switch cs.SubMenu {
				case "spells":
					cs.PlayerCastSpell(g.MenuIndex)
					if g.ActiveEnemy != nil {
						if cs.Enemy.IsDead() {
							g.ActiveEnemy.SetAnimationState("death")
						} else {
							g.ActiveEnemy.SetAnimationState("damaged")
						}
					}
					g.syncCombatEnemyState()
				case "items":
					if g.MenuIndex < len(groups) {
						cs.PlayerUseItem(groups[g.MenuIndex].FirstIndex)
					}
				}
				g.MenuIndex = 0
			}
			if rl.IsKeyPressed(rl.KeyEscape) || rl.IsKeyPressed(rl.KeyA) {
				cs.SubMenu = ""
				g.MenuIndex = 0
			}
			return
		}

		mousePos := rl.GetMousePosition()
		mouseX := int32(mousePos.X)
		mouseY := int32(mousePos.Y)
		hasSpells := len(g.Player.Skills) > 0
		if rl.IsMouseButtonPressed(rl.MouseLeftButton) {
			if cs.SubMenu == "" {
				buttons := getBattleActionRects(hasSpells)
				itemButtonIndex := 1
				fleeButtonIndex := 2
				if hasSpells {
					itemButtonIndex = 2
					fleeButtonIndex = 3
				}
				if mouseOverRect(buttons[0], mouseX, mouseY) {
					cs.PlayerAttack()
					if g.ActiveEnemy != nil {
						if cs.Enemy.IsDead() {
							g.ActiveEnemy.SetAnimationState("death")
						} else {
							g.ActiveEnemy.SetAnimationState("damaged")
						}
					}
					g.syncCombatEnemyState()
				} else if hasSpells && mouseOverRect(buttons[1], mouseX, mouseY) {
					cs.SubMenu = "spells"
					g.MenuIndex = 0
				} else if mouseOverRect(buttons[itemButtonIndex], mouseX, mouseY) {
					if len(g.Player.Inventory) > 0 {
						cs.SubMenu = "items"
						g.MenuIndex = 0
					} else {
						cs.AddLog("Inventaire vide.")
					}
				} else if mouseOverRect(buttons[fleeButtonIndex], mouseX, mouseY) {
					cs.PlayerFlee()
				}
			} else {
				if cs.SubMenu == "spells" {
					for i := range g.Player.Skills {
						rect := rl.Rectangle{X: 180, Y: 320 + float32(i)*42, Width: 328, Height: 36}
						if mouseOverRect(rect, mouseX, mouseY) {
							cs.PlayerCastSpell(i)
							if g.ActiveEnemy != nil {
								if cs.Enemy.IsDead() {
									g.ActiveEnemy.SetAnimationState("death")
								} else {
									g.ActiveEnemy.SetAnimationState("damaged")
								}
							}
								g.syncCombatEnemyState()
								cs.SubMenu = ""
								g.MenuIndex = 0
							break
						}
					}
				} else if cs.SubMenu == "items" {
					groups := aggregateInventory(g.Player.Inventory)
					for i := range groups {
						rect := rl.Rectangle{X: 180, Y: 320 + float32(i)*42, Width: 328, Height: 36}
						if mouseOverRect(rect, mouseX, mouseY) {
							cs.PlayerUseItem(groups[i].FirstIndex)
							cs.SubMenu = ""
							g.MenuIndex = 0
							break
						}
					}
				}
			}
		}

		if rl.IsKeyPressed(rl.KeyZ) {
			cs.PlayerAttack()
			if g.ActiveEnemy != nil {
				if cs.Enemy.IsDead() {
					g.ActiveEnemy.SetAnimationState("death")
				} else {
					g.ActiveEnemy.SetAnimationState("damaged")
				}
			}
			g.syncCombatEnemyState()
		}
		if rl.IsKeyPressed(rl.KeyR) {
			if len(g.Player.Inventory) > 0 {
				cs.SubMenu = "items"
				g.MenuIndex = 0
			} else {
				cs.AddLog("Inventaire vide.")
			}
		}
		if rl.IsKeyPressed(rl.KeyF) {
			cs.PlayerFlee()
		}
	}
}

func (g *Game) aliveEnemiesCount() int {
	count := 0
	for i := range g.Enemies {
		if !g.Enemies[i].IsDead {
			count++
		}
	}
	return count
}

func (g *Game) syncCombatEnemyState() {
	if g.ActiveEnemy == nil || g.Combat == nil || g.Combat.Current == nil {
		return
	}
	cs := g.Combat.Current
	g.ActiveEnemy.HP = cs.Enemy.HP
	g.ActiveEnemy.MaxHP = cs.Enemy.MaxHP
	if cs.Enemy.IsDead() {
		g.ActiveEnemy.IsDead = true
		if g.ActiveEnemy.AnimState != "death" {
			g.ActiveEnemy.SetAnimationState("death")
		}
		return
	}

	if cs.Enemy.LastAction != "" {
		switch cs.Enemy.LastAction {
		case "damaged":
			g.ActiveEnemy.SetAnimationState("damaged")
		case "fireball":
			g.ActiveEnemy.SetAnimationState("fireball")
		case "heal":
			g.ActiveEnemy.SetAnimationState("heal")
		case "sort":
			g.ActiveEnemy.SetAnimationState("sort")
		case "death":
			g.ActiveEnemy.SetAnimationState("death")
		}
		cs.Enemy.LastAction = ""
	}
}

func (g *Game) updatePause() {
	if rl.IsKeyPressed(rl.KeyP) {
		g.Mode = ModeWorld
	}
	if rl.IsKeyPressed(rl.KeyEscape) {
		rl.CloseWindow()
		os.Exit(0)
	}
}

func (g *Game) movePlayer(dx, dy float32) {
	if nx := g.Player.X + dx; !g.collides(nx, g.Player.Y) {
		g.Player.X = nx
	}
	if ny := g.Player.Y + dy; !g.collides(g.Player.X, ny) {
		g.Player.Y = ny
	}
}

func (g *Game) collides(px, py float32) bool {
	hw := g.Player.W / 2
	hh := g.Player.H / 2
	playerRect := rl.Rectangle{
		X:      px - hw,
		Y:      py - hh,
		Width:  g.Player.W,
		Height: g.Player.H,
	}

	for _, p := range [4]rl.Vector2{
		{X: px - hw, Y: py - hh}, {X: px + hw, Y: py - hh},
		{X: px - hw, Y: py + hh}, {X: px + hw, Y: py + hh},
	} {
		if g.isBlocked(int(p.X)/TileSize, int(p.Y)/TileSize) {
			return true
		}
	}

	for _, b := range g.CurrentMap.Buildings {
		if !b.Collides {
			continue
		}
		tex := g.getFirstplanTexture(b.AssetID)
		drawX, drawY := getBuildingDrawPosition(b, tex)
		w := float32(tex.Width)
		h := float32(tex.Height)
		if b.HitW > 0 {
			w = float32(b.HitW)
		}
		if b.HitH > 0 {
			h = float32(b.HitH)
		}
		obstacle := rl.Rectangle{
			X:      drawX,
			Y:      drawY,
			Width:  w,
			Height: h,
		}
		if rl.CheckCollisionRecs(playerRect, obstacle) {
			return true
		}
	}
	return false
}

func firstplanFileName(id int) string {
	switch id {
	case 72:
		return "72-coin_superieur_droit.png"
	case 74:
		return "74-coin_superieur_gauche.png"
	case 75:
		return "75-coin_inferieur_droit.png"
	case 76:
		return "76-coin_inferieur_gauche.png"
	case 77:
		return "77-muraille_superieure.png"
	case 78:
		return "78-muraille_cote_gauche_et_droit.png"
	case 79:
		return "79-muraille_inferieur.png"
	default:
		return itoa(id) + ".png"
	}
}

func secondplanFileName(id int) string {
	if id == secondplanRoutesTexID {
		return "80-routes.png"
	}
	return itoa(id) + ".png"
}

func (g *Game) getFirstplanTexture(id int) rl.Texture2D {
	if tex, ok := g.Firstplan[id]; ok {
		return tex
	}
	p := assetPath("map", "firstplan", firstplanFileName(id))
	img := rl.LoadImage(p)
	// Supprime le matte noir (y compris noirs "presque noirs")
	// laissé par certaines découpes de sprites.
	rl.ImageAlphaClear(img, rl.Black, 0.35)
	rl.ImageAlphaClear(img, rl.NewColor(15, 15, 15, 255), 0.25)
	rl.ImageAlphaClear(img, rl.NewColor(25, 20, 20, 255), 0.22)
	tex := rl.LoadTextureFromImage(img)
	rl.UnloadImage(img)
	g.Firstplan[id] = tex
	return tex
}

func (g *Game) getSecondplanTexture(id int) rl.Texture2D {
	if tex, ok := g.Secondplan[id]; ok {
		return tex
	}
	p := assetPath("map", "secondplan", secondplanFileName(id))
	tex := rl.LoadTexture(p)
	g.Secondplan[id] = tex
	return tex
}

func isHouseAsset(id int) bool {
	return id >= 1 && id <= 23
}

func isWallAsset(id int) bool {
	return id == 72 || id == 74 || id == 77 || id == 78 || id == 79
}

func houseVisualOffset(id int) (float32, float32) {
	// Ajustements pixel-perfect par sprite maison.
	switch id {
	case 19:
		return -3, 0
	case 20:
		return -2, 0
	case 21:
		return -1, 0
	case 22:
		return -3, 0
	case 23:
		return -3, 0
	default:
		return 0, 0
	}
}

func getBuildingDrawPosition(b Building, tex rl.Texture2D) (float32, float32) {
	x := float32(b.WorldX)
	y := float32(b.WorldY)

	// Les maisons sont alignées au bas-centre de la case terrain
	// pour rester bien centrées sur les dalles claires.
	if isHouseAsset(b.AssetID) {
		x -= float32(tex.Width-TileSize) / 2
		y -= float32(tex.Height - TileSize)
		ox, oy := houseVisualOffset(b.AssetID)
		x += ox
		y += oy
	} else if isWallAsset(b.AssetID) {
		x -= float32(tex.Width-TileSize) / 2
		y -= float32(tex.Height - TileSize)
	}
	return x, y
}

func (g *Game) updateContextHint() {
	ptx := int(g.Player.X) / TileSize
	pty := int(g.Player.Y) / TileSize
	for _, npc := range g.CurrentMap.NPCs {
		if dist(g.Player.X, g.Player.Y, npc.X, npc.Y) <= InteractDist {
			g.Interaction = "E - Parler à " + npc.Name + " (" + npc.Role + ")"
			return
		}
	}
	for _, w := range g.CurrentMap.Warps {
		if w.X == ptx && w.Y == pty {
			g.Interaction = "E - " + w.Label
			return
		}
	}
}

func (g *Game) tryInteractNPC() bool {
	for _, npc := range g.CurrentMap.NPCs {
		if dist(g.Player.X, g.Player.Y, npc.X, npc.Y) > InteractDist {
			continue
		}
		switch npc.Role {
		case "Marchand":
			if npc.Name == "Thésée" {
				g.SellIndex = 0
				g.Mode = ModeSell
				g.BottomMessage = npc.Name + " : Que voulez-vous vendre ?"
			} else {
				g.CurrentMerchantName = npc.Name
				g.ShopIndex = 0
				g.Mode = ModeShop
				g.BottomMessage = npc.Name + " : Que voulez-vous acheter ?"
			}
		case "Forgeron":
			g.ForgeIndex = 0
			g.Mode = ModeForge
			g.BottomMessage = npc.Name + " : Forge prête."
		default:
			if len(npc.Dialogues) > 0 {
				g.BottomMessage = npc.Dialogues[0]
			}
		}
		return true
	}
	return false
}

func (g *Game) tryWarp() bool {
	ptx := int(g.Player.X) / TileSize
	pty := int(g.Player.Y) / TileSize
	for _, w := range g.CurrentMap.Warps {
		if w.X != ptx || w.Y != pty {
			continue
		}
		target, ok := g.Maps[w.TargetMap]
		if !ok {
			g.BottomMessage = "Destination introuvable."
			return true
		}
		g.CurrentMap = target
		g.Player.X = float32(w.TargetX*TileSize + TileSize/2)
		g.Player.Y = float32(w.TargetY*TileSize + TileSize/2)
		g.Player.World = target.Name
		g.BottomMessage = "Arrivée : " + target.Name
		return true
	}
	return false
}

func (g *Game) centerCamera() {
	g.Camera.Target = rl.Vector2{X: g.Player.X, Y: g.Player.Y}
	g.Camera.Offset = rl.Vector2{X: ScreenWidth / 2, Y: ScreenHeight / 2}
}

// flashItemBorderRed fait clignoter la bordure d'un objet en rouge
func (g *Game) flashItemBorderRed(slot int) {
	g.FlashItemSlot = slot
	g.FlashTimer = 0
	g.FlashDuration = 0.12 // 120ms
	g.FlashCount = 0
	g.FlashMaxCount = 6 // 3 clignotements (rouge->normal)
}

// updateFlashAnimation met à jour l'animation de clignotement
func (g *Game) updateFlashAnimation(dt float32) {
	if g.FlashCount >= g.FlashMaxCount {
		return
	}

	g.FlashTimer += dt
	if g.FlashTimer >= g.FlashDuration {
		g.FlashTimer = 0
		g.FlashCount++
	}
}

// isFlashingRed retourne true si l'objet doit être affiché en rouge
func (g *Game) isFlashingRed(slot int) bool {
	if g.FlashCount >= g.FlashMaxCount || g.FlashItemSlot != slot {
		return false
	}
	// Clignote sur les paires (0, 2, 4...)
	return g.FlashCount%2 == 0
}

// SpawnEnemies génère des ennemis sur les tiles vertes et jaunes
func (g *Game) SpawnEnemies() {
	if g.CurrentMap == nil {
		return
	}

	// Parcourir la map pour trouver les tiles valides (vertes et jaunes)
	var validPositions []struct{ x, y int }

	for y := 0; y < g.CurrentMap.Height; y++ {
		for x := 0; x < g.CurrentMap.Width; x++ {
			tile := g.CurrentMap.Tiles[y][x]
			// Vérifier si c'est une tile verte (forêt) ou jaune (sable)
			if tile == TileGrass || tile == TileSand {
				// Éviter la zone centrale de la ville
				if x >= greekCityX1 && x <= greekCityX2 && y >= greekCityY1 && y <= greekCityY2 {
					continue
				}
				// Ajouter comme position potentielle
				validPositions = append(validPositions, struct{ x, y int }{x, y})
			}
		}
	}

	// Générer entre 3 et 8 ennemis aléatoirement
	enemyCount := 3 + g.Rng.Intn(6) // 3 à 8 ennemis

	for i := 0; i < enemyCount && len(validPositions) > 0; i++ {
		// Choisir une position aléatoire
		posIndex := g.Rng.Intn(len(validPositions))
		pos := validPositions[posIndex]

		// Créer un ennemi à cette position
		enemy := entities.NewNecromancer(
			float32(pos.x*TileSize+TileSize/2),
			float32(pos.y*TileSize+TileSize/2),
		)

		g.Enemies = append(g.Enemies, enemy)

		// Retirer cette position pour éviter les doublons
		validPositions = append(validPositions[:posIndex], validPositions[posIndex+1:]...)
	}
}

// SpawnInvasionEnemies spawns the current wave of necromancers randomly outside the city
func (g *Game) SpawnInvasionEnemies() {
	if g.CurrentMap == nil {
		return
	}

	// Parcourir la map pour trouver les tiles valides (vertes et jaunes)
	var validPositions []struct{ x, y int }

	for y := 0; y < g.CurrentMap.Height; y++ {
		for x := 0; x < g.CurrentMap.Width; x++ {
			tile := g.CurrentMap.Tiles[y][x]
			// Vérifier si c'est une tile verte (forêt) ou jaune (sable)
			if tile == TileGrass || tile == TileSand {
				// Éviter la zone centrale de la ville
				if x >= greekCityX1 && x <= greekCityX2 && y >= greekCityY1 && y <= greekCityY2 {
					continue
				}
				// Ajouter comme position potentielle
				validPositions = append(validPositions, struct{ x, y int }{x, y})
			}
		}
	}

	// Générer le nombre d'ennemis de la vague actuelle
	enemyCount := 5 + (g.InvasionWave-1)*2
	if enemyCount < 5 {
		enemyCount = 5
	}

	for i := 0; i < enemyCount && len(validPositions) > 0; i++ {
		// Choisir une position aléatoire
		posIndex := g.Rng.Intn(len(validPositions))
		pos := validPositions[posIndex]

		// Créer un ennemi à cette position
		enemy := entities.NewNecromancer(
			float32(pos.x*TileSize+TileSize/2),
			float32(pos.y*TileSize+TileSize/2),
		)

		g.Enemies = append(g.Enemies, enemy)

		// Retirer cette position pour éviter les doublons
		validPositions = append(validPositions[:posIndex], validPositions[posIndex+1:]...)
	}
}

// SpawnPlayerInCity place le joueur au centre de la ville
func (g *Game) SpawnPlayerInCity() {
	// Centre de la ville
	centerX := (greekCityX1 + greekCityX2) / 2
	centerY := (greekCityY1 + greekCityY2) / 2

	g.Player.X = float32(centerX*TileSize + TileSize/2)
	g.Player.Y = float32(centerY*TileSize + TileSize/2)
}

// UpdateEnemies met à jour les ennemis et vérifie les collisions
func (g *Game) UpdateEnemies(dt float32) {
	for i := range g.Enemies {
		enemy := &g.Enemies[i]
		if enemy.IsDead {
			continue
		}

		// Mettre à jour l'animation
		enemy.UpdateAnimation(dt)

		// Déplacer l'ennemi vers le joueur
		enemy.MoveTowardsPlayer(g.Player.X, g.Player.Y, dt)

		// Vérifier la collision avec le joueur
		if enemy.CheckPlayerCollision(g.Player.X, g.Player.Y, g.Player.W, g.Player.H) {
			// Transition vers le combat
			g.StartCombatWithEnemy(enemy)
			return
		}
	}
}

// StartCombatWithEnemy déclenche le combat avec un ennemi
func (g *Game) StartCombatWithEnemy(enemy *entities.Enemy) {
	// Utiliser le fond Greek Sanctuary pour le combat
	g.CombatBackground = g.GreekSanctuary
	g.ActiveEnemy = enemy
	g.ActiveEnemy.SetAnimationState("idle")

	// Démarrer le combat avec l'ennemi touché
	monster := enemy.ToMonster()
	g.Combat = systems.NewWaveEncounterWithMonster(&g.Player, monster, g.Rng)
	g.Mode = ModeBattle
	g.MenuIndex = 0

	// Retirer l'ennemi de la liste
	for i := range g.Enemies {
		if &g.Enemies[i] == enemy {
			g.Enemies = append(g.Enemies[:i], g.Enemies[i+1:]...)
			break
		}
	}
}

// StartWaveEncounter starts a new wave-based combat encounter.
func (g *Game) StartWaveEncounter() {
	g.Combat = systems.NewWaveEncounter(&g.Player, g.Player.Etage, g.Rng)
	g.Mode = ModeBattle
	g.MenuIndex = 0
}
