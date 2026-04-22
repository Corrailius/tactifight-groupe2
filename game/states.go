package game

// GameMode represents which screen is currently active.
type GameMode int

const (
	ModeMainMenu   GameMode = iota
	ModeClassSelect         // character creation / class picker
	ModeWorld               // top-down tile world exploration
	ModeInventory           // inventory overlay
	ModeShop                // merchant overlay
	ModeForge               // forge / crafting overlay
	ModeBattle              // turn-based combat screen
	ModePause               // pause menu
)
