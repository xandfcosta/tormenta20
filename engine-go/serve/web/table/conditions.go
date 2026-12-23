package table

import (
	"fmt"
	"slices"
	"strings"

	"github.com/go-chi/chi/v5"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/domain/live"
)

// AS CONDIÇÕES do combatente na Mesa.
//
// O que se aplica aqui é RASTREIO e não regra, e a distinção é do desenho e não
// uma limitação: os números de um bloco de criatura são escritos à mão pelo
// mestre, então o motor não recalcula Defesa nem ataque a partir da condição —
// dizer que recalcularia seria mentir sobre um número que ninguém derivou. Por
// isso o crachá carrega o EFEITO por extenso: é o mestre quem aplica.
//
// A condição de um PERSONAGEM mora na FICHA, que é onde o motor a lê para mexer
// nos números e no instante de agir: na linha dele, o gesto da Mesa grava lá,
// pelo mesmo caso de uso da aba Efeitos (decisão do dono, ALE-368). A lista da
// linha da fila é o caminho do NPC, que ficha não tem. Antes a fila guardava
// uma lista própria também para PC, e o Atordoado marcado pela Mesa não
// atordoava ninguém.

// conditionEffect é o que o crachá da fila diz ao passar o mouse: a condição
// é rastreio, quem aplica o efeito é o mestre, e ele precisa ler o que ela faz.
func conditionEffect(id string) string {
	for _, c := range book.Catalogs().Conditions {
		if c.ID == id {
			return c.Description
		}
	}
	return ""
}

func (s Scene) ConditionRoutes(r chi.Router) {
	r.Post(sessionPattern+"/iniciativa/{entryId}/condicao/{id}",
		s.gmCommand(inOneCommit(toggleCondition)))
}

// toggleCondition liga ou desliga uma condição na linha.
//
// ALTERNA no servidor, e o conjunto final é montado AQUI: o clique manda só
// QUAL condição o mestre tocou, e quem lê a lista atual e devolve a nova é o
// servidor. O gesto carrega a INTENÇÃO e não o estado — uma tela que mandasse o
// conjunto inteiro apagaria a condição que outro remendo acabou de acrescentar.
func toggleCondition(st Scene, c commandCtx) (*live.SessionRuntimeState, error) {
	entryID := chi.URLParam(c.R, "entryId")
	id := chi.URLParam(c.R, "id")
	state, err := st.deps.Sessions().State(c.R.Context(), c.SessionID)
	if err != nil {
		return nil, err
	}
	i := live.FindEntryIndex(state, entryID)
	if i < 0 {
		return nil, fmt.Errorf("combatente %q não está na fila", entryID)
	}

	if charID := state.Initiative[i].CharacterID; charID != nil {
		return toggleSheetCondition(st, c, *charID, id)
	}

	current := state.Initiative[i].Conditions
	fresh := make([]string, 0, len(current)+1)
	found := false
	// A IMUNIDADE só barra o que ENTRA (p228): tirar uma condição de um imune
	// tem de continuar funcionando, senão uma marcada antes desta regra ficaria
	// presa na linha para sempre.
	if !slices.Contains(current, id) {
		if err := engine.MarkRefusal(id, st.creatureTarget(c, state.Initiative[i])); err != nil {
			return nil, err
		}
	}
	for _, now := range current {
		if now == id {
			found = true
			continue
		}
		fresh = append(fresh, now)
	}
	if !found {
		fresh = append(fresh, id)
	}
	newState, err := st.deps.Sessions().UpdateInitiativeEntry(c.R.Context(), c.SessionID, entryID,
		live.EntryPatch{Conditions: &fresh})
	if err != nil {
		return newState, err
	}
	// O CONJUNTO NOVO VOLTA NUM SINAL, e sem isto o diálogo aberto mente: os
	// crachás dele são pintados a partir do sinal que a ABERTURA escreveu, e
	// depois de um clique aquele sinal descreve o estado de antes. O mestre
	// aplicaria "abalado", veria o crachá apagado, e clicaria de novo — tirando
	// a condição que ele acabou de pôr.
	c.Signals.Text("row_conditions", strings.Join(fresh, ","))
	return newState, nil
}

// creatureTarget é a criatura por trás da linha do NPC, para a pergunta de quem pode receber a condição: o nome, e
// as imunidades da natureza dela (p228), que se lê no mesmo lugar que o golpe lê (`combat.Combatants`). O personagem
// tem a dele no `character.Plays`.
//
// SEM CRIATURA NÃO SE RECUSA NADA: a linha digitada à mão não tem verbete nem bloco, e o id do bloco veio do cliente
// e pode apontar para o nada (é o que o `initiative.npcEntry` permite de propósito). Transformar isso numa recusa
// tiraria do mestre um gesto que não tem a ver com imunidade nenhuma.
func (st Scene) creatureTarget(c commandCtx, entry live.InitiativeEntry) engine.ConditionTarget {
	target := engine.ConditionTarget{Name: entry.Label}
	found, err := st.combatants.Of(c.R.Context(), c.CampaignID, entry)
	if err != nil {
		return target
	}
	target.Immunities = engine.ImmunitiesOfCreature(found.Nature.Kind, found.Nature.Intelligence)
	return target
}

// toggleSheetCondition alterna a condição NA FICHA do personagem da linha.
//
// A fila não muda — ela LÊ as condições da ficha a cada desenho —, e quem acorda
// as duas telas é o aviso de ficha mexida: a Mesa redesenha a linha e a ficha
// aberta do jogador redesenha a aba Efeitos.
func toggleSheetCondition(st Scene, c commandCtx, characterID int64, id string) (*live.SessionRuntimeState, error) {
	row, err := st.deps.GestureTx().Queries(c.R.Context()).GetCharacter(c.R.Context(), characterID)
	if err != nil {
		return nil, fmt.Errorf("ler a ficha %d: %w", characterID, err)
	}
	// QUEM PODE RECEBER a condição é perguntado pelo gesto da ficha (`character.Plays`), pela raça e pelos poderes
	// do personagem: a Mesa e a ficha dão a mesma resposta.
	if err := st.plays.ToggleBookCondition(c.R.Context(), row, id); err != nil {
		return nil, err
	}
	st.deps.CharacterChanged(c.R.Context(), characterID)
	after, err := st.deps.GestureTx().Queries(c.R.Context()).ListCharacterActiveConditions(c.R.Context(), characterID)
	if err != nil {
		return nil, fmt.Errorf("reler as condições da ficha %d: %w", characterID, err)
	}
	// O conjunto novo volta no sinal pela razão do ramo do NPC, logo acima.
	c.Signals.Text("row_conditions", strings.Join(after, ","))
	return st.deps.Sessions().State(c.R.Context(), c.SessionID)
}
