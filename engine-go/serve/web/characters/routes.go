package characters

import (
	"net/http"

	"t20engine/serve/web/ui"

	"github.com/go-chi/chi/v5"
	"github.com/starfederation/datastar-go/datastar"
)

// A rota da cena de PERSONAGENS (ALE-239). Mesma forma da de campanhas: uma
// rota serve a carga fria e o remendo da busca, e quem distingue é o cabeçalho
// `datastar-request`.

// Routes registra a rota da cena. A FORJA saiu daqui na ALE-278 e subiu para o
// roteador do `api`: montá-la aqui era organização e não dependência — o `chi`
// não liga para quem registra o quê, e uma cena montando outra faria esta
// importar a forja para sempre.
func Routes(r chi.Router, s Scene) {
	r.Get("/personagens", s.handleCharacters)
}

func (s Scene) handleCharacters(w http.ResponseWriter, r *http.Request) {
	view, err := s.Load(r.Context(), s.deps.CurrentUserID(r), termFromRequest(r))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if r.Header.Get("datastar-request") != "" {
		sse := datastar.NewSSE(w, r)
		fragment, err := ui.RenderFragment(r.Context(), SceneBody(view))
		if err != nil {
			return
		}
		_ = sse.PatchElements(fragment)
		return
	}

	s.deps.WritePage(w, r, http.StatusOK, ui.Page{
		Title:         "Personagens · Tormenta 20",
		Shape:         ui.ShellDenseEdge,
		VisibleTitle:  "Personagens",
		Back:          "/",
		BackLabel:     "o início",
		HeaderActions: castActions(view),
	}, SceneBody(view))
}

// termFromRequest lê a busca da URL na carga fria e dos SINAIS quando o Datastar
// chama. Mesma razão do `filterFromRequest` das campanhas: ler os dois no mesmo
// lugar é o que deixa `?busca=anao` ser um endereço que se recarrega.
func termFromRequest(r *http.Request) string {
	search := r.URL.Query().Get("busca")
	signals := struct {
		Search string `json:"search"`
	}{}
	if err := datastar.ReadSignals(r, &signals); err == nil && signals.Search != "" {
		search = signals.Search
	}
	return search
}
