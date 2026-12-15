package live

import (
	"errors"
	"fmt"
	"slices"
)

// OS FATOS DA VEZ, um por decisão (decisão do dono): passar e voltar a vez, recomeçar o combate, e os passos que
// leem a ficha e mudam a sessão — o primeiro turno, o enjoado, a manutenção, o sangramento. O `applyTo` é o único
// lugar que muda o estado (ver os fatos do teste estendido).

// TurnMoved é o RESULTADO de mover a vez: onde ela parou, o turno de quem está nela, os perigos e as marcas de
// quem entrou. É resultado e não pedido: refazer a linha do tempo não roda a regra de passar a vez, e mudar a regra
// amanhã não reescreve as vezes que já passaram.
//
// HazardClocks vem inteiro quando há perigo aberto, e MarksOf diz de qual linha são as Marks — a de quem entrou,
// que pode ter ficado sem nenhuma.
type TurnMoved struct {
	Round        int           `json:"round"`
	TurnIndex    int           `json:"turnIndex"`
	TurnsTaken   int           `json:"turnsTaken"`
	DropsAttack  bool          `json:"dropsAttack,omitempty"`
	Scene        *Scene        `json:"scene,omitempty"`
	HazardClocks []HazardClock `json:"hazardClocks,omitempty"`
	MarksOf      string        `json:"marksOf,omitempty"`
	Marks        []QueueMark   `json:"marks,omitempty"`
}

func (m TurnMoved) applyTo(st *SessionRuntimeState) error {
	if m.TurnIndex >= len(st.Initiative) {
		return fmt.Errorf("a vez vai para a posição %d, e a fila tem %d linhas", m.TurnIndex, len(st.Initiative))
	}
	st.Round, st.TurnIndex, st.TurnsTaken = m.Round, m.TurnIndex, m.TurnsTaken
	if m.DropsAttack {
		st.PendingAttack = nil
	}
	st.Scene = nil
	if m.Scene != nil {
		scene := *m.Scene
		st.Scene = &scene
	}
	if len(m.HazardClocks) > 0 {
		st.HazardClocks = slices.Clone(m.HazardClocks)
	}
	if m.MarksOf == "" {
		return nil
	}
	at := FindEntryIndex(st, m.MarksOf)
	if at < 0 {
		return fmt.Errorf("as marcas contadas são da linha %q, que não está na fila", m.MarksOf)
	}
	queue := slices.Clone(st.Initiative)
	queue[at].Marks = m.Marks
	st.Initiative = queue
	return nil
}

// TurnPassed é a vez que passou.
type TurnPassed struct{ TurnMoved }

func (TurnPassed) FactKind() string { return "turn-passed" }

// TurnTakenBack é a vez que voltou: quem volta recebe o turno como o deixou.
type TurnTakenBack struct{ TurnMoved }

func (TurnTakenBack) FactKind() string { return "turn-taken-back" }

// PassTurn decide passar a vez, dando a volta no índice 0 e somando uma rodada; do pré-combate (turnIndex -1) ela
// põe o primeiro na vez sem somar rodada.
//
// SÓ A CENA DE AÇÃO tem vez a passar (p252): numa conversa na corte não há rodada, e "passar o turno" não quer
// dizer nada; fora dela, e com a fila vazia, a lista vem vazia. A guarda não é defensiva: ela é o que dá ao estado
// uma direção única — turno só existe dentro de cena —, e é dela que o `parseRuntimeBlob` tira o direito de
// deduzir a cena de um turno em curso.
//
// Fato: `TurnPassed`.
func PassTurn(st *SessionRuntimeState) ([]SessionFact, error) {
	if !st.CountsRounds() || len(st.Initiative) == 0 {
		return nil, nil
	}
	after := DetachedState(st)
	advanceTurn(after)
	return []SessionFact{TurnPassed{turnMovedTo(st, after, true)}}, nil
}

// TakeTurnBack decide voltar a vez; sem ninguém na vez, a lista vem vazia.
//
// Fato: `TurnTakenBack`.
func TakeTurnBack(st *SessionRuntimeState) ([]SessionFact, error) {
	if len(st.Initiative) == 0 || st.TurnIndex < 0 {
		return nil, nil
	}
	after := DetachedState(st)
	rewindTurn(after)
	return []SessionFact{TurnTakenBack{turnMovedTo(st, after, false)}}, nil
}

// turnMovedTo é o resultado que a regra de mover a vez deixou em `after`, rodada sobre uma cópia de `before`. As
// marcas só entram quando a regra as conta, que é ao passar a vez.
func turnMovedTo(before, after *SessionRuntimeState, countsMarks bool) TurnMoved {
	moved := TurnMoved{
		Round: after.Round, TurnIndex: after.TurnIndex, TurnsTaken: after.TurnsTaken,
		DropsAttack:  before.PendingAttack != nil && after.PendingAttack == nil,
		Scene:        after.Scene,
		HazardClocks: after.HazardClocks,
	}
	if countsMarks && after.TurnIndex >= 0 && after.TurnIndex < len(after.Initiative) {
		entry := after.Initiative[after.TurnIndex]
		moved.MarksOf, moved.Marks = entry.ID, entry.Marks
	}
	return moved
}

// CombatRestarted é o combate recomeçado: a fila, os turnos e a cena voltam ao começo.
type CombatRestarted struct{}

func (CombatRestarted) FactKind() string { return "combat-restarted" }

func (CombatRestarted) applyTo(st *SessionRuntimeState) error {
	*st = *EmptyRuntimeState()
	return nil
}

// RestartCombat decide recomeçar o combate. O que a proposta de ataque pendente pagou volta pela ficha, e é de quem
// chama.
//
// Fato: `CombatRestarted`.
func RestartCombat(*SessionRuntimeState) ([]SessionFact, error) {
	return []SessionFact{CombatRestarted{}}, nil
}

// FirstTurnBegun é o primeiro turno do personagem no combate: a linha passa a ter começado uma vez, e
// ExtraMovement é a ação de movimento a mais dos Reflexos de Combate (p129), que a ficha disse.
type FirstTurnBegun struct {
	EntryID       string `json:"entryId"`
	ExtraMovement bool   `json:"extraMovement"`
}

func (FirstTurnBegun) FactKind() string { return "first-turn-begun" }

func (f FirstTurnBegun) applyTo(st *SessionRuntimeState) error {
	return changedScene(st, "o primeiro turno", func(scene *Scene) error {
		if !slices.Contains(scene.TurnsBegun, f.EntryID) {
			scene.TurnsBegun = append(slices.Clone(scene.TurnsBegun), f.EntryID)
		}
		scene.ExtraMovementLeft = f.ExtraMovement
		return nil
	})
}

// BeginFirstTurn decide o primeiro turno de quem está na vez, com o movimento extra que a ficha disse. Quem não
// está no primeiro turno não tem o que decidir, e a lista vem vazia.
//
// Fato: `FirstTurnBegun`.
func BeginFirstTurn(st *SessionRuntimeState, extraMovement bool) ([]SessionFact, error) {
	entry := st.EntryOnTurn()
	if !st.CountsRounds() || entry == nil || !st.Scene.IsFirstTurn(entry.ID, st.Round) {
		return nil, nil
	}
	return []SessionFact{FirstTurnBegun{EntryID: entry.ID, ExtraMovement: extraMovement}}, nil
}

// OneActionTurnSet diz se quem está na vez tem uma ação só — o enjoado (p394), lido ao entrar na vez.
type OneActionTurnSet struct {
	OneActionOnly bool `json:"oneActionOnly"`
}

func (OneActionTurnSet) FactKind() string { return "one-action-turn-set" }

func (f OneActionTurnSet) applyTo(st *SessionRuntimeState) error {
	return changedScene(st, "o turno de uma ação", func(scene *Scene) error {
		scene.OneActionOnly = f.OneActionOnly
		return nil
	})
}

// SetOneActionTurn decide se o turno de quem entrou é de uma ação só; igual ao que já está, a lista vem vazia.
//
// Fato: `OneActionTurnSet`.
func SetOneActionTurn(st *SessionRuntimeState, oneActionOnly bool) ([]SessionFact, error) {
	if !st.InScene() || st.Scene.OneActionOnly == oneActionOnly {
		return nil, nil
	}
	return []SessionFact{OneActionTurnSet{OneActionOnly: oneActionOnly}}, nil
}

// UpkeepPaid é a manutenção que o início da vez cobrou (p227): o extrato na cena e, quando custou, os PV e PM da
// linha depois do gasto, já no limite dela.
type UpkeepPaid struct {
	EntryID   string     `json:"entryId"`
	Upkeep    TurnUpkeep `json:"upkeep"`
	HpCurrent *int64     `json:"hpCurrent,omitempty"`
	MpCurrent *int64     `json:"mpCurrent,omitempty"`
}

func (UpkeepPaid) FactKind() string { return "upkeep-paid" }

func (f UpkeepPaid) applyTo(st *SessionRuntimeState) error {
	at := FindEntryIndex(st, f.EntryID)
	if at < 0 {
		return fmt.Errorf("a manutenção é da linha %q, que não está na fila", f.EntryID)
	}
	if err := changedScene(st, "a manutenção", func(scene *Scene) error {
		upkeep := f.Upkeep
		scene.Upkeep = &upkeep
		return nil
	}); err != nil {
		return err
	}
	if f.HpCurrent == nil && f.MpCurrent == nil {
		return nil
	}
	queue := slices.Clone(st.Initiative)
	if f.HpCurrent != nil {
		queue[at].HpCurrent = PtrInt64(*f.HpCurrent)
	}
	if f.MpCurrent != nil {
		queue[at].MpCurrent = PtrInt64(*f.MpCurrent)
	}
	st.Initiative = queue
	return nil
}

// PayUpkeep decide o extrato da manutenção da linha e, quando ela custou, os PV e PM que a ficha devolveu depois
// do gasto, presos ao limite da linha (`hpFloor` é o piso dos PV dela).
//
// Fato: `UpkeepPaid`.
func PayUpkeep(st *SessionRuntimeState, entryID string, upkeep TurnUpkeep, hp, mp *int64, hpFloor int64) ([]SessionFact, error) {
	at := FindEntryIndex(st, entryID)
	if at < 0 {
		return nil, fmt.Errorf("a linha %q não está na fila", entryID)
	}
	if !st.InScene() {
		return nil, errors.New("a manutenção é cobrada ao entrar na vez, e não há cena aberta")
	}
	paid := UpkeepPaid{EntryID: entryID, Upkeep: upkeep}
	entry := st.Initiative[at]
	if hp != nil {
		paid.HpCurrent = PtrInt64(ClampVital(*hp, entry.HpMax, hpFloor))
	}
	if mp != nil {
		paid.MpCurrent = PtrInt64(ClampVital(*mp, entry.MpMax, 0))
	}
	return []SessionFact{paid}, nil
}

// BleedingCheckOpened é o teste de Constituição de quem entrou na vez sangrando (p236).
type BleedingCheckOpened struct {
	Check BleedingCheck `json:"check"`
}

func (BleedingCheckOpened) FactKind() string { return "bleeding-check-opened" }

func (f BleedingCheckOpened) applyTo(st *SessionRuntimeState) error {
	return changedScene(st, "o teste de sangramento", func(scene *Scene) error {
		check := f.Check
		scene.Bleeding = &check
		return nil
	})
}

// OpenBleedingCheck decide abrir o teste de sangramento de quem está na vez, que a ficha disse sangrar.
//
// Fato: `BleedingCheckOpened`.
func OpenBleedingCheck(st *SessionRuntimeState) ([]SessionFact, error) {
	entry := st.EntryOnTurn()
	if entry == nil || entry.CharacterID == nil {
		return nil, errors.New("o teste de sangramento é de um personagem na vez, e não há um")
	}
	return []SessionFact{BleedingCheckOpened{
		Check: BleedingCheck{EntryID: entry.ID, CharacterID: *entry.CharacterID, Label: entry.Label},
	}}, nil
}
