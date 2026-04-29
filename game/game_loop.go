package game

import (
	"math/rand"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
	"tactifight/game/features/combat"
	"tactifight/game/model/player"
)

const (
	ScreenWidth  = 1280
	ScreenHeight = 720
	TileSize     = 32
	PlayerSpeed  = 180.0
	InteractDist = 42.0
)

type Game struct {
	Mode          GameMode
	Maps          map[string]*GameMap
	CurrentMap    *GameMap
	Player        player.Character
	Combat        *combat.CombatState
	Camera        rl.Camera2D
	Interaction   string
	BottomMessage string
	Rng           *rand.Rand
	MenuIndex     int
	ClassIndex    int
	ShopIndex     int
	ForgeIndex    int
}

func New() *Game {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	station := buildStationMap()
	desert := buildDesertMap()

	g := &Game{
		Mode: ModeMainMenu,
		Maps: map[string]*GameMap{
			station.Name: station,
			desert.Name:  desert,
		},
		CurrentMap:    station,
		BottomMessage: "Appuie sur Entrée pour commencer.",
		Rng:           rng,
	}
	g.Camera = rl.Camera2D{Zoom: 2.0}
	return g
}

func (g *Game) ResetPlayer(name, class string) {
	g.Player = player.NewCharacter(name, class)
	g.Player.X = float32(6*TileSize + TileSize/2)
	g.Player.Y = float32(9*TileSize + TileSize/2)
	g.Player.World = g.Maps["Station Orbitale"].Name
	g.CurrentMap = g.Maps["Station Orbitale"]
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
