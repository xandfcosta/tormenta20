package live

import (
	"encoding/json"
	"fmt"
)

// OS FATOS DA LINHA DO TEMPO DA SESSÃO (ver "fato" e "linha do tempo" no
// GLOSSARY.md).
//
// Um fato carrega o RESULTADO, e não o pedido: o id já sorteado, o rótulo já
// numerado. É isso que deixa refazer a linha do tempo sem sortear de novo e sem
// passar pela regra de hoje — que pode ter mudado desde o dia do fato.
//
// O `applyTo` é privado pela mesma razão do `InformedRoll`: só os fatos deste
// pacote sabem o que mudam no estado, e um tipo de fora não teria o que mudar.
//
// O QUE O `applyTo` FAZ É CONTRATO, como o formato. Um fato gravado ontem é
// refeito com o `applyTo` de hoje: mudar o que ele faz com o estado reescreve
// o passado de toda sessão. Comportamento novo ganha `kind` novo.

// SessionFact é um fato da linha do tempo de uma sessão.
type SessionFact interface {
	// FactKind é o nome com que o fato se grava no diário.
	FactKind() string
	applyTo(st *SessionRuntimeState) error
}

// AppliedTo aplica, em ordem, os fatos que uma regra decidiu: o estado só muda pelo `applyTo` deles. A recusa
// da regra volta sem mudar nada. É o aplicador de lista do gesto, da cópia em que ele decide e de quem testa.
//
//	err := live.AppliedTo(st)(live.MarkExtendedTest(st, "t", "", live.ExtendedSuccess))
func AppliedTo(st *SessionRuntimeState) func([]SessionFact, error) error {
	return func(facts []SessionFact, err error) error {
		if err != nil {
			return err
		}
		for _, fact := range facts {
			if err := fact.applyTo(st); err != nil {
				return err
			}
		}
		st.LeaveVitalsToTheSheets()
		return nil
	}
}

// SessionGenesis é o primeiro fato de toda linha do tempo de sessão: o estado
// inteiro que ela tinha quando o diário a alcançou pela primeira vez.
type SessionGenesis struct {
	State SessionRuntimeState `json:"state"`
}

func (SessionGenesis) FactKind() string { return "session-genesis" }

func (g SessionGenesis) applyTo(st *SessionRuntimeState) error {
	*st = *CloneState(&g.State)
	return nil
}

// SessionOpened é a sessão que acabou de abrir, gravada no comando que a abriu. No replay, é gênese: a mesa vazia.
type SessionOpened struct{}

func (SessionOpened) FactKind() string { return "session-opened" }

func (SessionOpened) applyTo(st *SessionRuntimeState) error {
	*st = *EmptyRuntimeState()
	return nil
}

// SessionPortrait é a sessão inteira, gravada no MEIO da linha do tempo para refazer não ler desde o começo.
type SessionPortrait struct {
	State SessionRuntimeState `json:"state"`
}

func (SessionPortrait) FactKind() string { return "session-portrait" }

func (p SessionPortrait) applyTo(st *SessionRuntimeState) error {
	*st = *DetachedState(&p.State)
	return nil
}

// WholeSessionFactKinds são os fatos que trazem a sessão inteira: refazer começa no último deles.
var WholeSessionFactKinds = []string{
	SessionGenesis{}.FactKind(), SessionOpened{}.FactKind(), SessionPortrait{}.FactKind(),
}

// EntryJoined é a linha que entrou na fila, com o id e o rótulo decididos.
type EntryJoined struct {
	Entry InitiativeEntry `json:"entry"`
}

func (EntryJoined) FactKind() string { return "entry-joined" }

// JoinQueue decide a entrada: recusa a fila cheia, numera o rótulo
// repetido e sorteia o id.
//
// Fato: `EntryJoined`.
func JoinQueue(st *SessionRuntimeState, input InitiativeEntry, newID func() string) ([]SessionFact, error) {
	if len(st.Initiative) >= InitiativeMaxEntries {
		return nil, fmt.Errorf("a fila está cheia: ela leva até %d combatentes", InitiativeMaxEntries)
	}
	input.Label = NumberedLabel(st, input.Label)
	input.ID = newID()
	return []SessionFact{EntryJoined{Entry: input}}, nil
}

// applyTo acrescenta, reordena e preserva quem está na vez.
func (f EntryJoined) applyTo(st *SessionRuntimeState) error {
	onTurn := turnEntryID(st)
	st.Initiative = append(st.Initiative, f.Entry)
	sortInitiative(st)
	restoreTurn(st, onTurn)
	return nil
}

// JoinQueueAsCharacter decide o que é pôr um personagem na fila: a entrada, ou —
// se ele já está nela — só a iniciativa nova, que é a rerrolagem.
//
// Fato: `EntryPatched` (a rerrolagem) ou `EntryJoined`.
func JoinQueueAsCharacter(st *SessionRuntimeState, input InitiativeEntry, newID func() string) ([]SessionFact, error) {
	if input.CharacterID != nil {
		for _, entry := range st.Initiative {
			if entry.CharacterID != nil && *entry.CharacterID == *input.CharacterID {
				initiative := input.Initiative
				return []SessionFact{EntryPatched{EntryID: entry.ID, Patch: EntryPatch{Initiative: &initiative}}}, nil
			}
		}
	}
	return JoinQueue(st, input, newID)
}

// PatchEntry decide o remendo parcial numa linha da fila. A linha tem de estar nela.
//
// Fato: `EntryPatched`.
func PatchEntry(st *SessionRuntimeState, entryID string, patch EntryPatch) ([]SessionFact, error) {
	if FindEntryIndex(st, entryID) < 0 {
		return nil, fmt.Errorf("o combatente %q não está na fila", entryID)
	}
	return []SessionFact{EntryPatched{EntryID: entryID, Patch: patch}}, nil
}

// TogglePoolEye decide esconder da mesa, ou voltar a mostrar, o PV (`hp`) ou o PM (`mp`) de uma linha.
//
// A ALTERNÂNCIA parte do que a MESA VÊ hoje, e não do ponteiro: cada poço tem um padrão próprio, e nulo NÃO quer dizer
// "visível" em todos. Invertendo o ponteiro, o PV do NPC — que já nasce escondido — receberia "esconder" sobre uma
// linha escondida, e o mestre clicaria no olho sem a tela mudar nada.
//
// Fato: `EntryPatched`.
func TogglePoolEye(st *SessionRuntimeState, entryID, pool string) ([]SessionFact, error) {
	at := FindEntryIndex(st, entryID)
	if at < 0 {
		return nil, fmt.Errorf("o combatente %q não está na fila", entryID)
	}
	entry := st.Initiative[at]
	switch pool {
	case "hp":
		hidden := TableSeesPool(entry.HpHidden, entry.Type == "character")
		return PatchEntry(st, entryID, EntryPatch{HpHidden: &hidden})
	case "mp":
		hidden := TableSeesPool(entry.MpHidden, false)
		return PatchEntry(st, entryID, EntryPatch{MpHidden: &hidden})
	}
	return nil, fmt.Errorf("pool %q não existe; a fila esconde 'hp' e 'mp'", pool)
}

// EntryPatched é o remendo parcial numa linha da fila.
type EntryPatched struct {
	EntryID string     `json:"entryId"`
	Patch   EntryPatch `json:"patch"`
}

func (EntryPatched) FactKind() string { return "entry-patched" }

// applyTo só reordena (preservando quem está na vez) quando a iniciativa muda.
func (f EntryPatched) applyTo(st *SessionRuntimeState) error {
	idx := FindEntryIndex(st, f.EntryID)
	if idx < 0 {
		return fmt.Errorf("Entry %s not found", f.EntryID)
	}
	e, patch := &st.Initiative[idx], f.Patch
	if patch.Label != nil {
		e.Label = *patch.Label
	}
	if patch.Type != nil {
		e.Type = *patch.Type
	}
	if patch.CharacterID != nil {
		e.CharacterID = patch.CharacterID
	}
	if patch.HpCurrent != nil {
		e.HpCurrent = patch.HpCurrent
	}
	if patch.HpMax != nil {
		e.HpMax = patch.HpMax
	}
	if patch.MpCurrent != nil {
		e.MpCurrent = patch.MpCurrent
	}
	if patch.MpMax != nil {
		e.MpMax = patch.MpMax
	}
	if patch.MpHidden != nil {
		e.MpHidden = patch.MpHidden
	}
	if patch.HpHidden != nil {
		e.HpHidden = patch.HpHidden
	}
	if patch.CreatureID != nil {
		e.CreatureID = patch.CreatureID
	}
	if patch.Conditions != nil {
		e.Conditions = *patch.Conditions
	}
	if patch.Initiative != nil {
		e.Initiative = *patch.Initiative
		onTurn := turnEntryID(st)
		sortInitiative(st)
		restoreTurn(st, onTurn)
	}
	return nil
}

// LeaveQueue decide a saída da linha da fila. A linha tem de estar nela.
//
// Fato: `EntryLeft`.
func LeaveQueue(st *SessionRuntimeState, entryID string) ([]SessionFact, error) {
	if FindEntryIndex(st, entryID) < 0 {
		return nil, fmt.Errorf("a linha %q não está na fila", entryID)
	}
	return []SessionFact{EntryLeft{EntryID: entryID}}, nil
}

// EntryLeft é a linha que saiu da fila.
type EntryLeft struct {
	EntryID string `json:"entryId"`
}

func (EntryLeft) FactKind() string { return "entry-left" }

// applyTo tira a linha e conserta o turnIndex: desloca para a esquerda quando
// sai alguém antes da vez, e vira a rodada quando quem estava na vez era o
// último.
func (f EntryLeft) applyTo(st *SessionRuntimeState) error {
	idx := FindEntryIndex(st, f.EntryID)
	if idx < 0 {
		return fmt.Errorf("Entry %s not found", f.EntryID)
	}
	st.Initiative = append(st.Initiative[:idx], st.Initiative[idx+1:]...)
	if len(st.Initiative) == 0 {
		st.TurnIndex = -1
		return nil
	}
	if idx < st.TurnIndex {
		st.TurnIndex--
	} else if idx == st.TurnIndex && st.TurnIndex >= len(st.Initiative) {
		st.TurnIndex = 0
		st.Round++
		tickHazardClocks(st, +1)
	}
	return nil
}

// sessionFactDecoders lê cada `kind` gravado de volta no tipo dele.
var sessionFactDecoders = map[string]func(payload []byte) (SessionFact, error){
	SessionGenesis{}.FactKind():  decodeSessionFact[SessionGenesis],
	SessionOpened{}.FactKind():   decodeSessionFact[SessionOpened],
	SessionPortrait{}.FactKind(): decodeSessionFact[SessionPortrait],
	EntryJoined{}.FactKind():     decodeSessionFact[EntryJoined],
	EntryPatched{}.FactKind():    decodeSessionFact[EntryPatched],
	EntryLeft{}.FactKind():       decodeSessionFact[EntryLeft],

	ExtendedTestOpened{}.FactKind(): decodeSessionFact[ExtendedTestOpened],
	ExtendedTestMarked{}.FactKind(): decodeSessionFact[ExtendedTestMarked],
	ExtendedMarkUndone{}.FactKind(): decodeSessionFact[ExtendedMarkUndone],
	ExtendedTestClosed{}.FactKind(): decodeSessionFact[ExtendedTestClosed],

	ComplexHazardOpened{}.FactKind(): decodeSessionFact[ComplexHazardOpened],
	HazardClockAdjusted{}.FactKind(): decodeSessionFact[HazardClockAdjusted],
	ComplexHazardClosed{}.FactKind(): decodeSessionFact[ComplexHazardClosed],

	EntryMarked{}.FactKind():   decodeSessionFact[EntryMarked],
	EntryUnmarked{}.FactKind(): decodeSessionFact[EntryUnmarked],

	SceneOpened{}.FactKind():       decodeSessionFact[SceneOpened],
	SceneClosed{}.FactKind():       decodeSessionFact[SceneClosed],
	UnarmedMissMarked{}.FactKind(): decodeSessionFact[UnarmedMissMarked],
	UntilHitCleared{}.FactKind():   decodeSessionFact[UntilHitCleared],
	ManaStolenMarked{}.FactKind():  decodeSessionFact[ManaStolenMarked],
	BannerFolded{}.FactKind():      decodeSessionFact[BannerFolded],

	TurnPassed{}.FactKind():          decodeSessionFact[TurnPassed],
	TurnTakenBack{}.FactKind():       decodeSessionFact[TurnTakenBack],
	CombatRestarted{}.FactKind():     decodeSessionFact[CombatRestarted],
	FirstTurnBegun{}.FactKind():      decodeSessionFact[FirstTurnBegun],
	OneActionTurnSet{}.FactKind():    decodeSessionFact[OneActionTurnSet],
	UpkeepPaid{}.FactKind():          decodeSessionFact[UpkeepPaid],
	BleedingCheckOpened{}.FactKind(): decodeSessionFact[BleedingCheckOpened],

	BleedingCheckRolled{}.FactKind():  decodeSessionFact[BleedingCheckRolled],
	BleedingDamageRolled{}.FactKind(): decodeSessionFact[BleedingDamageRolled],
	EntryVitalsSet{}.FactKind():       decodeSessionFact[EntryVitalsSet],

	AttackProposed{}.FactKind():        decodeSessionFact[AttackProposed],
	ExtraStrikeTaken{}.FactKind():      decodeSessionFact[ExtraStrikeTaken],
	FollowUpTaken{}.FactKind():         decodeSessionFact[FollowUpTaken],
	AttackPaidFor{}.FactKind():         decodeSessionFact[AttackPaidFor],
	AttackRerolled{}.FactKind():        decodeSessionFact[AttackRerolled],
	AttackCancelled{}.FactKind():       decodeSessionFact[AttackCancelled],
	ExtraStrikeGivenBack{}.FactKind():  decodeSessionFact[ExtraStrikeGivenBack],
	OncePerRoundGivenBack{}.FactKind(): decodeSessionFact[OncePerRoundGivenBack],
	SkillTestRolled{}.FactKind():       decodeSessionFact[SkillTestRolled],
	BlastFired{}.FactKind():            decodeSessionFact[BlastFired],
	SpellCastRolled{}.FactKind():       decodeSessionFact[SpellCastRolled],
	HazardRolled{}.FactKind():          decodeSessionFact[HazardRolled],
	AttackRuled{}.FactKind():           decodeSessionFact[AttackRuled],
	ManeuverRuled{}.FactKind():         decodeSessionFact[ManeuverRuled],
	DamageLineChosen{}.FactKind():      decodeSessionFact[DamageLineChosen],
	AttackDamageRolled{}.FactKind():    decodeSessionFact[AttackDamageRolled],
	AttackDamageRerolled{}.FactKind():  decodeSessionFact[AttackDamageRerolled],
	AttackDoseSpent{}.FactKind():       decodeSessionFact[AttackDoseSpent],
	AttackCleared{}.FactKind():         decodeSessionFact[AttackCleared],
	ExtraStrikeOpened{}.FactKind():     decodeSessionFact[ExtraStrikeOpened],
	FollowUpOpened{}.FactKind():        decodeSessionFact[FollowUpOpened],

	TurnActionsSpent{}.FactKind():   decodeSessionFact[TurnActionsSpent],
	OncePerRoundUsed{}.FactKind():   decodeSessionFact[OncePerRoundUsed],
	TargetAimed{}.FactKind():        decodeSessionFact[TargetAimed],
	ExtraMovementGiven{}.FactKind(): decodeSessionFact[ExtraMovementGiven],
}

func decodeSessionFact[F SessionFact](payload []byte) (SessionFact, error) {
	var fact F
	if err := json.Unmarshal(payload, &fact); err != nil {
		return nil, err
	}
	return fact, nil
}

// DecodeSessionFact lê um fato gravado.
//
//	fact, err := live.DecodeSessionFact("entry-left", []byte(`{"entryId":"a"}`))
func DecodeSessionFact(kind string, payload []byte) (SessionFact, error) {
	decode, known := sessionFactDecoders[kind]
	if !known {
		return nil, fmt.Errorf("o diário tem um fato de sessão de kind %q, que esta versão não conhece", kind)
	}
	fact, err := decode(payload)
	if err != nil {
		return nil, fmt.Errorf("ler o fato %s (%s): %w", kind, payload, err)
	}
	return fact, nil
}

// ReplaySession refaz a sessão a partir da linha do tempo dela, que começa
// sempre na gênese.
func ReplaySession(timeline []SessionFact) (*SessionRuntimeState, error) {
	if len(timeline) == 0 {
		return nil, fmt.Errorf("a linha do tempo está vazia: ela começa na gênese")
	}
	if _, genesis := timeline[0].(SessionGenesis); !genesis {
		return nil, fmt.Errorf("a linha do tempo começa em %s, e tem de começar na gênese (%s)",
			timeline[0].FactKind(), SessionGenesis{}.FactKind())
	}
	st := EmptyRuntimeState()
	for position, fact := range timeline {
		if err := fact.applyTo(st); err != nil {
			return nil, fmt.Errorf("refazer o fato %d (%s): %w", position+1, fact.FactKind(), err)
		}
	}
	st.LeaveVitalsToTheSheets()
	return st, nil
}
