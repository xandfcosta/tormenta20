package api

import (
	"net/http"
	"runtime/debug"

	"t20engine/infra/httpio"
)

// handleHealth diz se o servidor está VIVO e se está INTEIRO — duas coisas
// diferentes, e o app já subiu no estado do meio sem ninguém saber (ALE-155).
//
// O CATÁLOGO deixou de ser degradação possível em produção (ALE-355): o PV
// máximo passou a ser derivado dele, e o `primeCatalogs` do `cmd/api` agora
// DERRUBA o processo em vez de subir servindo ficha errada em silêncio. O boot
// era best-effort com a promessa de que "vitais continuam funcionando sem eles",
// e essa promessa morreu junto com a coluna.
//
// A linha do catálogo fica porque o `/health` também roda em BANCADA, onde
// montar um servidor sem catálogo é arranjo legítimo — e porque um relatório
// que só sabe dizer "ok" não serve para descobrir o estado do meio.
//
// As ATIVAÇÕES já tiveram linha aqui, quando eram decodificadas de JSON na
// primeira pergunta e podiam faltar sem impedir o arranque. Hoje elas são o
// livro compilado no binário: não há carga que possa falhar, e uma sonda que não
// tem como acender só ensinaria a ignorar o relatório.
//
// Continua 200 mesmo degradado, e isso é decisão: nada aqui se conserta
// reiniciando o processo, então responder 503 só criaria um laço de reinício em
// quem monitora. Quem quer saber, lê o corpo.
func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	degraded := []string{}
	if s.catalogs == nil {
		degraded = append(degraded, "catalogs")
	}
	status := "ok"
	if len(degraded) > 0 {
		status = "degraded"
	}
	httpio.WriteJSON(w, http.StatusOK, healthReport{Degraded: degraded, Status: status, Version: s.revision})
}

// healthReport é o corpo da sonda. Os campos vão na ordem alfabética, a das chaves do mapa que ele foi, e o
// `degraded` só aparece quando há o que dizer.
type healthReport struct {
	Degraded []string `json:"degraded,omitempty"`
	Status   string   `json:"status"`
	Version  string   `json:"version"`
}

// buildRevision é o commit que o `go build` carimbou no binário. Vazio em teste e no
// `go run`, que não carimbam, e aí o aviso de versão nova simplesmente não acende.
func buildRevision() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, setting := range info.Settings {
		if setting.Key == "vcs.revision" {
			return setting.Value
		}
	}
	return ""
}

// HealthProbe é o `/health` na RAIZ, ao lado do `/api/health`.
//
// São dois endereços para a mesma resposta, e isso é deliberado: quem pergunta
// da raiz não é o app, é a INFRAESTRUTURA — o CI esperando o servidor subir, um
// monitor externo —, e nenhum deles sabe que a API mora sob um prefixo. Quando a API saiu da raiz (ALE-272, fatia 10c) o
// `/health` foi junto sem que ninguém pensasse nele, e o sintoma foi o CI
// esperando trinta segundos por uma sonda que respondia 404 num servidor que já
// estava escutando — a mensagem dizia "o servidor não subiu".
func (s *Server) HealthProbe() http.Handler {
	return http.HandlerFunc(s.handleHealth)
}
