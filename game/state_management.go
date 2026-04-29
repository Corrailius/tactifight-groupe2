package game

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"tactifight/game/features/combat"
	"tactifight/game/features/crafting"
	"tactifight/game/features/inventory"
	"tactifight/game/features/merchant"
	"tactifight/game/model/enemy"
)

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
			g.BottomMessage = "Bienvenue dans Tactifight."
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
		msg := inventory.UseItemOutOfCombat(&g.Player, g.MenuIndex)
		g.BottomMessage = msg
		if g.MenuIndex >= len(g.Player.Inventory) && g.MenuIndex > 0 {
			g.MenuIndex--
		}
	}
}

func (g *Game) updateShop() {
	if rl.IsKeyPressed(rl.KeyQ) || rl.IsKeyPressed(rl.KeyEscape) {
		g.Mode = ModeWorld
		return
	}
	if rl.IsKeyPressed(rl.KeyUp) && g.ShopIndex > 0 {
		g.ShopIndex--
	}
	if rl.IsKeyPressed(rl.KeyDown) && g.ShopIndex < len(merchant.MerchantStock)-1 {
		g.ShopIndex++
	}
	if rl.IsKeyPressed(rl.KeyEnter) {
		g.BottomMessage = merchant.BuyItem(&g.Player, g.ShopIndex)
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
	if rl.IsKeyPressed(rl.KeyDown) && g.ForgeIndex < len(crafting.ForgeRecipes)-1 {
		g.ForgeIndex++
	}
	if rl.IsKeyPressed(rl.KeyEnter) {
		g.BottomMessage = crafting.CraftItem(&g.Player, g.ForgeIndex)
	}
	if rl.IsKeyPressed(rl.KeyOne) {
		g.BottomMessage = crafting.UpgradeWeapon(&g.Player)
	}
	if rl.IsKeyPressed(rl.KeyTwo) {
		g.BottomMessage = crafting.UpgradeArmor(&g.Player)
	}
	if rl.IsKeyPressed(rl.KeyThree) {
		g.BottomMessage = crafting.RepairAll(&g.Player)
	}
}

func (g *Game) updateBattle() {
	if g.Combat == nil {
		g.Mode = ModeWorld
		return
	}
	cs := g.Combat

	switch cs.Phase {
	case combat.PhaseVictory:
		if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace) {
			if cs.BrigiteNext {
				boss := enemy.NewBrigite()
				g.Combat = combat.NewCombat(&g.Player, boss, g.Rng)
			} else {
				g.Combat = nil
				g.Mode = ModeWorld
			}
		}
	case combat.PhaseDefeat:
		if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeySpace) {
			cs.OnDefeat()
			g.Combat = nil
			g.CurrentMap = g.Maps["Station Orbitale"]
			g.Player.World = g.CurrentMap.Name
			g.Player.X = float32(12*TileSize + TileSize/2)
			g.Player.Y = float32(9*TileSize + TileSize/2)
			g.Mode = ModeWorld
			g.BottomMessage = "Défaite. Retour à la station."
		}
	case combat.PhaseFled:
		g.Combat = nil
		g.Mode = ModeWorld
	case combat.PhasePlayerTurn:
		g.updateBattlePlayerTurn()
	}
}

func (g *Game) updateBattlePlayerTurn() {
	cs := g.Combat

	if cs.SubMenu == "spell" {
		if rl.IsKeyPressed(rl.KeyUp) && cs.SpellIndex > 0 {
			cs.SpellIndex--
		}
		if rl.IsKeyPressed(rl.KeyDown) && cs.SpellIndex < len(g.Player.Skills)-1 {
			cs.SpellIndex++
		}
		if rl.IsKeyPressed(rl.KeyEnter) {
			cs.PlayerCastSpell(cs.SpellIndex)
		}
		if rl.IsKeyPressed(rl.KeyEscape) {
			cs.SubMenu = ""
		}
		return
	}

	if cs.SubMenu == "item" {
		if rl.IsKeyPressed(rl.KeyUp) && cs.ItemIndex > 0 {
			cs.ItemIndex--
		}
		if rl.IsKeyPressed(rl.KeyDown) && cs.ItemIndex < len(g.Player.Inventory)-1 {
			cs.ItemIndex++
		}
		if rl.IsKeyPressed(rl.KeyEnter) {
			cs.PlayerUseItem(cs.ItemIndex)
		}
		if rl.IsKeyPressed(rl.KeyEscape) {
			cs.SubMenu = ""
		}
		return
	}

	if rl.IsKeyPressed(rl.KeyUp) && cs.ActionIndex > 0 {
		cs.ActionIndex--
	}
	if rl.IsKeyPressed(rl.KeyDown) && cs.ActionIndex < 3 {
		cs.ActionIndex++
	}
	if rl.IsKeyPressed(rl.KeyEnter) {
		switch cs.ActionIndex {
		case 0:
			cs.PlayerAttack()
		case 1:
			cs.SubMenu = "spell"
			cs.SpellIndex = 0
		case 2:
			cs.SubMenu = "item"
			cs.ItemIndex = 0
		case 3:
			cs.PlayerFlee()
		}
	}
}

func (g *Game) updatePause() {
	if rl.IsKeyPressed(rl.KeyEscape) || rl.IsKeyPressed(rl.KeyP) {
		g.Mode = ModeWorld
	}
}
