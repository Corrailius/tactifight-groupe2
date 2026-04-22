package systems

import (
	"fmt"
	"tactifight/entities"
)

// UseItemOutOfCombat applies an item from the character's inventory (hub / inventory screen).
// Returns a log message. Items that are only usable in combat return an error message.
func UseItemOutOfCombat(c *entities.Character, idx int) string {
	if idx < 0 || idx >= len(c.Inventory) {
		return "Choix invalide."
	}
	name := c.Inventory[idx]
	item, ok := entities.ItemsDB[name]
	if !ok {
		return "Objet inconnu."
	}

	switch item.Type {
	case "heal":
		old := c.HP
		c.HP += item.Effect
		if c.HP > c.MaxHP {
			c.HP = c.MaxHP
		}
		c.RemoveFromInventory(name)
		return fmt.Sprintf("💊 %s utilisé : +%d PV (%d/%d)", item.Name, c.HP-old, c.HP, c.MaxHP)

	case "mana":
		old := c.Mana
		c.Mana += item.Effect
		if c.Mana > c.MaxMana {
			c.Mana = c.MaxMana
		}
		c.RemoveFromInventory(name)
		return fmt.Sprintf("🔮 %s utilisé : +%d Mana (%d/%d)", item.Name, c.Mana-old, c.Mana, c.MaxMana)

	case "poison":
		return "La potion de poison ne peut être utilisée qu'en combat !"

	case "gear":
		msg := c.Equip(name) // Equip handles removal from inventory
		return msg

	case "equip":
		if item.Name == "Sceptre-Laser Doré" {
			c.WeaponLevel += item.Effect
			c.RemoveFromInventory(name)
			return fmt.Sprintf("⚔️ +%d ATK permanent (Sceptre-Laser Doré) !", item.Effect)
		}

	case "artefact":
		if item.Name == "Trône Gravitationnel" {
			c.MaxHP += item.Effect
			c.HP += item.Effect
			if c.HP > c.MaxHP {
				c.HP = c.MaxHP
			}
			c.RemoveFromInventory(name)
			return fmt.Sprintf("👑 PV max +%d (Trône Gravitationnel) !", item.Effect)
		}

	case "spell":
		spell := "Explosion de sable cosmique"
		if !entities.ContainsStr(c.Skills, spell) {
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
