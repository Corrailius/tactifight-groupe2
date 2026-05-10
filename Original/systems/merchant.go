package systems

import (
	"fmt"
	"tactifight/Original/entities"
)

type ShopEntry struct {
	ItemKey string
	Price   int
}

var EquipmentShopStock = []ShopEntry{
	{"épée dorée", 1000},
	{"épée corrompue", 1000},
	{"glaive du guerrier", 250},
	{"épée de feu", 1000},
	{"épée de foudre", 1000},
	{"dague empoisonée", 1000},
	{"armure d'argent", 250},
	{"armure dorée", 1000},
}

var ConsumablesShopStock = []ShopEntry{
	{"potion de mana", 30},
	{"potion de santé", 50},
	{"potion puissante", 100},
	{"potion de force", 100},
}

func GetMerchantStock(merchantName string) []ShopEntry {
	switch merchantName {
	case "Calliope":
		return ConsumablesShopStock
	case "Aristée":
		return EquipmentShopStock
	case "Thésée":
		return []ShopEntry{} // Thésée est un marchand de vente, pas d'achat
	default:
		return EquipmentShopStock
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
	// Prix fixes pour les potions
	switch itemKey {
	case "potion de mana":
		return 150
	case "potion de santé":
		return 150
	case "potion puissante":
		return 150
	case "potion de force":
		return 150
	}

	// Pour les équipements : 80% du prix d'achat
	buyPrice := getBuyPrice(itemKey)
	if buyPrice > 0 {
		return int(float64(buyPrice) * 0.8)
	}

	// Prix par défaut
	return 1
}

// Fonction helper pour obtenir le prix d'achat d'un équipement
func getBuyPrice(itemKey string) int {
	// Chercher dans les stocks des marchands
	for _, entry := range EquipmentShopStock {
		if entry.ItemKey == itemKey {
			return entry.Price
		}
	}
	for _, entry := range ConsumablesShopStock {
		if entry.ItemKey == itemKey {
			return entry.Price
		}
	}
	return 0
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

// TokenValue is how much gold one "jeton de combat" is worth when exchanged.
const TokenValue = 10

// ExchangeTokens converts all "jeton de combat" in the player's inventory
// into gold at TokenValue gold per token. Returns a status message.
func ExchangeTokens(c *entities.Character) string {
	count := 0
	for {
		if !c.RemoveFromInventory("jeton de combat") {
			break
		}
		count++
	}
	if count == 0 {
		return "Vous n'avez aucun jeton de combat."
	}
	earned := count * TokenValue
	c.Gold += earned
	return fmt.Sprintf("🪙 %d jeton(s) échangé(s) → +%d or (total : %d or)", count, earned, c.Gold)
}
