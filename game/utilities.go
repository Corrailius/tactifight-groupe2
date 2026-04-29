package game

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
)

type TileType int

const (
	TileVoid    TileType = iota
	TileSand
	TileMetal
	TileWall
	TileEnergy
	TileCrystal
	TileDanger
	TilePad
	TileRoad
)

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
	Color     interface{} // rl.Color — avoid import cycle; cast in callers
	Dialogues []string
}

type GameMap struct {
	Name        string
	Width       int
	Height      int
	Tiles       [][]TileType
	Warps       []Warp
	NPCs        []NPC
	DangerZones map[[2]int]bool
}
