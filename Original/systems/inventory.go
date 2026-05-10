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
		// Vérifier si les PV sont déjà au maximum
		if c.HP >= c.MaxHP {
			return fmt.Sprintf("💊 %s ne peut pas être consommée : PV au maximum", item.Name)
		}
		old := c.HP
		c.HP += item.Effect
		if c.HP > c.MaxHP {
			c.HP = c.MaxHP
		}
		c.RemoveFromInventory(name)
		return fmt.Sprintf("💊 %s utilisé : +%d PV (%d/%d)", item.Name, c.HP-old, c.HP, c.MaxHP)

	case "mana":
		// Vérifier si le mana est déjà au maximum
		if c.Mana >= c.MaxMana {
			return fmt.Sprintf("🔮 %s ne peut pas être consommée : Mana au maximum", item.Name)
		}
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
		// Vérifier si c'est une potion de force (effet faible comme les potions)
		if item.Effect <= 3 {
			c.WeaponBuffBonus += item.Effect
			c.BuffTurnsRemaining += 3
			c.RemoveFromInventory(name)
			return fmt.Sprintf("⚡ %s utilisé : +%d d'ATQ (%d cumulés)", item.Name, item.Effect, c.WeaponBuffBonus)
		} else {
			// C'est une arme normale
			msg := c.Equip(name)
			return msg
		}

	case "armor":
		msg := c.Equip(name)
		return msg

	case "devise":
		return "Une pièce ne se consomme pas ici. Utilise-la pour acheter des objets."
	}

	return "Cet objet ne peut pas être utilisé ici."
}
