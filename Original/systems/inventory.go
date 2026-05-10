package systems

import (
	"fmt"
	"tactifight/Original/entities"
)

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

	case "gear":
		msg := c.Equip(name)
		return msg

	case "weapon":
		if w, ok := entities.WeaponDB[name]; ok {
			c.WeaponLevel += w.Attack
			c.RemoveFromInventory(name)
			return fmt.Sprintf("⚔️ %s équipée ! +%d ATK", item.Name, w.Attack)
		}

	case "armor":
		if a, ok := entities.ArmorDB[name]; ok {
			c.ArmorLevel += a.BonusDefense
			c.RemoveFromInventory(name)
			return fmt.Sprintf("🛡️ %s équipée ! +%d DEF", item.Name, a.BonusDefense)
		}

	case "devise":
		return "Une pièce ne se consomme pas ici. Utilise-la pour acheter des objets."
	}

	return "Cet objet ne peut pas être utilisé ici."
}
