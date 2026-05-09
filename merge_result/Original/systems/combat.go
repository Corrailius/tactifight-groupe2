package systems

import (
	"fmt"
	"math/rand"
	"tactifight/Original/entities"
)

type CombatPhase int

const (
	PhasePlayerTurn CombatPhase = iota
	PhaseEnemyTurn
	PhaseVictory
	PhaseDefeat
	PhaseFled
)

type CombatState struct {
	Player      *entities.Character
	Enemy       entities.Monster
	Phase       CombatPhase
	Turn        int
	Log         []string
	SubMenu     string
	ActionIndex int
	SpellIndex  int
	ItemIndex   int
	FleeChance  int
	BrigiteNext bool
	Rng         *rand.Rand
}

func NewCombat(c *entities.Character, mob entities.Monster, rng *rand.Rand) *CombatState {
	cs := &CombatState{
		Player:     c,
		Enemy:      mob,
		FleeChance: 55,
		Rng:        rng,
	}
	if c.Initiative >= mob.Initiative {
		cs.Phase = PhasePlayerTurn
		cs.addLog("⚡ " + c.Name + " agit en premier !")
	} else {
		cs.Phase = PhaseEnemyTurn
		cs.addLog("⚡ " + mob.Name + " agit en premier !")
	}
	cs.addLog("Un " + mob.Name + " surgit !")
	return cs
}

func (cs *CombatState) addLog(msg string) {
	cs.Log = append(cs.Log, msg)
	if len(cs.Log) > 8 {
		cs.Log = cs.Log[len(cs.Log)-8:]
	}
}

func (cs *CombatState) PlayerAttack() {
	baseDmg := cs.Player.WeaponLevel*4 + cs.Player.BonusAttack
	dmg := max(1, baseDmg+cs.Rng.Intn(6)-2-cs.Enemy.Defense/2)
	cs.Enemy.HP -= dmg
	if cs.Enemy.HP < 0 {
		cs.Enemy.HP = 0
	}
	cs.addLog(fmt.Sprintf("⚔️  %s inflige %d dégâts à %s.", cs.Player.Name, dmg, cs.Enemy.Name))
	cs.checkEnemyDead()
	if cs.Phase == PhasePlayerTurn {
		cs.endPlayerTurn()
	}
}

func (cs *CombatState) PlayerCastSpell(spellIndex int) {
	if spellIndex < 0 || spellIndex >= len(cs.Player.Skills) {
		cs.addLog("Sort invalide.")
		return
	}
	spell, ok := entities.SpellDB[cs.Player.Skills[spellIndex]]
	if !ok {
		cs.addLog("Sort inconnu.")
		return
	}
	if cs.Player.Mana < spell.Cost {
		cs.addLog(fmt.Sprintf("Pas assez de mana ! (%d/%d)", cs.Player.Mana, spell.Cost))
		return
	}
	cs.Player.Mana -= spell.Cost
	switch spell.Effect {
	case "damage":
		cs.Enemy.HP -= spell.Damage
		if cs.Enemy.HP < 0 {
			cs.Enemy.HP = 0
		}
		cs.addLog(fmt.Sprintf("🔥 %s → %d dégâts à %s !", spell.Name, spell.Damage, cs.Enemy.Name))
	case "heal":
		heal := -spell.Damage
		cs.Player.HP += heal
		if cs.Player.HP > cs.Player.MaxHP {
			cs.Player.HP = cs.Player.MaxHP
		}
		cs.addLog(fmt.Sprintf("✨ %s → +%d PV ! (%d/%d)", spell.Name, heal, cs.Player.HP, cs.Player.MaxHP))
	}
	cs.SubMenu = ""
	cs.checkEnemyDead()
	if cs.Phase == PhasePlayerTurn {
		cs.endPlayerTurn()
	}
}

func (cs *CombatState) PlayerUseItem(itemIndex int) {
	if itemIndex < 0 || itemIndex >= len(cs.Player.Inventory) {
		cs.addLog("Choix invalide.")
		return
	}
	name := cs.Player.Inventory[itemIndex]
	item, ok := entities.ItemsDB[name]
	if !ok {
		cs.addLog("Objet inconnu.")
		return
	}

	switch item.Type {
	case "heal":
		old := cs.Player.HP
		cs.Player.HP += item.Effect
		if cs.Player.HP > cs.Player.MaxHP {
			cs.Player.HP = cs.Player.MaxHP
		}
		cs.addLog(fmt.Sprintf("💊 +%d PV (%d/%d)", cs.Player.HP-old, cs.Player.HP, cs.Player.MaxHP))
		cs.Player.RemoveFromInventory(name)

	case "mana":
		old := cs.Player.Mana
		cs.Player.Mana += item.Effect
		if cs.Player.Mana > cs.Player.MaxMana {
			cs.Player.Mana = cs.Player.MaxMana
		}
		cs.addLog(fmt.Sprintf("🔮 +%d Mana (%d/%d)", cs.Player.Mana-old, cs.Player.Mana, cs.Player.MaxMana))
		cs.Player.RemoveFromInventory(name)

	case "poison":
		cs.Enemy.PoisonTurns = item.Effect
		cs.addLog(fmt.Sprintf("☠️ %s empoisonné (%d tours) !", cs.Enemy.Name, item.Effect))
		cs.Player.RemoveFromInventory(name)

	default:
		cs.addLog("Cet objet ne peut pas être utilisé en combat.")
		return
	}

	cs.SubMenu = ""
	cs.checkEnemyDead()
	if cs.Phase == PhasePlayerTurn {
		cs.endPlayerTurn()
	}
}

func (cs *CombatState) PlayerFlee() {
	if cs.Rng.Intn(100) < cs.FleeChance {
		cs.addLog("🏃 Fuite réussie !")
		cs.Phase = PhaseFled
	} else {
		cs.addLog("❌ Impossible de fuir !")
		cs.endPlayerTurn()
	}
}

func (cs *CombatState) endPlayerTurn() {
	if cs.Phase != PhasePlayerTurn {
		return
	}
	cs.Phase = PhaseEnemyTurn
	cs.Turn++

	if msg := cs.Player.ApplyPoison(); msg != "" {
		cs.addLog(msg)
	}
	if cs.Player.IsDead() {
		cs.Phase = PhaseDefeat
		cs.addLog(fmt.Sprintf("💀 %s est tombé au combat !", cs.Player.Name))
		return
	}

	msgs := entities.EnemyTurn(&cs.Enemy, cs.Player, cs.Turn, cs.Rng)
	for _, m := range msgs {
		cs.addLog(m)
	}

	if cs.Player.IsDead() {
		cs.Phase = PhaseDefeat
		cs.addLog(fmt.Sprintf("💀 %s est tombé au combat !", cs.Player.Name))
		return
	}
	cs.Phase = PhasePlayerTurn
}

func (cs *CombatState) checkEnemyDead() {
	if !cs.Enemy.IsDead() {
		return
	}
	cs.Phase = PhaseVictory

	msgs := cs.Player.GainXP(cs.Enemy.XPReward)
	cs.Player.Gold += cs.Enemy.GoldReward
	for _, m := range msgs {
		cs.addLog(m)
	}
	cs.addLog(fmt.Sprintf("🏆 Victoire ! +%d or +%d XP", cs.Enemy.GoldReward, cs.Enemy.XPReward))
	cs.Player.Etage++
	cs.addLog(fmt.Sprintf("Vous montez à l'étage %d.", cs.Player.Etage))

	if item := entities.LootDrop(&cs.Enemy); item != "" {
		if cs.Player.AddToInventory(item) {
			cs.addLog("🎁 Obtenu : " + item)
		}
	}
	if spell := entities.SpellDrop(&cs.Enemy); spell != "" {
		if !entities.ContainsStr(cs.Player.Skills, spell) {
			cs.Player.Skills = append(cs.Player.Skills, spell)
			cs.addLog("📖 Sort appris : " + spell)
		}
	}
	if cs.Enemy.Name == "Emmanuel Macronius IV" && cs.Rng.Intn(100) < 5 {
		cs.BrigiteNext = true
		cs.addLog("⚠️  Une présence terrifiante se matérialise...")
	}
}

func (cs *CombatState) OnDefeat() {
	cs.Player.Resurrect()
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
