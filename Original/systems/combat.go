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

// CombatState — single fight (one enemy), unchanged logic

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

// AddLog exposes addLog for use from outside the systems package.
func (cs *CombatState) AddLog(msg string) { cs.addLog(msg) }

func (cs *CombatState) addLog(msg string) {
	cs.Log = append(cs.Log, msg)
	if len(cs.Log) > 8 {
		cs.Log = cs.Log[len(cs.Log)-8:]
	}
}

func (cs *CombatState) PlayerAttack() {
	dmg := maxCombat(1, (cs.Player.WeaponLevel+cs.Player.WeaponBuffBonus)*4+cs.Rng.Intn(6)-2-cs.Enemy.Defense/2)
	cs.Enemy.HP -= dmg
	if cs.Enemy.HP < 0 {
		cs.Enemy.HP = 0
	}
	cs.Enemy.LastAction = "damaged"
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
		cs.Enemy.LastAction = "damaged"
		cs.addLog(fmt.Sprintf("🔥 %s → %d dégâts à %s !", spell.Name, spell.Damage, cs.Enemy.Name))
		if spell.Name == "Boule de feu" {
			cs.Enemy.FireballBurnTurns += 3
			cs.addLog(fmt.Sprintf("🔥 %s est brûlé pour %d tours !", cs.Enemy.Name, cs.Enemy.FireballBurnTurns))
		}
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

	case "strength", "weapon":
		cs.Player.WeaponBuffBonus += item.Effect
		cs.Player.BuffTurnsRemaining += 3
		cs.addLog(fmt.Sprintf("⚡ %s utilisé : +%d d'ATQ (%d cumulés)", item.Name, item.Effect, cs.Player.WeaponBuffBonus))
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
	if msg := cs.Player.ApplyFireballBurn(); msg != "" {
		cs.addLog(msg)
	}
	if cs.Enemy.FireballBurnTurns > 0 {
		burnDmg := 5
		cs.Enemy.HP -= burnDmg
		if cs.Enemy.HP < 0 {
			cs.Enemy.HP = 0
		}
		cs.Enemy.FireballBurnTurns--
		cs.addLog(fmt.Sprintf("🔥 %s subit %d dégâts de brûlure ! (%d tours restants)", cs.Enemy.Name, burnDmg, cs.Enemy.FireballBurnTurns))
		if cs.Enemy.IsDead() {
			cs.Enemy.LastAction = "death"
			cs.Phase = PhaseVictory
			cs.addLog(fmt.Sprintf("🏆 %s est réduit en cendres !", cs.Enemy.Name))
			cs.checkEnemyDead()
			return
		}
	}
	if cs.Player.BuffTurnsRemaining > 0 {
		cs.Player.BuffTurnsRemaining--
		if cs.Player.BuffTurnsRemaining == 0 {
			cs.Player.WeaponBuffBonus = 0
			cs.addLog("⚡ Le bonus de force de la potion se dissipe.")
		}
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
	cs.Enemy.LastAction = "death"
	cs.Phase = PhaseVictory

	msgs := cs.Player.GainXP(cs.Enemy.XPReward)
	cs.Player.Gold += cs.Enemy.GoldReward
	for _, m := range msgs {
		cs.addLog(m)
	}
	cs.addLog(fmt.Sprintf("🏆 Victoire ! +%d or +%d XP", cs.Enemy.GoldReward, cs.Enemy.XPReward))

	// 50% chance to earn a coin
	if rand.Intn(2) == 0 {
		if cs.Player.AddToInventory("coin") {
			cs.addLog("🪙 Vous avez reçu 1 coin !")
		} else {
			cs.addLog("⚠️ Vous aviez droit à 1 coin mais l'inventaire est plein !")
		}
	}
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

func maxCombat(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// ---------------------------------------------------------------------------
// WaveState — wraps a sequence of 1-5 single-enemy fights
// ---------------------------------------------------------------------------

// WavePhase describes what the encounter sequence is doing between waves.
type WavePhase int

const (
	WavePhaseInCombat    WavePhase = iota // a fight is active
	WavePhaseBetweenWave                  // wave cleared, awaiting player input to continue
	WavePhaseAllDone                      // all waves finished — combat fully over
	WavePhaseDefeat                       // player died mid-wave
	WavePhaseFled                         // player fled
)

// WaveState manages the full encounter (1-5 waves, one enemy per wave).
type WaveState struct {
	Player       *entities.Character
	Rng          *rand.Rand
	TotalWaves   int       // total number of waves rolled at start (1-5)
	WaveIndex    int       // 0-based index of current wave
	Phase        WavePhase // overall encounter phase
	Current      *CombatState
	Log          []string // persistent cross-wave log
	TokensEarned int      // jeton de combat tokens accumulated this encounter
}

// NewWaveEncounter creates a new wave encounter for the given character.
func NewWaveEncounter(c *entities.Character, floor int, rng *rand.Rand) *WaveState {
	total := 1 + rng.Intn(5) // 1 to 5 waves
	ws := &WaveState{
		Player:     c,
		Rng:        rng,
		TotalWaves: total,
		WaveIndex:  0,
		Phase:      WavePhaseInCombat,
	}
	ws.startWave(floor)
	return ws
}

func NewWaveEncounterWithMonster(c *entities.Character, mob entities.Monster, rng *rand.Rand) *WaveState {
	ws := &WaveState{
		Player:     c,
		Rng:        rng,
		TotalWaves: 1,
		WaveIndex:  0,
		Phase:      WavePhaseInCombat,
	}
	ws.Current = NewCombat(ws.Player, mob, ws.Rng)
	ws.pushLog(fmt.Sprintf("── Vague %d/%d : %s ──", ws.WaveIndex+1, ws.TotalWaves, mob.Name))
	return ws
}

func (ws *WaveState) startWave(floor int) {
	mob := entities.RandomMonster(floor, ws.Rng)
	ws.Current = NewCombat(ws.Player, mob, ws.Rng)
	ws.Phase = WavePhaseInCombat
	ws.pushLog(fmt.Sprintf("── Vague %d/%d : %s ──", ws.WaveIndex+1, ws.TotalWaves, mob.Name))
}

func (ws *WaveState) pushLog(msg string) {
	ws.Log = append(ws.Log, msg)
	if len(ws.Log) > 6 {
		ws.Log = ws.Log[len(ws.Log)-6:]
	}
}

// Tick must be called every frame; it propagates the inner combat phase
// into the outer wave phase when a fight ends.
func (ws *WaveState) Tick(floor int) {
	if ws.Phase != WavePhaseInCombat || ws.Current == nil {
		return
	}
	switch ws.Current.Phase {
	case PhaseVictory:
		// Give a token after every wave victory
		ws.TokensEarned++
		ws.pushLog(fmt.Sprintf("🪙 Jeton de combat obtenu ! (total : %d)", ws.TokensEarned))

		ws.WaveIndex++
		if ws.WaveIndex >= ws.TotalWaves {
			ws.awardTokens()
			ws.Phase = WavePhaseAllDone
			ws.pushLog(fmt.Sprintf("✅ Combat terminé ! (%d vague(s) survivées)", ws.TotalWaves))
		} else {
			ws.Phase = WavePhaseBetweenWave
			ws.pushLog(fmt.Sprintf("Appuyez sur [Entrée] pour la vague %d/%d…", ws.WaveIndex+1, ws.TotalWaves))
		}

	case PhaseDefeat:
		ws.awardTokens()
		ws.Phase = WavePhaseDefeat
		ws.Current.OnDefeat()

	case PhaseFled:
		ws.awardTokens()
		ws.Phase = WavePhaseFled
	}
}

// ContinueToNextWave starts the next wave after the player presses Enter.
func (ws *WaveState) ContinueToNextWave(floor int) {
	if ws.Phase != WavePhaseBetweenWave {
		return
	}
	ws.startWave(floor)
}

// awardTokens adds the earned tokens into the player's inventory (once).
func (ws *WaveState) awardTokens() {
	for i := 0; i < ws.TokensEarned; i++ {
		if !ws.Player.AddToInventory("jeton de combat") {
			ws.pushLog("⚠️ Inventaire plein — jeton perdu !")
		}
	}
	ws.TokensEarned = 0
}

// CombatLog returns the merged log for display.
func (ws *WaveState) CombatLog() []string {
	var lines []string
	if ws.Current != nil {
		lines = append(lines, ws.Current.Log...)
	}
	lines = append(lines, ws.Log...)
	if len(lines) > 10 {
		lines = lines[len(lines)-10:]
	}
	return lines
}
