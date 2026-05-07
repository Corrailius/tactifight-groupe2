package systems

import (
	"fmt"
	"tactifight/Original/entities"
)

type ShopEntry struct {
	ItemKey string
	Price   int
}

var MerchantStock = []ShopEntry{
	{"potion de vie", 3},
	{"potion de poison", 6},
	{"potion de mana", 5},
	{"circuit imprimé", 4},
	{"peau de chameau", 3},
	{"morceau de cuir", 7},
	{"poil de chameau", 1},
	{"amélioration d'inventaire", 30},
}

func BuyItem(c *entities.Character, idx int) string {
	if idx < 0 || idx >= len(MerchantStock) {
		return "Choix invalide."
	}
	entry := MerchantStock[idx]
	item, ok := entities.ItemsDB[entry.ItemKey]
	if !ok {
		return "Article inconnu."
	}
	if c.Gold < entry.Price {
		return fmt.Sprintf("Pas assez d'or ! (%s coûte %d or, manque %d)", item.Name, entry.Price, entry.Price-c.Gold)
	}
	if entry.ItemKey == "amélioration d'inventaire" {
		c.Gold -= entry.Price
		return fmt.Sprintf("Acheté : %s (-%d or) → %s", item.Name, entry.Price, c.UpgradeInventorySlot())
	}
	if len(c.Inventory) >= c.InventoryCapacity {
		return fmt.Sprintf("Inventaire plein ! (max %d)", c.InventoryCapacity)
	}
	c.Gold -= entry.Price
	c.AddToInventory(entry.ItemKey)
	return fmt.Sprintf("Acheté : %s (-%d or). Or : %d", item.Name, entry.Price, c.Gold)
}
