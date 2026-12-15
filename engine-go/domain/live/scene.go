package live

import (
	"errors"
	"slices"
	"strings"
)

// A CENA, como o livro a define (T20 p252).
//
// "O tempo narrativo de uma aventura de Tormenta20 é medido em CENAS. Uma cena
// não é uma unidade de tempo fixa, mas um pedaço distinto da história. Um
// combate é uma cena. Uma discussão noite adentro na corte da Rainha-Imperatriz
// é uma cena."
//
// Aqui morava um BOOLEANO — `SceneActive` —, e ele dizia outra coisa: "o
// combate está ligado". Duas consequências, e as duas apareciam como falta de
// recurso e não como erro:
//
//   - uma sessão tinha no máximo UMA cena, e o livro diz que uma sessão típica
//     tem três;
//   - para um poder "1/cena" zerar numa conversa, o mestre precisava abrir um
//     COMBATE — porque a única cena que o app sabia abrir contava rodadas.

// SceneKind é um dos três tipos do livro. "A maioria pode ser classificada em
// três tipos: cenas de ação, cenas de exploração e cenas de interpretação."
type SceneKind string

const (
	// SceneAction — "têm como objetivo conquistar algo fisicamente… o jogo é
	// dividido em rodadas, com cada personagem tendo sua vez de agir". É a
	// ÚNICA que mede tempo em rodadas.
	SceneAction SceneKind = "acao"
	// SceneExploration — atravessar o pântano, vasculhar a masmorra.
	SceneExploration SceneKind = "exploracao"
	// SceneRoleplay — a discussão na corte.
	SceneRoleplay SceneKind = "interpretacao"
)

// Name é o nome que a mesa lê.
func (k SceneKind) Name() string {
	switch k {
	case SceneAction:
		return "Ação"
	case SceneExploration:
		return "Exploração"
	case SceneRoleplay:
		return "Interpretação"
	}
	return ""
}

// Scene é a cena EM CURSO. Nil no estado quer dizer fora de cena.
type Scene struct {
	Kind SceneKind `json:"kind"`
	// StandardLeft e MovementLeft são a economia de ação do turno EM CURSO
	// (p233): uma padrão e uma de movimento, com uma troca de mão única entre
	// elas. Elas são DADO aqui e a regra mora no `engine.TurnBudget` — o regime
	// não alcança o motor (ver `boundary_test.go`), e duplicar a troca daria
	// duas versões da mesma assimetria para divergir.
	//
	// Só a cena de AÇÃO tem turno, então só ela as usa.
	StandardLeft bool `json:"standardLeft"`
	MovementLeft bool `json:"movementLeft"`
	// ExtraStrikeEntry é a linha que agrediu com outra arma nesta vez e já teve a resposta do
	// mestre: é o que abre o ataque extra das armas naturais (p25). Pela linha, porque voltar a
	// vez ou tirar alguém da fila muda quem está na vez sem renovar o turno.
	// ExtraStrikeBarred é a fonte da arma natural desse golpe, que não é "outra arma" para ela
	// mesma, e ExtraStrikesUsed tem uma entrada por ataque extra feito nesta vez.
	ExtraStrikeEntry  string   `json:"extraStrikeEntry,omitempty"`
	ExtraStrikeBarred string   `json:"extraStrikeBarred,omitempty"`
	ExtraStrikesUsed  []string `json:"extraStrikesUsed,omitempty"`
	// ExtraOpenedUnarmed diz que o golpe que abriu o extra foi desarmado: o Golpe Relâmpago só vem depois
	// de um assim (p76).
	ExtraOpenedUnarmed bool `json:"extraOpenedUnarmed,omitempty"`
	// FollowUpOpen é a manobra em seguida que a decisão do mestre abriu nesta vez, e nula quando não há: uma por
	// gesto decidido, e ela sai quando é feita.
	FollowUpOpen *OpenFollowUp `json:"followUpOpen,omitempty"`
	// OncePerRoundUsed são os gastos de "uma vez por rodada" já feitos, um por `linha|gasto` — o 2 PM de
	// um encanto (p335-336). A rodada é de QUEM gastou, de uma vez dele até a próxima: a entrada sai quando
	// a vez dessa linha começa de novo (`RefreshTurn`), e não a cada vez de qualquer um.
	OncePerRoundUsed []string `json:"oncePerRoundUsed,omitempty"`
	// ExtraStyle é o estilo que esse golpe abriu (p125), e ExtraStyleItem, a arma com que ele foi
	// feito: as Duas Armas pedem a outra, e o Disparo Rápido, a mesma.
	ExtraStyle     string `json:"extraStyle,omitempty"`
	ExtraStyleItem int64  `json:"extraStyleItem,omitempty"`
	// BannersDone são os cavaleiros cuja faixa do Estandarte (p54) o mestre recolheu com o
	// "Pronto": ela volta na próxima cena, porque o poder vale "no início de cada cena", e
	// por isso mora na cena e some com ela.
	BannersDone []int64 `json:"bannersDone,omitempty"`
	// UntilHit são os erros desarmados de cada lutador contra cada oponente, do Até Acertar (p76):
	// "+2 cumulativo [...] contra o mesmo oponente", até ele acertar um ataque ou a cena acabar.
	UntilHit []UntilHitMark `json:"untilHit,omitempty"`
	// ManaStolen são os pares "ladino|alvo" (linhas da fila) que já usaram o Roubo de Mana nesta
	// cena: "uma vez por cena contra uma mesma criatura" (p74).
	ManaStolen []string `json:"manaStolen,omitempty"`
	// AimedBy e AimedAt são quem mirou nesta vez e em quem: anula o -5 de atirar em quem está em
	// combate corpo a corpo, "neste turno" e "contra aquele alvo" (p234).
	AimedBy string `json:"aimedBy,omitempty"`
	AimedAt string `json:"aimedAt,omitempty"`
	// TurnsBehind é o turno de cada vez que passou, do mais antigo para o mais novo: é o que "voltar a vez"
	// devolve a quem volta.
	TurnsBehind []TurnLeftBehind `json:"turnsBehind,omitempty"`
	// ExtraMovementLeft é a ação de movimento a mais do turno em curso, de quem
	// entrou no primeiro turno do combate com Reflexos de Combate (p129).
	ExtraMovementLeft bool `json:"extraMovementLeft,omitempty"`
	// OneActionOnly diz que quem está na vez entrou nela enjoado: uma ação padrão
	// ou de movimento, não as duas (p394). A condição é lida ao entrar na vez.
	OneActionOnly bool `json:"oneActionOnly,omitempty"`
	// TurnsBegun são as linhas da fila que já entraram na vez neste combate. A
	// rodada sozinha não responde "é o primeiro turno dela?": quem chega no meio da
	// briga tem o primeiro turno numa rodada adiantada.
	TurnsBegun []string `json:"turnsBegun,omitempty"`
	// Number é a ordem dentro da sessão, começando em 1. Ele existe porque a
	// sessão tem uma SEQUÊNCIA de cenas — sem número, "a terceira cena da noite"
	// não tem como ser dita.
	Number int `json:"number"`
	// Upkeep é o extrato da manutenção que o início desta vez cobrou (p227) —
	// nil quando quem entrou não sustenta nada. Ele mora na cena, e não numa
	// notícia à parte, porque é estado do turno EM CURSO: quem recarrega a
	// página no meio do turno tem de ler a mesma coisa.
	Upkeep *TurnUpkeep `json:"upkeep,omitempty"`
	// Bleeding é o teste de Constituição de quem sangra, pendente nesta vez
	// (p236) — nil quando quem entrou não sangra.
	Bleeding *BleedingCheck `json:"bleeding,omitempty"`
}

// CountsRounds diz se esta cena mede tempo em rodadas. Só a de ação (p252).
func (s *Scene) CountsRounds() bool { return s != nil && s.Kind == SceneAction }

// InScene diz se há cena em curso.
func (st *SessionRuntimeState) InScene() bool { return st.Scene != nil }

// CountsRounds diz se a cena em curso mede tempo em rodadas.
func (st *SessionRuntimeState) CountsRounds() bool { return st.Scene.CountsRounds() }

// StartScene decide abrir uma cena do tipo pedido.
//
// COM UMA CENA EM CURSO, ela INTERROMPE — e isso não é um erro, é o livro:
// "uma cena pode ser interrompida para dar lugar a outra… se os personagens
// estão discutindo na corte e de repente são atacados, a cena da discussão
// acaba e uma nova cena começa — um combate" (p252).
//
// Fato: `SceneClosed`, se havia cena aberta, e `SceneOpened`.
func StartScene(st *SessionRuntimeState, kind SceneKind) ([]SessionFact, error) {
	facts, err := EndScene(st)
	if err != nil {
		return nil, err
	}
	return append(facts, SceneOpened{Kind: kind, Number: st.ScenesSoFar + 1}), nil
}

// EndScene decide encerrar a cena em curso, o que devolve o combate ao começo — mas GUARDA a
// fila. Fora de cena não há o que encerrar, e a lista vem vazia.
//
// Encerrar não é recomeçar o combate, e essa é a diferença entre os dois: quem
// esvazia a fila é o recomeçar. O mestre que encerra a briga do castelo não pode
// pagar oito goblins digitados de novo para recomeçá-la.
//
// Fato: `SceneClosed`.
func EndScene(st *SessionRuntimeState) ([]SessionFact, error) {
	if !st.InScene() {
		return nil, nil
	}
	return []SessionFact{SceneClosed{}}, nil
}

// TurnUpkeep é o que a manutenção das sustentadas cobrou ao entrar nesta vez.
//
// Os nomes são os que a MESA lê, e não os ids: quem olha a faixa precisa saber
// que "Velocidade" caiu, não que "velocidade" caiu.
type TurnUpkeep struct {
	Paid    []string `json:"paid,omitempty"`
	Dropped []string `json:"dropped,omitempty"`
	Cost    int      `json:"cost"`
	// Unconscious diz que tudo caiu porque quem entrou na vez está a 0 PV, e
	// não por falta de mana: manter é ação livre, e quem está no chão não age.
	Unconscious bool `json:"unconscious,omitempty"`
	// MpBefore e MpAfter são o poço ANTES e DEPOIS da manutenção. O gasto
	// sozinho diz o preço e não diz se dá para pagar no turno seguinte, que é a
	// decisão de quem sustenta.
	MpBefore int `json:"mpBefore"`
	MpAfter  int `json:"mpAfter"`
}

// RefreshTurn devolve o turno inteiro a quem acabou de entrar nele.
//
// Ela é chamada pelo `AdvanceTurn` e pelo irmão que volta: um turno que começa
// com a ação já gasta seria o turno de outra pessoa.
func RefreshTurn(st *SessionRuntimeState) {
	if st.Scene == nil {
		return
	}
	st.Scene.StandardLeft, st.Scene.MovementLeft, st.Scene.ExtraMovementLeft = true, true, false
	st.Scene.OneActionOnly = false
	if st.TurnIndex >= 0 && st.TurnIndex < len(st.Initiative) {
		mine := st.Initiative[st.TurnIndex].ID + "|"
		st.Scene.OncePerRoundUsed = slices.DeleteFunc(slices.Clone(st.Scene.OncePerRoundUsed),
			func(used string) bool { return strings.HasPrefix(used, mine) })
	}
	st.Scene.ExtraStrikeEntry, st.Scene.ExtraStrikeBarred, st.Scene.ExtraStrikesUsed = "", "", nil
	st.Scene.ExtraOpenedUnarmed, st.Scene.FollowUpOpen = false, nil
	st.Scene.ExtraStyle, st.Scene.ExtraStyleItem = "", 0
	st.Scene.AimedBy, st.Scene.AimedAt = "", ""
	// A MANUTENÇÃO DA VEZ ANTERIOR SAI JUNTO: ela é o extrato deste turno, e
	// deixá-la faria a faixa dizer que a Velocidade de outra pessoa caiu agora.
	st.Scene.Upkeep = nil
	// E o teste de sangramento da vez anterior: respondido ou não, ele era da
	// vez que acabou.
	st.Scene.Bleeding = nil
}

// actionsLeft escreve o que ainda cabe no turno.
//
// A frase diz a CONSEQUÊNCIA e não o mecanismo: com a padrão de pé e a de
// movimento gasta, ainda dá para andar — "você pode trocar sua ação padrão por
// uma ação de movimento" (p233) —, e um "padrão" seco leria como "só atacar"
// para quem está decidindo se a criatura escapa do fogo.
func (s *Scene) actionsLeft() string {
	extra := ""
	if s.ExtraMovementLeft {
		extra = " e movimento extra"
	}
	switch {
	case s.OneActionOnly && s.StandardLeft && s.MovementLeft:
		// O enjoado escolhe UMA das duas (p394), e "padrão e movimento" leria como as duas.
		return "padrão ou movimento"
	case s.StandardLeft && s.MovementLeft:
		if extra != "" {
			return "padrão, movimento" + extra
		}
		return "padrão e movimento"
	case s.StandardLeft:
		return "padrão (dá para mover)" + extra
	case s.MovementLeft:
		return "movimento" + extra
	}
	if extra != "" {
		return "movimento extra"
	}
	return "sem ação"
}

// BeginsFirstTurn registra que a linha entrou na vez e diz se este é o primeiro
// turno dela no combate. Voltar a vez para a primeira rodada também conta: o turno
// devolvido é o mesmo, e tem de voltar como era.
func (s *Scene) BeginsFirstTurn(entryID string, round int) bool {
	if slices.Contains(s.TurnsBegun, entryID) {
		return round == 1
	}
	s.TurnsBegun = append(s.TurnsBegun, entryID)
	return true
}

// UsesOncePerRound registra o gasto `key` de `entryID` nesta rodada dele, e diz se ele ainda cabia. O que
// conta como "uma vez por rodada" é de quem chama; aqui mora só o registro e a rodada de quem gastou.
func UsesOncePerRound(st *SessionRuntimeState, entryID, key string) bool {
	if st.Scene == nil {
		return true
	}
	used := entryID + "|" + key
	if slices.Contains(st.Scene.OncePerRoundUsed, used) {
		return false
	}
	st.Scene.OncePerRoundUsed = append(st.Scene.OncePerRoundUsed, used)
	return true
}

// UsedOncePerRound diz se o gasto `key` de `entryID` já foi registrado nesta rodada dele, sem registrar: é a
// pergunta de quem recusa antes de rolar.
func UsedOncePerRound(st *SessionRuntimeState, entryID, key string) bool {
	return st.Scene != nil && slices.Contains(st.Scene.OncePerRoundUsed, entryID+"|"+key)
}

// GivesOncePerRoundBack desfaz o registro: o golpe cancelado não gastou a vez da rodada.
func GivesOncePerRoundBack(st *SessionRuntimeState, entryID, key string) {
	if st.Scene == nil {
		return
	}
	used := entryID + "|" + key
	if at := slices.Index(st.Scene.OncePerRoundUsed, used); at >= 0 {
		st.Scene.OncePerRoundUsed = slices.Delete(slices.Clone(st.Scene.OncePerRoundUsed), at, at+1)
	}
}

// DismissBanner decide recolher a faixa do Estandarte do cavaleiro até o fim da cena. A já recolhida não tem
// o que recolher, e a lista vem vazia. Fora de
// cena não há faixa, e recolher o que não existe é recusa.
//
// Fato: `BannerFolded`.
func DismissBanner(s *SessionRuntimeState, knightID int64) ([]SessionFact, error) {
	if !s.InScene() {
		return nil, errors.New("não há cena aberta, e a faixa do Estandarte só existe nela")
	}
	if slices.Contains(s.Scene.BannersDone, knightID) {
		return nil, nil
	}
	return []SessionFact{BannerFolded{KnightID: knightID}}, nil
}

// MarkManaStolen decide a marca do Roubo de Mana do ladino `thief` contra o alvo `target` nesta cena,
// e a lista vem vazia quando ele já tinha sido usado — o livro o limita a uma vez por cena contra a mesma
// criatura (p74). Fora de cena não há marca, e o roubo também não vale.
//
// Fato: `ManaStolenMarked`.
func MarkManaStolen(s *SessionRuntimeState, thief, target string) ([]SessionFact, error) {
	if !s.InScene() || slices.Contains(s.Scene.ManaStolen, thief+"|"+target) {
		return nil, nil
	}
	return []SessionFact{ManaStolenMarked{Thief: thief, Target: target}}, nil
}

// UntilHitMark são os erros desarmados de um lutador (`Attacker`, linha da fila) contra um
// oponente (`Target`).
type UntilHitMark struct {
	Attacker string `json:"attacker"`
	Target   string `json:"target"`
	Misses   int    `json:"misses"`
}

// MarkUnarmedMiss decide somar um erro desarmado do lutador contra o oponente. Fora de cena não marca: o
// bônus termina no fim da cena (p76), e a lista vem vazia.
//
// Fato: `UnarmedMissMarked`.
func MarkUnarmedMiss(s *SessionRuntimeState, attacker, target string) ([]SessionFact, error) {
	if !s.InScene() {
		return nil, nil
	}
	misses := 1
	if i := slices.IndexFunc(s.Scene.UntilHit, sameUntilHit(attacker, target)); i >= 0 {
		misses = s.Scene.UntilHit[i].Misses + 1
	}
	return []SessionFact{UnarmedMissMarked{Attacker: attacker, Target: target, Misses: misses}}, nil
}

// ClearUntilHit decide apagar os erros do lutador contra todo oponente: o bônus termina quando ele
// "acertar um ataque" (p76), qualquer um. Sem erro marcado não há o que apagar, e a lista vem vazia.
//
// Fato: `UntilHitCleared`.
func ClearUntilHit(s *SessionRuntimeState, attacker string) ([]SessionFact, error) {
	if !s.InScene() || !slices.ContainsFunc(s.Scene.UntilHit, func(m UntilHitMark) bool { return m.Attacker == attacker }) {
		return nil, nil
	}
	return []SessionFact{UntilHitCleared{Attacker: attacker}}, nil
}

// UntilHitMisses são os erros desarmados do lutador contra o oponente nesta cena.
func UntilHitMisses(s *SessionRuntimeState, attacker, target string) int {
	if s == nil || !s.InScene() {
		return 0
	}
	for _, m := range s.Scene.UntilHit {
		if m.Attacker == attacker && m.Target == target {
			return m.Misses
		}
	}
	return 0
}
