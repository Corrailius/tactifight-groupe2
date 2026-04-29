package inventory

import (
	"fmt"
	"tactifight/game/model/item"
	"tactifight/game/model/player"
)

func UseItemOutOfCombat(c *player.Character, idx int) string {
	if idx < 0 || idx >= len(c.Inventory) {
		return "Choix invalide."
	}
	name := c.Inventory[idx]
	itm, ok := item.ItemsDB[name]
	if !ok {
		return "Objet inconnu."
	}

	switch itm.Type {
	case "heal":
		old := c.HP
		c.HP += itm.Effect
		if c.HP > c.MaxHP {
			c.HP = c.MaxHP
		}
		c.RemoveFromInventory(name)
		return fmt.Sprintf("💊 %s utilisé : +%d PV (%d/%d)", itm.Name, c.HP-old, c.HP, c.MaxHP)

	case "mana":
		old := c.Mana
		c.Mana += itm.Effect
		if c.Mana > c.MaxMana {
			c.Mana = c.MaxMana
		}
		c.RemoveFromInventory(name)
		return fmt.Sprintf("🔮 %s utilisé : +%d Mana (%d/%d)", itm.Name, c.Mana-old, c.Mana, c.MaxMana)

	case "poison":
		return "La potion de poison ne peut être utilisée qu'en combat !"

	case "gear":
		return c.Equip(name)

	case "equip":
		if itm.Name == "Sceptre-Laser Doré" {
			c.WeaponLevel += itm.Effect
			c.RemoveFromInventory(name)
			return fmt.Sprintf("⚔️ +%d ATK permanent (Sceptre-Laser Doré) !", itm.Effect)
		}

	case "artefact":
		if itm.Name == "Trône Gravitationnel" {
			c.MaxHP += itm.Effect
			c.HP += itm.Effect
			if c.HP > c.MaxHP {
				c.HP = c.MaxHP
			}
			c.RemoveFromInventory(name)
			return fmt.Sprintf("👑 PV max +%d (Trône Gravitationnel) !", itm.Effect)
		}

	case "spell":
		spell := "Explosion de sable cosmique"
		if !player.ContainsStr(c.Skills, spell) {
			c.Skills = append(c.Skills, spell)
			c.RemoveFromInventory(name)
			return "📖 Sort appris : Explosion de sable cosmique !"
		}
		return "Vous connaissez déjà ce sort."

	case "inventory_upgrade":
		msg := c.UpgradeInventorySlot()
		c.RemoveFromInventory(name)
		return msg
	}

	return "Cet objet ne peut pas être utilisé ici."
}
