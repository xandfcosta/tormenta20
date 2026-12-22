package sheetui

import (
	"encoding/json"
	"net/http"
	"net/url"
	"sort"
	"strings"

	"github.com/go-chi/chi/v5"

	"t20engine/domain/book"
	"t20engine/domain/engine"
	"t20engine/infra/db/sqlcgen"
)

// OS GESTOS DAS ABAS PERÍCIAS E PROFICIÊNCIAS.
//
// Nenhum deles decide nem grava: são casos de uso do `character.Commands`, que
// conferem quem pede, decidem e gravam, e passam pelo `sheetUseCase`. O que
// mora aqui é o que é da TELA — de onde sai cada valor: o nome vem do caminho,
// o atributo vem do `<option>` que foi escolhido, e o par do ofício novo vem
// dos dois campos do diálogo. A rolagem é a exceção: ela ainda abre a
// transação na rota.

// expertiseName lê o nome do caminho, desescapando como a API JSON fazia.
func expertiseName(r *http.Request) string { return pathParam(r, "nome") }

// pathParam é o pedaço do caminho DESESCAPADO: nome de perícia tem acento,
// espaço e parêntese ("Ofício (alquimista)"), e é também opção de escolha — as
// perícias do Especialista (ALE-501).
func pathParam(r *http.Request, key string) string {
	raw := chi.URLParam(r, key)
	if decoded, err := url.PathUnescape(raw); err == nil {
		return decoded
	}
	return raw
}

// togglesTraining liga ou desliga o treino. Ver `character.Commands.ToggleTraining`.
func togglesTraining(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.ToggleTraining(r.Context(), s.caller(r), row.ID, expertiseName(r))
}

// rollExpertise rola o teste e o põe na MESA (p220-221).
//
// O D20 vem do sinal e é OPCIONAL: nulo é o servidor rolar, e um valor é o que a
// mesa rolou no dado de verdade. Os dois são de primeira classe por decisão do
// dono, e a faixa da mesa DIZ qual dos dois foi.
//
// PUBLICAR É PELA PORTA, e não daqui: a ficha não conhece a mesa e não deve
// conhecer — quem sabe em que sessão este personagem está é o hospedeiro. É a
// mesma divisa do `ActionFitsOnTurn`.
func rollExpertise(s Scene, r *http.Request, row sqlcgen.Character, sig Signals) error {
	nome := expertiseName(r)
	daMesa := theDieFromTheTable(sig.ExpertiseD20)
	teste, err := s.plays.RollExpertise(r.Context(), row, nome, daMesa, spendChoicesFrom(sig.ExpertiseSpends))
	if err != nil {
		return err
	}
	return s.deps.PublishSkillTest(r.Context(), row.ID, nome, teste, daMesa != nil)
}

// spendChoicesFrom lê os gastos marcados: chave → PM, e só o que é número
// positivo. Ordenados pela chave, para a recusa ser a mesma a cada pedido.
func spendChoicesFrom(raw json.RawMessage) []book.SkillSpendChoice {
	var marked map[string]json.RawMessage
	if len(raw) == 0 || json.Unmarshal(raw, &marked) != nil {
		return nil
	}
	keys := make([]string, 0, len(marked))
	for key := range marked {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	out := []book.SkillSpendChoice{}
	for _, key := range keys {
		var pm float64
		if json.Unmarshal(marked[key], &pm) != nil || pm < 1 {
			continue
		}
		out = append(out, book.SkillSpendChoice{Key: key, PM: int(pm)})
	}
	return out
}

// swapsAttribute repõe a perícia em outro atributo. Ver `character.Commands.SwapAttribute`.
//
// O atributo vai no CAMINHO junto do nome: é o valor do `<option>` escolhido, e
// mandá-lo por sinal faria as opções de todas as linhas disputarem a mesma
// chave.
func swapsAttribute(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.SwapAttribute(r.Context(), s.caller(r), row.ID, expertiseName(r), chi.URLParam(r, "atributo"))
}

// removesCraft apaga o ofício inventado. Ver `character.Commands.RemoveCraft`.
func removesCraft(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.RemoveCraft(r.Context(), s.caller(r), row.ID, expertiseName(r))
}

// addsCraft lê os dois campos do diálogo e manda o par.
//
// O atributo cai em Inteligência quando o sinal não veio ou não é atributo: é o
// padrão do formulário, e escolhê-lo aqui e não no caso de uso é deliberado —
// o comando RECUSA o que não reconhece, porque um chamador que não é diálogo
// não tem por que herdar o padrão de um.
func addsCraft(s Scene, r *http.Request, row sqlcgen.Character, signals Signals) error {
	name, attribute := "", "intelligence"
	if signals.NewExpertise != nil {
		name = strings.TrimSpace(*signals.NewExpertise)
	}
	if signals.NewAttribute != nil && engine.IsAttributeKey(*signals.NewAttribute) {
		attribute = *signals.NewAttribute
	}
	_, err := s.commands.AddCraft(r.Context(), s.caller(r), row.ID, name, attribute)
	return err
}

// togglesProficiency liga ou desliga UMA categoria. Ver `character.Commands.ToggleProficiency`.
func togglesProficiency(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.ToggleProficiency(r.Context(), s.caller(r), row.ID, chi.URLParam(r, "categoria"))
}

// restoresDefaultProficiencies joga fora os ajustes manuais.
func restoresDefaultProficiencies(s Scene, r *http.Request, row sqlcgen.Character, _ Signals) error {
	return s.commands.RestoreDefaultProficiencies(r.Context(), s.caller(r), row.ID)
}
