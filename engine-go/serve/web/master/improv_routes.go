package master

import (
	"net/http"
	"strconv"

	"t20engine/serve/web/ui"

	"github.com/go-chi/chi/v5"
	"github.com/starfederation/datastar-go/datastar"
)

// Os handlers do IMPROVISO.
//
// O REGISTRO das rotas da cena continua num lugar só, no `routes.go`: é ele que
// o `api` chama, e espalhá-lo faria a cena ter quatro portas de entrada. O que
// mora aqui são os handlers desta ferramenta, porque arquivo é unidade de
// RESPONSABILIDADE e de conflito de merge.

// handleImprov redesenha com o que veio nos sinais: a carga fria, e os campos de
// salas e da viagem.
func (s Scene) handleImprov(w http.ResponseWriter, r *http.Request) {
	s.respondImprov(w, r, improvFromRequest(r))
}

// handleImprovRoll rola UMA tabela e empilha o resultado no histórico dela.
//
// Tabela inventada é 400 e não silêncio: um nome errado só chega por URL
// digitada à mão, e devolver a cena intacta faria parecer que o botão não
// funciona.
func (s Scene) handleImprovRoll(w http.ResponseWriter, r *http.Request) {
	table := chi.URLParam(r, "tabela")
	rolls, known := improvRolls[table]
	if !known {
		http.Error(w, "tabela de improviso desconhecida: "+table, http.StatusBadRequest)
		return
	}
	drawn, err := rolls()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.respondImprov(w, r, pushOnto(improvFromRequest(r), table, drawn))
}

// handleImprovClear zera o histórico de UMA tabela.
//
// Zera só a dela: as tabelas são independentes, e limpar a ruína não pode levar
// junto o evento de perseguição que o mestre acabou de tirar.
func (s Scene) handleImprovClear(w http.ResponseWriter, r *http.Request) {
	table := chi.URLParam(r, "tabela")
	if _, known := improvRolls[table]; !known {
		http.Error(w, "tabela de improviso desconhecida: "+table, http.StatusBadRequest)
		return
	}
	s.respondImprov(w, r, clearTable(improvFromRequest(r), table))
}

// handleSearchConsequence rola o que os sucessos ditos pelo mestre renderam, no
// lugar do que a busca anterior rendeu.
func (s Scene) handleSearchConsequence(w http.ResponseWriter, r *http.Request) {
	said := chi.URLParam(r, "sucessos")
	successes, err := strconv.Atoi(said)
	if err != nil {
		http.Error(w, "os sucessos da busca vão de 0 a 3, e veio "+said, http.StatusBadRequest)
		return
	}
	rolls, err := rollSearchConsequence(successes)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	v := improvFromRequest(r)
	v.SearchSuccesses, v.Reward = successes, rolls
	s.respondImprov(w, r, v)
}

// respondImprov é o caminho único das rotas: o remendo para o Datastar, e a
// página para quem abriu o endereço.
func (s Scene) respondImprov(w http.ResponseWriter, r *http.Request, v improvView) {
	ready := loadImprov(v)
	ready.Book = s.deps.BookAddress()

	if r.Header.Get("datastar-request") != "" {
		sse := datastar.NewSSE(w, r)
		fragment, err := ui.RenderFragment(r.Context(), improvScene(ready))
		if err != nil {
			return
		}
		_ = sse.PatchElements(fragment)
		return
	}

	s.deps.WritePage(w, r, http.StatusOK, masterPage("Improviso", nil), masterFrame("improviso", improvPage(ready)))
}

// improvRolls liga o nome da rota à função que rola. A tela e a rota leem a
// MESMA tabela, então um nome novo aparece nos dois lugares ou em nenhum.
var improvRolls = map[string]func() (roll, error){
	"ruina":       rollRuin,
	"perseguicao": rollChase,
	"desafio":     rollSearchChallenge,
	"ideias":      rollIdea,
	"baralho":     rollChaosCard,
}

// historyOf aponta para o histórico de UMA tabela, e é o único lugar que liga o
// nome dela ao campo da cena.
//
// Aqui havia dois `switch` com os mesmos quatro nomes — um para empilhar e um
// para limpar —, e o nome que faltasse num deles não daria erro: o botão de
// limpar ficaria sem efeito, calado. Um ponteiro resolve os dois de uma vez, e
// a quinta tabela entrou numa linha em vez de três (ALE-455).
func historyOf(v *improvView, table string) *[]roll {
	switch table {
	case "ruina":
		return &v.Ruin
	case "perseguicao":
		return &v.Chase
	case "desafio":
		return &v.Quests
	case "ideias":
		return &v.Ideas
	case "baralho":
		return &v.Chaos
	}
	return nil
}

// clearTable apaga o histórico de uma tabela e deixa as outras intactas.
func clearTable(v improvView, table string) improvView {
	if history := historyOf(&v, table); history != nil {
		*history = nil
	}
	return v
}

func pushOnto(v improvView, table string, s roll) improvView {
	if history := historyOf(&v, table); history != nil {
		*history = push(*history, s)
	}
	return v
}

// improvFromRequest lê as rolagens, as salas, a viagem e o grupo aberto dos SINAIS.
//
// Aqui não há caminho pela URL, e é diferente das outras cenas de propósito: um
// histórico de rolagens não é endereço — ninguém cola "os cinco dados que eu
// tirei" no chat da mesa, e pôr isso na URL só encheria o histórico do
// navegador a cada clique no botão de rolar.
func improvFromRequest(r *http.Request) improvView {
	// O ponteiro distingue o sinal que não veio do zero, que é resposta: nenhum sucesso é uma delas.
	signals := struct {
		Group     string   `json:"tables_group"`
		Ruin      []roll   `json:"ruin_rolls"`
		Chase     []roll   `json:"chase_rolls"`
		Quests    []roll   `json:"quest_rolls"`
		Reward    []roll   `json:"reward_rolls"`
		Successes *int     `json:"search_successes"`
		Ideas     []roll   `json:"idea_rolls"`
		Chaos     []roll   `json:"chaos_rolls"`
		Rooms     *int     `json:"rooms"`
		Speed     *float64 `json:"travel_speed"`
		Distance  *float64 `json:"travel_distance"`
	}{}
	v := freshImprov()
	if err := datastar.ReadSignals(r, &signals); err != nil {
		return v
	}
	v.Group = signals.Group
	v.Ruin, v.Chase, v.Quests = signals.Ruin, signals.Chase, signals.Quests
	v.Reward, v.Ideas, v.Chaos = signals.Reward, signals.Ideas, signals.Chaos
	setWhenSent(&v.SearchSuccesses, signals.Successes)
	setWhenSent(&v.Rooms, signals.Rooms)
	setWhenSent(&v.TravelSpeed, signals.Speed)
	setWhenSent(&v.TravelDistance, signals.Distance)
	return v
}

func setWhenSent[T any](field *T, sent *T) {
	if sent != nil {
		*field = *sent
	}
}
