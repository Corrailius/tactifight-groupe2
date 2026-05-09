package game

import (
	"math/rand"
	"os"
	"path/filepath"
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
	Combat              *systems.CombatState
	Camera              rl.Camera2D
	Interaction         string
	BottomMessage       string
	Rng                 *rand.Rand
	MenuIndex           int
	ClassIndex          int
	ShopIndex           int
	ForgeIndex          int
	ShowMap             bool
	CurrentMerchantName string

	TerrainTex     rl.Texture2D
	BuildingTex    rl.Texture2D
	Firstplan      map[int]rl.Texture2D
	Secondplan     map[int]rl.Texture2D
	BuildingFx     rl.Shader
	MenuBackground rl.Texture2D
}

func New() *Game {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	greek := buildGreekCityMap()

	g := &Game{
		Mode: ModeMainMenu,
		Maps: map[string]*GameMap{
			greek.Name: greek,
		},
		CurrentMap:    greek,
		BottomMessage: "Appuie sur Entrée pour commencer.",
		Rng:           rng,
	}
	g.Camera = rl.Camera2D{Zoom: 2.0}

	g.TerrainTex = rl.LoadTexture(assetPath("map", "secondplan", "terrain_32px.png"))
	g.BuildingTex = rl.LoadTexture(assetPath("map", "firstplan", "buildings_32px.png"))
	g.MenuBackground = rl.LoadTexture(assetPath("ui", "back-uimenu-maison.png"))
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
		g.updateBattle()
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
	}
}

func (g *Game) updateWorld(dt float32) {
	g.Interaction = ""

	if g.ShowMap {
		if rl.IsKeyPressed(rl.KeyComma) || rl.IsKeyPressed(rl.KeyEscape) {
			g.ShowMap = false
			g.BottomMessage = ""
		}
		return
	}

	if rl.IsKeyPressed(rl.KeyEscape) {
		g.Mode = ModePause
		return
	}
	if rl.IsKeyPressed(rl.KeyI) {
		g.Mode = ModeInventory
		return
	}
	if rl.IsKeyPressed(rl.KeyComma) {
		g.ShowMap = true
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
		oldTX := int(g.Player.X) / TileSize
		oldTY := int(g.Player.Y) / TileSize
		g.movePlayer(mx*PlayerSpeed*dt, my*PlayerSpeed*dt)
		newTX := int(g.Player.X) / TileSize
		newTY := int(g.Player.Y) / TileSize
		if oldTX != newTX || oldTY != newTY {
			// plus tard : danger/cristaux si tu veux
		}
	}

	if rl.IsKeyPressed(rl.KeyE) {
		if !g.tryInteractNPC() {
			if !g.tryWarp() {
				g.BottomMessage = "Rien à faire ici."
			}
		}
	}

	g.updateContextHint()
	g.centerCamera()
}

func (g *Game) updateInventory() {
	if rl.IsKeyPressed(rl.KeyI) || rl.IsKeyPressed(rl.KeyQ) || rl.IsKeyPressed(rl.KeyEscape) {
		g.Mode = ModeWorld
		return
	}
	if rl.IsKeyPressed(rl.KeyUp) && g.MenuIndex > 0 {
		g.MenuIndex--
	}
	if rl.IsKeyPressed(rl.KeyDown) && g.MenuIndex < len(g.Player.Inventory)-1 {
		g.MenuIndex++
	}
	if rl.IsKeyPressed(rl.KeyEnter) && len(g.Player.Inventory) > 0 {
		msg := systems.UseItemOutOfCombat(&g.Player, g.MenuIndex)
		g.BottomMessage = msg
		if g.MenuIndex >= len(g.Player.Inventory) && g.MenuIndex > 0 {
			g.MenuIndex--
		}
	}
}

func (g *Game) updateSell() {
	if rl.IsKeyPressed(rl.KeyQ) || rl.IsKeyPressed(rl.KeyEscape) {
		g.Mode = ModeWorld
		return
	}
	if rl.IsKeyPressed(rl.KeyUp) && g.MenuIndex > 0 {
		g.MenuIndex--
	}
	if rl.IsKeyPressed(rl.KeyDown) && g.MenuIndex < len(g.Player.Inventory)-1 {
		g.MenuIndex++
	}
	if rl.IsKeyPressed(rl.KeyEnter) && len(g.Player.Inventory) > 0 {
		g.BottomMessage = systems.SellItem(&g.Player, g.MenuIndex)
		if g.MenuIndex >= len(g.Player.Inventory) && g.MenuIndex > 0 {
			g.MenuIndex--
		}
	}
}

func (g *Game) updateShop() {
	stock := systems.GetMerchantStock(g.CurrentMerchantName)
	if rl.IsKeyPressed(rl.KeyQ) || rl.IsKeyPressed(rl.KeyEscape) {
		g.Mode = ModeWorld
		return
	}
	if rl.IsKeyPressed(rl.KeyUp) && g.ShopIndex > 0 {
		g.ShopIndex--
	}
	if rl.IsKeyPressed(rl.KeyDown) && g.ShopIndex < len(stock)-1 {
		g.ShopIndex++
	}
	if rl.IsKeyPressed(rl.KeyEnter) {
		g.BottomMessage = systems.BuyItem(&g.Player, g.ShopIndex, stock)
	}
}

func (g *Game) updateForge() {
	if rl.IsKeyPressed(rl.KeyQ) || rl.IsKeyPressed(rl.KeyEscape) {
		g.Mode = ModeWorld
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

func (g *Game) updateBattle() {
	if g.Combat == nil {
		g.Mode = ModeWorld
		return
	}
	// tu peux remettre ici ton ancien système de combat si tu veux
}

func (g *Game) updatePause() {
	if rl.IsKeyPressed(rl.KeyEscape) || rl.IsKeyPressed(rl.KeyP) {
		g.Mode = ModeWorld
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
				g.MenuIndex = 0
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
