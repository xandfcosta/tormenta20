package live

import "slices"

// A VEZ PASSANDO, para a frente e para trás.

// advanceTurn é a MECÂNICA de passar a vez, e não a regra pública: a regra é o `PassTurn`, que a roda numa cópia
// e devolve o resultado como fato. Ela supõe a cena de ação e a fila com gente, que o `PassTurn` confere.
func advanceTurn(st *SessionRuntimeState) {
	dropTheSettledAttack(st)
	if st.TurnIndex < 0 {
		st.TurnIndex = 0
		if st.Round < 1 {
			st.Round = 1
		}
		st.TurnsTaken++
		countTheMarksOfTheTurn(st)
		return
	}
	leavesTheTurnBehind(st)
	st.TurnIndex++
	st.TurnsTaken++
	if st.TurnIndex >= len(st.Initiative) {
		st.TurnIndex = 0
		st.Round++
		tickHazardClocks(st, +1)
	}
	RefreshTurn(st)
	countTheMarksOfTheTurn(st)
}

// dropTheSettledAttack tira da mesa o ataque ENCERRADO (`Settled`): o erro do golpe e a
// manobra decidida. Ele fica para o jogador ler a decisão, e a vez mudando é o fim dessa
// leitura. O ataque ainda sem decisão fica: o mestre não falou, e mudar a vez não é falar.
func dropTheSettledAttack(st *SessionRuntimeState) {
	if st.PendingAttack != nil && st.PendingAttack.Settled() {
		st.PendingAttack = nil
	}
}

// rewindTurn é a mecânica de desfazer um "Próximo turno", que o `TakeTurnBack` roda numa cópia. Cruzar a virada de volta devolve a
// rodada; desfazer o primeiro turno devolve ao pré-combate (turnIndex -1) sem
// zerar a rodada, porque a rodada 1 JÁ começou e voltar não desfaz isso. Quem
// volta encontra o turno como o deixou (`takesTheTurnBack`).
func rewindTurn(st *SessionRuntimeState) {
	dropTheSettledAttack(st)
	// Desfazer um turno desconta um turno: o contador é o que JÁ aconteceu, e
	// voltar diz que não aconteceu.
	if st.TurnsTaken > 0 {
		st.TurnsTaken--
	}
	switch {
	case st.TurnIndex > 0:
		st.TurnIndex--
	case st.Round > 1:
		st.TurnIndex = len(st.Initiative) - 1
		st.Round--
		tickHazardClocks(st, -1)
	default:
		st.TurnIndex = -1
	}
	takesTheTurnBack(st)
}

// TurnLeftBehind é o que o "Próximo" guarda do turno que passou: o que sobrou de ação, o ataque a mais
// aberto, a manobra em seguida aberta e a mira.
type TurnLeftBehind struct {
	EntryID           string        `json:"entryId"`
	StandardLeft      bool          `json:"standardLeft"`
	MovementLeft      bool          `json:"movementLeft"`
	ExtraMovementLeft bool          `json:"extraMovementLeft,omitempty"`
	ExtraStrikeEntry  string        `json:"extraStrikeEntry,omitempty"`
	ExtraStrikeBarred string        `json:"extraStrikeBarred,omitempty"`
	ExtraStrikesUsed  []string      `json:"extraStrikesUsed,omitempty"`
	ExtraUnarmed      bool          `json:"extraUnarmed,omitempty"`
	FollowUpOpen      *OpenFollowUp `json:"followUpOpen,omitempty"`
	ExtraStyle        string        `json:"extraStyle,omitempty"`
	ExtraStyleItem    int64         `json:"extraStyleItem,omitempty"`
	AimedBy           string        `json:"aimedBy,omitempty"`
	AimedAt           string        `json:"aimedAt,omitempty"`
}

// turnsKeptBehind é até onde o "voltar a vez" lembra. Ele é conserto de mesa, de uma ou duas vezes, e o
// retrato da sessão é gravado a cada gesto: lembrar a cena inteira só o faria crescer.
const turnsKeptBehind = 16

// leavesTheTurnBehind guarda o turno de quem está na vez, antes de ele passar.
func leavesTheTurnBehind(st *SessionRuntimeState) {
	if st.Scene == nil || st.TurnIndex < 0 || st.TurnIndex >= len(st.Initiative) {
		return
	}
	s := st.Scene
	st.Scene.TurnsBehind = append(st.Scene.TurnsBehind, TurnLeftBehind{
		EntryID: st.Initiative[st.TurnIndex].ID, StandardLeft: s.StandardLeft, MovementLeft: s.MovementLeft,
		ExtraMovementLeft: s.ExtraMovementLeft, ExtraStrikeEntry: s.ExtraStrikeEntry, ExtraStrikeBarred: s.ExtraStrikeBarred,
		ExtraStrikesUsed: s.ExtraStrikesUsed, ExtraUnarmed: s.ExtraOpenedUnarmed, FollowUpOpen: s.FollowUpOpen, ExtraStyle: s.ExtraStyle, ExtraStyleItem: s.ExtraStyleItem,
		AimedBy: s.AimedBy, AimedAt: s.AimedAt,
	})
	if extra := len(s.TurnsBehind) - turnsKeptBehind; extra > 0 {
		s.TurnsBehind = s.TurnsBehind[extra:]
	}
}

// takesTheTurnBack devolve o turno a quem voltou a ser a vez. Sem retrato dele (voltou para antes do que se
// lembra, ou a fila mudou), o turno é cheio: o que era de quem estava na vez não passa para ele.
func takesTheTurnBack(st *SessionRuntimeState) {
	if st.Scene == nil {
		return
	}
	s := st.Scene
	last := len(s.TurnsBehind) - 1
	if last < 0 || st.TurnIndex < 0 || st.TurnIndex >= len(st.Initiative) || s.TurnsBehind[last].EntryID != st.Initiative[st.TurnIndex].ID {
		s.TurnsBehind = nil
		RefreshTurn(st)
		return
	}
	turn := s.TurnsBehind[last]
	s.TurnsBehind = slices.Clip(s.TurnsBehind[:last])
	s.StandardLeft, s.MovementLeft, s.ExtraMovementLeft = turn.StandardLeft, turn.MovementLeft, turn.ExtraMovementLeft
	s.ExtraStrikeEntry, s.ExtraStrikeBarred, s.ExtraStrikesUsed = turn.ExtraStrikeEntry, turn.ExtraStrikeBarred, turn.ExtraStrikesUsed
	s.ExtraOpenedUnarmed, s.FollowUpOpen = turn.ExtraUnarmed, turn.FollowUpOpen
	s.ExtraStyle, s.ExtraStyleItem = turn.ExtraStyle, turn.ExtraStyleItem
	s.AimedBy, s.AimedAt = turn.AimedBy, turn.AimedAt
}
