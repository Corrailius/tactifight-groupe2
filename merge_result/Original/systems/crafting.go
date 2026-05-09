package systems

import (
	"fmt"
	"strings"
	"tactifight/Original/entities"
)

type ForgeRecipe struct {
	ResultKey string
	Materials []string
	GoldCost  int
}

var ForgeRecipes = []ForgeRecipe{
	{
		ResultKey: "chapeau de rebelle",
		Materials: []string{"poil de chameau", "morceau de cuir"},
		GoldCost:  10,
	},
	{
		ResultKey: "tunique de rebelle",
		Materials: []string{"peau de chameau", "peau de chameau", "circuit imprimé"},
		GoldCost:  10,
	},
	{
		ResultKey: "bottes de rebelle",
		Materials: []string{"peau de chameau", "morceau de cuir"},
		GoldCost:  10,
	},
	{
		ResultKey: "potion de poison cosmique",
		Materials: []string{"potion de poison", "bave de chameau mutant"},
		GoldCost:  15,
	},

	// ── Armures berserker (tier 2 : ATK, défense sacrifiée) ─────────────────
	{
		ResultKey: "plastron berserker",
		Materials: []string{"peau de chameau", "circuit imprimé", "circuit imprimé"},
		GoldCost:  25,
	},
	{
		ResultKey: "casque berserker",
		Materials: []string{"morceau de cuir", "circuit imprimé"},
		GoldCost:  20,
	},

	// ── Armures de l'archimage (tier 2 : mana, pas de défense) ──────────────
	{
		ResultKey: "robe de l'archimage",
		Materials: []string{"peau de chameau", "poil de chameau", "poil de chameau"},
		GoldCost:  25,
	},
	{
		ResultKey: "capuche de l'archimage",
		Materials: []string{"poil de chameau", "poil de chameau"},
		GoldCost:  15,
	},

	// ── Armure du paladin cosmique (tier 3 : tout en un) ────────────────────
	{
		ResultKey: "armure du paladin cosmique",
		Materials: []string{"peau de chameau", "peau de chameau", "circuit imprimé", "bave de chameau mutant"},
		GoldCost:  60,
	},
}

func CraftItem(c *entities.Character, idx int) string {
	if idx < 0 || idx >= len(ForgeRecipes) {
		return "Choix invalide."
	}
	recipe := ForgeRecipes[idx]
	result, ok := entities.ItemsDB[recipe.ResultKey]
	if !ok {
		return "Recette inconnue."
	}
	if c.Gold < recipe.GoldCost {
		return fmt.Sprintf("Pas assez d'or ! (il faut %d or)", recipe.GoldCost)
	}

	available := make([]string, len(c.Inventory))
	copy(available, c.Inventory)
	for _, mat := range recipe.Materials {
		found := false
		for i, inv := range available {
			if strings.EqualFold(inv, mat) {
				available[i] = "__used__"
				found = true
				break
			}
		}
		if !found {
			return fmt.Sprintf("Matériau manquant : %s", mat)
		}
	}

	if len(c.Inventory) >= c.InventoryCapacity {
		return "Inventaire plein !"
	}

	for _, mat := range recipe.Materials {
		c.RemoveFromInventory(mat)
	}
	c.Gold -= recipe.GoldCost
	c.AddToInventory(recipe.ResultKey)
	return fmt.Sprintf("⚒️  Fabriqué : %s (-%d or).", result.Name, recipe.GoldCost)
}

func UpgradeWeapon(c *entities.Character) string {
	if c.Gold < 35 || c.Cristaux < 2 {
		return "Il faut 35 or et 2 cristaux."
	}
	c.Gold -= 35
	c.Cristaux -= 2
	c.WeaponLevel++
	return fmt.Sprintf("⚔️  Arme améliorée ! Niveau %d (+4 ATK).", c.WeaponLevel)
}

func UpgradeArmor(c *entities.Character) string {
	if c.Gold < 35 || c.Minerais < 2 {
		return "Il faut 35 or et 2 minerais."
	}
	c.Gold -= 35
	c.Minerais -= 2
	c.ArmorLevel++
	c.RecalcStats() // ArmorLevel contributes +1 DEF per level
	return fmt.Sprintf("🛡️  Armure améliorée ! Niveau %d (+1 DEF permanent). Défense totale : %d", c.ArmorLevel, c.Defense)
}

func RepairAll(c *entities.Character) string {
	if c.Gold < 20 {
		return "Pas assez d'or (20 or requis)."
	}
	c.Gold -= 20
	c.HP = c.MaxHP
	return "🔧 Systèmes réparés. PV au maximum !"
}
