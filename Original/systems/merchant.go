package systems

import (
	"fmt"
	"tactifight/Original/entities"
)

type ShopEntry struct {
	ItemKey string
	Price   int
}

var MerchantStockAristee = []ShopEntry{
	{"peau de chameau", 3},
	{"morceau de cuir", 7},
	{"poil de chameau", 1},
	{"circuit imprimé", 4},
	{"amélioration d'inventaire", 30},
}

var MerchantStockCalliope = []ShopEntry{
	{"potion de vie", 3},
	{"potion de poison", 6},
	{"potion de mana", 5},
}

var MerchantStockThesee = []ShopEntry{
	{"peau de chameau", 3},
	{"morceau de cuir", 7},
	{"poil de chameau", 1},
	{"circuit imprimé", 4},
	{"amélioration d'inventaire", 30},
}

// Pour compatibilité avec le code existant
var MerchantStock = MerchantStockAristee

func GetMerchantStock(merchantName string) []ShopEntry {
	switch merchantName {
	case "Aristée":
		return MerchantStockAristee
	case "Calliope":
		return MerchantStockCalliope
	case "Thésée":
		return MerchantStockThesee
	default:
		return MerchantStock
	}
}

func BuyItem(c *entities.Character, idx int, stock []ShopEntry) string {
	if idx < 0 || idx >= len(stock) {
		return "Choix invalide."
	}
	entry := stock[idx]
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

func GetSellPrice(itemKey string) int {
	// Cherche le prix d'achat du marchand pour calculer le prix de vente
	switch itemKey {
	case "potion de vie":
		return 2
	case "potion de poison":
		return 3
	case "potion de mana":
		return 2
	case "circuit imprimé":
		return 2
	case "peau de chameau":
		return 1
	case "morceau de cuir":
		return 3
	case "poil de chameau":
		return 1
	case "amélioration d'inventaire":
		return 15
	default:
		return 1
	}
}

func SellItem(c *entities.Character, idx int) string {
	if idx < 0 || idx >= len(c.Inventory) {
		return "Choix invalide."
	}
	itemKey := c.Inventory[idx]
	item, ok := entities.ItemsDB[itemKey]
	if !ok {
		return "Article inconnu."
	}
	price := GetSellPrice(itemKey)
	c.Gold += price
	c.RemoveFromInventory(itemKey)
	return fmt.Sprintf("Vendu : %s (+%d or). Or : %d", item.Name, price, c.Gold)
}
